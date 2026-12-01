//go:build linux && !android && (amd64 || arm64)

package text

import (
	"sync"
	"unsafe"
)

// outlineMu serializes glyph outline extraction over a reusable 1x1 cairo
// context using cairo_glyph_path and cairo_copy_path.
var (
	outlineMu      sync.Mutex
	outlineSurface uintptr
	outlineCR      uintptr
)

func glyphPath(f *Font, id uint32) []PathSeg {
	if f.native == 0 || id == pangoGlyphEmpty || id&pangoGlyphUnknow != 0 {
		return nil
	}
	l := &pangoLib
	if l.fontGetScaledFont == nil || l.cairoGlyphPath == nil {
		return nil
	}
	src := l.fontGetScaledFont(f.native)
	if src == 0 {
		return nil
	}
	// Derive an unhinted scaled font at DIP size so vector outlines (e.g. PDF
	// export) are not grid-fitted to screen pixels. Cairo caches scaled fonts
	// internally, so creating and releasing it here stays fast and leak-free.
	var m cairoMatrix
	l.cairoScaledFontMatrix(src, &m)
	identity := cairoMatrix{xx: 1, yy: 1}
	opts := l.cairoFontOptionsCreate()
	if opts == 0 {
		return nil
	}
	defer l.cairoFontOptionsDestroy(opts)
	l.cairoScaledFontOptions(src, opts)
	l.cairoFontOptionsHintStyle(opts, cairoHintStyleNone)
	l.cairoFontOptionsHintMets(opts, cairoHintMetricsOff)
	sf := l.cairoScaledFontCreate(l.cairoScaledFontFace(src), &m, &identity, opts)
	if sf == 0 {
		return nil
	}
	defer l.cairoScaledFontDestroy(sf)
	if l.cairoScaledFontStatus(sf) != cairoStatusSuccess {
		return nil
	}

	outlineMu.Lock()
	defer outlineMu.Unlock()
	if outlineCR == 0 {
		outlineSurface = l.cairoImageSurfaceCreate(cairoFormatARGB32, 1, 1)
		if outlineSurface == 0 {
			return nil
		}
		outlineCR = l.cairoCreate(outlineSurface)
		if outlineCR == 0 {
			l.cairoSurfaceDestroy(outlineSurface)
			outlineSurface = 0
			return nil
		}
	}
	l.cairoNewPath(outlineCR)
	l.cairoSetScaledFont(outlineCR, sf)
	g := cairoGlyph{index: uint64(id)}
	l.cairoGlyphPath(outlineCR, &g, 1)
	path := l.cairoCopyPath(outlineCR)
	l.cairoNewPath(outlineCR)
	if path == nil {
		return nil
	}
	defer l.cairoPathDestroy(path)
	if path.status != cairoStatusSuccess || path.data == nil || path.numData <= 0 {
		return nil
	}

	data := unsafe.Slice(path.data, int(path.numData))
	segs := make([]PathSeg, 0, len(data)/2)
	for i := 0; i < len(data); {
		hdr := (*struct{ typ, length int32 })(unsafe.Pointer(&data[i]))
		if hdr.length <= 0 || i+int(hdr.length) > len(data) {
			break
		}
		switch hdr.typ {
		case cairoPathMoveTo:
			if hdr.length >= 2 {
				pt := data[i+1]
				seg := PathSeg{Op: PathMove, Pts: [3][2]float32{{float32(pt.x), float32(-pt.y)}}}
				if len(segs) > 0 && segs[len(segs)-1].Op == PathMove {
					segs[len(segs)-1] = seg
				} else {
					segs = append(segs, seg)
				}
			}
		case cairoPathLineTo:
			if hdr.length >= 2 {
				pt := data[i+1]
				segs = append(segs, PathSeg{Op: PathLine, Pts: [3][2]float32{{float32(pt.x), float32(-pt.y)}}})
			}
		case cairoPathCurveTo:
			if hdr.length >= 4 {
				p1, p2, p3 := data[i+1], data[i+2], data[i+3]
				segs = append(segs, PathSeg{Op: PathCubic, Pts: [3][2]float32{
					{float32(p1.x), float32(-p1.y)},
					{float32(p2.x), float32(-p2.y)},
					{float32(p3.x), float32(-p3.y)},
				}})
			}
		case cairoPathClosePath:
			segs = append(segs, PathSeg{Op: PathClose})
		}
		i += int(hdr.length)
	}
	// Cairo appends a synthetic MOVE_TO after CLOSE_PATH; drop any empty trailing moves.
	for len(segs) > 0 && segs[len(segs)-1].Op == PathMove {
		segs = segs[:len(segs)-1]
	}
	if len(segs) == 0 {
		return nil
	}
	return segs
}
