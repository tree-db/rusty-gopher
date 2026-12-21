package compiler

import (
	"go/token"
	"go/types"
	"slices"
	"testing"
)

func TestNamedScalarWorkerProofSealsOnlyCompletePhases(t *testing.T) {
	first, second := namedScalarQueueID(0), namedScalarQueueID(1)
	resultA := types.NewVar(token.NoPos, nil, "a", types.Typ[types.Int])
	resultB := types.NewVar(token.NoPos, nil, "b", types.Typ[types.Int])
	args := []string{"left", "", "right"}
	argsDuringSecond := []string{"laterLeft", "", "laterRight"}
	var proof namedScalarWorkerProof
	if proof.finish() != nil || proof.receive(first, resultA) {
		t.Fatal("an empty ledger has no completed phase")
	}
	if !proof.addLocal("initial allocation") ||
		!proof.launch(namedScalarLaunch{queue: first, senderAt: 1, args: args}) {
		t.Fatal("could not stage the first typed snapshot")
	}
	args[0] = "rebound left"
	if !proof.addLocal("scalar assignment between boundaries") {
		t.Fatal("missing allowed local action")
	}

	// These are abstract compiler ledger operations only. No source input,
	// channels, worker or program is generated or executed by this test.
	if proof.finish() != nil {
		t.Fatal("an open phase cannot be handed to the emitter")
	}
	if proof.launch(namedScalarLaunch{queue: second, senderAt: 1, args: argsDuringSecond}) {
		t.Fatal("an open phase cannot be replaced by another launch")
	}
	if proof.receive(second, resultA) {
		t.Fatal("receiving proof must refer to the original allocation identity")
	}
	if !proof.receive(first, resultA) || !proof.addLocal("between phases") ||
		!proof.launch(namedScalarLaunch{queue: second, senderAt: 1, args: argsDuringSecond}) ||
		!proof.receive(second, resultB) || !proof.addLocal("final scalar assignment") {
		t.Fatal("the next independent phase must be staged only after the first was sealed")
	}

	plan := proof.finish()
	if plan == nil || len(plan.phases) != 2 || proof.finish() != nil ||
		proof.addLocal("not part of the complete proof") {
		t.Fatal("expected one immutable complete plan")
	}
	a, b := plan.phases[0], plan.phases[1]
	if a.launch.queue != first || a.receive != resultA ||
		!slices.Equal(a.launch.args, []string{"left", "", "right"}) ||
		!slices.Equal(a.before, []string{"initial allocation"}) ||
		!slices.Equal(a.between, []string{"scalar assignment between boundaries"}) ||
		b.launch.queue != second || b.receive != resultB ||
		!slices.Equal(b.before, []string{"between phases"}) ||
		!slices.Equal(plan.after, []string{"final scalar assignment"}) {
		t.Fatal("completed phases must retain original identities, argument snapshots and local action order")
	}
}
