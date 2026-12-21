package compiler

import (
	"go/types"
	"slices"
)

// The queue number is the identity of one proved allocation, not the name
// of a Go variable holding it. A later assignment may change that name.
type namedScalarQueueID int

type namedScalarLaunch struct {
	queue    namedScalarQueueID
	senderAt int
	args     []string // exactly one empty position for the captured sender
}

// This is a completed phase. No independent receive endpoint survives:
// framing it requires a matching receive from launch.queue.
type namedScalarWorkerPhase struct {
	before  []string
	launch  namedScalarLaunch
	between []string
	receive *types.Var
}

type provedNamedScalarWorker struct {
	phases []namedScalarWorkerPhase
	after  []string
}

type namedScalarWorkerProof struct {
	phases  []namedScalarWorkerPhase
	locals  []string
	before  []string
	pending *namedScalarLaunch
	sealed  bool
}

func (p *namedScalarWorkerProof) addLocal(code string) bool {
	if p.sealed || code == "" {
		return false
	}
	p.locals = append(p.locals, code)
	return true
}

func (p *namedScalarWorkerProof) launch(launch namedScalarLaunch) bool {
	if p.sealed || p.pending != nil || len(p.phases) == 4 ||
		launch.queue < 0 || launch.queue >= 4 ||
		len(launch.args) > 5 || launch.senderAt < 0 || launch.senderAt >= len(launch.args) {
		return false
	}
	for i, arg := range launch.args {
		if (i == launch.senderAt) != (arg == "") {
			return false
		}
	}
	launch.args = slices.Clone(launch.args)
	p.before, p.locals = p.locals, nil
	p.pending = &launch
	return true
}

func (p *namedScalarWorkerProof) receive(queue namedScalarQueueID, target *types.Var) bool {
	if p.sealed || p.pending == nil || p.pending.queue != queue ||
		target == nil || !types.Identical(target.Type(), types.Typ[types.Int]) {
		return false
	}
	p.phases = append(p.phases, namedScalarWorkerPhase{
		before: p.before, launch: *p.pending, between: p.locals, receive: target,
	})
	p.before, p.locals, p.pending = nil, nil, nil
	return true
}

func (p *namedScalarWorkerProof) finish() *provedNamedScalarWorker {
	if p.sealed || p.pending != nil || len(p.phases) == 0 {
		return nil
	}
	p.sealed = true
	return &provedNamedScalarWorker{phases: slices.Clone(p.phases), after: slices.Clone(p.locals)}
}
