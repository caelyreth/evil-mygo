//go:build windows && arm64

package text

func sinkBeginFigureThunk()
func sinkBeginFigureAddr() uintptr

func sinkBeginFigureVtblEntry(uintptr) uintptr { return sinkBeginFigureAddr() }
