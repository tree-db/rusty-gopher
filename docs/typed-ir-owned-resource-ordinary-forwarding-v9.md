# Explicit ordinary owner forwarding (v9)

The closed `go2rust-manual-adapters/v9` schema selects a narrow
ordinary-source owner forwarding profile. It retains the existing
direct owner lifecycle/source root/hand operation ABI. The old v7
and v8 source profiles still refuse owner forwarding; no silent
widening or automatic manifest upgrade.

Actual checked original receiverless nongeneric nonvariadic
functions may take one or more exact *Owner parameters, and remain
normally generated. Other parameter and result types cannot hide
the owner. The complete selected source census permits only exact
direct calls with checked local owner pointer handles or nil, and
the previous direct alias, nil and pointer identity comparisons and
selected hand methods. No owner global/container/return/box/closure/
function-value/address or unknown argument escape, no startup,
goroutine or deferred resource forwarding; calls must belong to an actual
receiverless ordinary source function (methods are not admitted as callers
in this first profile). Direct forwarding to
another checked ordinary helper is allowed; both bodies use the
same source object lifetime rules. No arbitrary borrowed resource
carrier or dynamic interface is admitted.

Source roster alone does not grant a generated body. The completed
ordinary IR and actual instance graph must join each reached
forwarded call to its checked original CallExpr, direct target,
symbol, actual concrete original parameter slots and canonical
opaque Go Ptr carrier. Unexpected owner-bearing call/escape fails
closed. Dormant source rows remain source-only and separate from
reached IR rows.

A v9 read operation may explicitly select the existing bounded
fresh visible-byte mode. Its input source theorem runs over the
same checked forwarding roster: actual fresh inline byte literal,
string conversion or nil at the selected hand read site (including
inside a normally generated helper). Retained or arbitrary aliased
byte input remains unproved. The existing visible-byte hand ABI
digest and receiver guard-before-sampling are unchanged.

The existing manual adapter receipt uses a distinct `receipt-v8`
discriminator with an `ordinary_forwarding` group, source
declaration and direct call byte identities, exact owner formal
slots and reached ordinary IR call instance/slot/block identity.
Wrappers/caller/helper Go counterparts remain compiler generated;
the user's hand operations remain one separate asset. Source
forwarding does not authorize new handwritten functions, dynamic
child interfaces, retained byte bounds, archives, startup
omission, maintenance or automatic promotion.
