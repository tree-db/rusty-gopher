#include "textflag.h"

DATA valueTable<>+0(SB)/1, $1
GLOBL valueTable<>(SB), RODATA|NOPTR, $1

TEXT ·StartupCapability(SB), NOSPLIT, $0-1
	MOVB $1, ret+0(FP)
	RET

TEXT ·Dormant(SB), NOSPLIT, $0-1
	MOVBLZX valueTable<>(SB), AX
	TESTL AX, AX
	JEQ zero
	MOVB $1, ret+0(FP)
	RET
zero:
	MOVB $0, ret+0(FP)
	RET
