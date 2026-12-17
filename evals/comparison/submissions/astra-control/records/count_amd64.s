//go:build !purego && !race && !msan && !asan

#include "textflag.h"

// func hasAVX2() bool
TEXT ·hasAVX2(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	XORL AX, AX
	CPUID
	CMPL AX, $7
	JB done
	MOVL $1, AX
	CPUID
	// Both AVX and OSXSAVE must be present before checking XCR0.
	ANDL $0x18000000, CX
	CMPL CX, $0x18000000
	JNE done
	XORL CX, CX
	XGETBV
	ANDL $6, AX // OS saves XMM and YMM state
	CMPL AX, $6
	JNE done
	MOVL $7, AX
	XORL CX, CX
	CPUID
	BTL $5, BX // AVX2
	SETCS ret+0(FP)
done:
	RET

// func countAVX2(b []byte) int
TEXT ·countAVX2(SB), NOSPLIT, $0-32
	MOVQ b_base+0(FP), SI
	MOVQ b_len+8(FP), CX
	MOVL $10, AX
	MOVD AX, X0
	VPBROADCASTB X0, Y0
	VPXOR Y1, Y1, Y1
	VPXOR Y2, Y2, Y2
	VPXOR Y3, Y3, Y3
	VPXOR Y4, Y4, Y4
	PCALIGN $32
loop:
	// Equal bytes produce 0xff. Subtracting adds one per match.
	VPCMPEQB (SI), Y0, Y5
	VPCMPEQB 32(SI), Y0, Y6
	VPCMPEQB 64(SI), Y0, Y7
	VPCMPEQB 96(SI), Y0, Y8
	VPSUBB Y5, Y1, Y1
	VPSUBB Y6, Y2, Y2
	VPSUBB Y7, Y3, Y3
	VPSUBB Y8, Y4, Y4
	ADDQ $128, SI
	SUBQ $128, CX
	JNZ loop

	// Sum groups of eight unsigned counters against zero, then reduce.
	VPXOR Y0, Y0, Y0
	VPSADBW Y0, Y1, Y1
	VPSADBW Y0, Y2, Y2
	VPSADBW Y0, Y3, Y3
	VPSADBW Y0, Y4, Y4
	VPADDQ Y1, Y2, Y2
	VPADDQ Y3, Y4, Y4
	VPADDQ Y2, Y4, Y4
	VEXTRACTI128 $1, Y4, X1
	VPADDQ X1, X4, X4
	VPSRLDQ $8, X4, X1
	VPADDQ X1, X4, X4
	MOVQ X4, ret+24(FP)
	VZEROUPPER
	RET
