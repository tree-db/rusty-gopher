#include "textflag.h"

TEXT ·dormantWord(SB), NOSPLIT, $0-8
	MOVQ $17, ret+0(FP)
	RET
