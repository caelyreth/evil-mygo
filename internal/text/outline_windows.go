//go:build windows && (amd64 || arm64)

package text

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"unsafe"
)

// IDWriteGeometrySink (= ID2D1SimplifiedGeometrySink) receives a glyph's
// outline curves from IDWriteFontFace::GetGlyphRunOutline in DIPs, y down.
// A single static COM object serialized by outlineMu collects them.
var (
	iidID2D1SimplifiedGeometrySink = guid{0x2cd9069e, 0x12e2, 0x11dc, [8]byte{0x9f, 0xed, 0x00, 0x11, 0x43, 0xa0, 0x55, 0xf9}}

	outlineMu sync.Mutex
	sinkOnce  sync.Once
	sinkVtbl  [10]uintptr
	sinkObj   struct {
		vtbl          *[10]uintptr
		beginFigureCB uintptr // read at offset 8(R0) by sinkBeginFigureThunk on arm64
	}
	outlineSegs []PathSeg
)

const d2dFigureEndClosed = 1

type (
	dwPoint2F struct {
		x, y float32
	}
	dwBezierSegment struct {
		p1, p2, p3 dwPoint2F
	}
)

func geometrySink() uintptr {
	sinkOnce.Do(func() {
		sinkObj.beginFigureCB = syscall.NewCallback(sinkBeginFigure)
		sinkVtbl = [10]uintptr{
			syscall.NewCallback(sinkQueryInterface),
			syscall.NewCallback(rendererAddRef), // AddRef
			syscall.NewCallback(rendererAddRef), // Release
			syscall.NewCallback(sinkSetFillMode),
			syscall.NewCallback(sinkSetSegmentFlags),
			sinkBeginFigureVtblEntry(sinkObj.beginFigureCB),
			syscall.NewCallback(sinkAddLines),
			syscall.NewCallback(sinkAddBeziers),
			syscall.NewCallback(sinkEndFigure),
			syscall.NewCallback(sinkClose),
		}
		sinkObj.vtbl = &sinkVtbl
	})
	return uintptr(unsafe.Pointer(&sinkObj))
}

func sinkQueryInterface(this, iid, out uintptr) uintptr {
	switch *(*guid)(ptr(iid)) {
	case iidIUnknown, iidID2D1SimplifiedGeometrySink:
		*(*uintptr)(ptr(out)) = this
		return 0
	}
	*(*uintptr)(ptr(out)) = 0
	return errNoInterface
}

func sinkSetFillMode(this, fillMode uintptr) uintptr        { return 0 }
func sinkSetSegmentFlags(this, vertexFlags uintptr) uintptr { return 0 }
func sinkClose(this uintptr) uintptr                        { return 0 }

// sinkBeginFigure receives startPoint packed as (float32 x | float32 y << 32)
// in its second integer argument: directly by the Microsoft x64 ABI on amd64,
// and via sinkBeginFigureThunk on arm64.
func sinkBeginFigure(this, startPoint, figureBegin uintptr) uintptr {
	x := math.Float32frombits(uint32(startPoint))
	y := math.Float32frombits(uint32(startPoint >> 32))
	outlineSegs = append(outlineSegs, PathSeg{
		Op:  PathMove,
		Pts: [3][2]float32{{x, -y}},
	})
	return 0
}

func sinkAddLines(this, points, count uintptr) uintptr {
	n := int(uint32(count))
	if points == 0 || n == 0 {
		return 0
	}
	pts := unsafe.Slice((*dwPoint2F)(ptr(points)), n)
	for _, pt := range pts {
		outlineSegs = append(outlineSegs, PathSeg{
			Op:  PathLine,
			Pts: [3][2]float32{{pt.x, -pt.y}},
		})
	}
	return 0
}

func sinkAddBeziers(this, beziers, count uintptr) uintptr {
	n := int(uint32(count))
	if beziers == 0 || n == 0 {
		return 0
	}
	segs := unsafe.Slice((*dwBezierSegment)(ptr(beziers)), n)
	for _, s := range segs {
		outlineSegs = append(outlineSegs, PathSeg{
			Op: PathCubic,
			Pts: [3][2]float32{
				{s.p1.x, -s.p1.y},
				{s.p2.x, -s.p2.y},
				{s.p3.x, -s.p3.y},
			},
		})
	}
	return 0
}

func sinkEndFigure(this, figureEnd uintptr) uintptr {
	if uint32(figureEnd) == d2dFigureEndClosed {
		outlineSegs = append(outlineSegs, PathSeg{Op: PathClose})
	}
	return 0
}

func glyphPath(f *Font, id uint32) []PathSeg {
	if f.native == 0 || f.Size <= 0 || id > 0xFFFF {
		return nil
	}
	outlineMu.Lock()
	defer outlineMu.Unlock()
	outlineSegs = outlineSegs[:0]
	glyph := uint16(id)
	hr := method[func(this uintptr, emSize float32, glyphs *uint16, advances, offsets uintptr, count uint32, sideways, rtl int32, sink uintptr) uintptr](f.native, faceGetGlyphRunOutline)(
		f.native, f.Size, &glyph, 0, 0, 1, 0, 0, geometrySink())
	runtime.KeepAlive(&glyph)
	if failed(hr) || len(outlineSegs) == 0 {
		return nil
	}
	return slices.Clone(outlineSegs)
}
