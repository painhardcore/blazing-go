//go:build !purego && !race && !msan && !asan

#include "textflag.h"

TEXT ·hasAVX2(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB noavx

	// Check AVX and OSXSAVE, then confirm the OS saves XMM and YMM state.
	MOVL $1, AX
	CPUID
	ANDL $0x18000000, CX
	CMPL CX, $0x18000000
	JNE noavx
	XORL CX, CX
	XGETBV
	ANDL $6, AX
	CMPL AX, $6
	JNE noavx

	// CPUID leaf 7, subleaf 0 reports AVX2 in EBX bit 5.
	MOVL $7, AX
	XORL CX, CX
	CPUID
	SHRL $5, BX
	ANDL $1, BX
	MOVB BL, ret+0(FP)
noavx:
	RET

TEXT ·countLFAVX2(SB), NOSPLIT, $0-32
	MOVQ block_base+0(FP), SI
	MOVQ block_len+8(FP), AX
	LEAQ (SI)(AX*1), DI
	MOVL $10, AX
	VMOVD AX, X0
	VPBROADCASTB X0, Y0
	VPXOR Y6, Y6, Y6
	VPXOR Y7, Y7, Y7
batch:
	// Reduce after at most 255 iterations so byte counters cannot wrap.
	LEAQ (255*128)(SI), CX
	CMPQ CX, DI
	CMOVQHI DI, CX
	VPXOR Y1, Y1, Y1
	VPXOR Y2, Y2, Y2
	VPXOR Y3, Y3, Y3
	VPXOR Y4, Y4, Y4
	PCALIGN $32
loop:
	// The comparison yields 0xff for each LF. Subtracting adds one.
	VPCMPEQB (SI), Y0, Y5
	VPSUBB Y5, Y1, Y1
	VPCMPEQB 32(SI), Y0, Y5
	VPSUBB Y5, Y2, Y2
	VPCMPEQB 64(SI), Y0, Y5
	VPSUBB Y5, Y3, Y3
	VPCMPEQB 96(SI), Y0, Y5
	VPSUBB Y5, Y4, Y4
	ADDQ $128, SI
	CMPQ SI, CX
	JB loop

	// Sum groups of eight unsigned byte counters into 64-bit totals.
	VPSADBW Y6, Y1, Y1
	VPSADBW Y6, Y2, Y2
	VPSADBW Y6, Y3, Y3
	VPSADBW Y6, Y4, Y4
	VPADDQ Y1, Y2, Y2
	VPADDQ Y3, Y4, Y4
	VPADDQ Y2, Y7, Y7
	VPADDQ Y4, Y7, Y7
	CMPQ SI, DI
	JB batch

	VEXTRACTI128 $1, Y7, X1
	VPADDQ X1, X7, X7
	VPSRLDQ $8, X7, X1
	VPADDQ X1, X7, X7
	VMOVQ X7, AX
	VZEROUPPER
	MOVQ AX, ret+24(FP)
	RET
