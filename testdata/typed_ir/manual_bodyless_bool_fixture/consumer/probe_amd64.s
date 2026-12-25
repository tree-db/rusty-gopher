#include "textflag.h"

TEXT ·probeCapability(SB), NOSPLIT, $0-1
	MOVB $1, ret+0(FP)
	RET

TEXT ·dormantCapability(SB), NOSPLIT, $0-1
	MOVB $0, ret+0(FP)
	RET
