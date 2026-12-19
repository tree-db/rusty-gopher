package compiler

// cpuEpochPlan is the protocol proof's input, not an AST admission result.
// A future typed binder must establish one sender, contiguous distinct
// job IDs, exactly one result/job, and exactly these observable events.
type cpuEpochOp byte

const (
	epochStart cpuEpochOp = iota
	epochSend
	epochDrain
	epochClose
	epochJoin
)

type cpuEpochEvent struct {
	op cpuEpochOp
	n  int
}

// Prove occupancy never exceeds K in a reusable pool. At each phase's
// Kth result, all K jobs were read and produced their sole result; next
// phase therefore starts with both queues empty, including any trailing
// worker epilogue (which must have no effects except the next receive).
func proveReusableCPUEpochs(workers, batches, jobs, jobCap, resultCap int, events []cpuEpochEvent) bool {
	if workers < 1 || workers > 8 || batches < 1 || batches > 8 ||
		jobs < 0 || jobs > 128 || jobCap < jobs || jobCap > 128 ||
		resultCap < jobs || resultCap > 128 || len(events) != 2*batches+3 {
		return false
	}
	if events[0] != (cpuEpochEvent{epochStart, workers}) {
		return false
	}
	for b := 0; b < batches; b++ {
		if events[1+2*b] != (cpuEpochEvent{epochSend, jobs}) ||
			events[2+2*b] != (cpuEpochEvent{epochDrain, jobs}) {
			return false
		}
	}
	end := len(events)
	return events[end-2] == (cpuEpochEvent{epochClose, 1}) &&
		events[end-1] == (cpuEpochEvent{epochJoin, workers})
}
