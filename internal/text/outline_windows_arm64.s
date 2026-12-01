//go:build windows && arm64

#include "textflag.h"

// sinkBeginFigureThunk adapts ID2D1SimplifiedGeometrySink::BeginFigure on
// ARM64, where D2D1_POINT_2F {float32 x, y} arrives as an HFA in F0 and F1
// while figureBegin arrives in R1. Pack (x, y) into R1, move figureBegin to
// R2, and tail-jump to sinkObj.beginFigureCB at 8(R0) using only volatile C
// ABI registers (avoiding ADRP, which clobbers callee-saved R27).
TEXT ·sinkBeginFigureThunk(SB), NOSPLIT|NOFRAME, $0-0
	FMOVS	F0, R9
	FMOVS	F1, R10
	MOVD	R1, R2
	ORR	R10<<32, R9, R1
	MOVD	8(R0), R16
	JMP	(R16)

// func sinkBeginFigureAddr() uintptr
TEXT ·sinkBeginFigureAddr(SB), NOSPLIT, $0-8
	MOVD	$·sinkBeginFigureThunk(SB), R0
	MOVD	R0, ret+0(FP)
	RET
