package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
)

// Capture an explicitly constructed Cargo diagnostic command. The caller
// selects the actual executable, context/timeout, disjoint work/target/home,
// offline locked flags and immutable generated input, and independently
// checks that input even on failure. This helper does not select tools,
// discover packages or publish anything.
//
// Do not use the ordinary postprocess failure string as a diagnostic
// protocol: it deliberately truncates human-facing text. Preserve both raw
// byte streams, also when the process fails, cannot start, or is interrupted.
// Exited and Code come from the actual OS process state; no exit status is
// inferred from JSON. Error additionally records launch/wait/context failure.
func typedIRCaptureCargoDiagnosticCommand(ctx context.Context, cmd *exec.Cmd) (rawStdout, rawStderr []byte, status typedIRCargoDiagnosticStatus, err error) {
	status.Code = -1
	fail := func(cause error) ([]byte, []byte, typedIRCargoDiagnosticStatus, error) {
		status.Error = cause.Error()
		return []byte{}, []byte{}, status, cause
	}
	if ctx == nil || cmd == nil || cmd.Process != nil || cmd.ProcessState != nil ||
		cmd.Stdout != nil || cmd.Stderr != nil {
		return fail(fmt.Errorf("invalid fresh Cargo diagnostic command or output owner"))
	}
	if cause := ctx.Err(); cause != nil {
		return fail(cause)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// The context must be the one used to construct this command by the
	// caller. exec.Cmd's actual process error and context status are both
	// retained, including a timeout or wait-delay after a partial stream.
	err = cmd.Run()
	rawStdout = append([]byte{}, stdout.Bytes()...)
	rawStderr = append([]byte{}, stderr.Bytes()...)
	if state := cmd.ProcessState; state != nil {
		status.Exited = state.Exited()
		status.Code = state.ExitCode()
	}
	if cause := ctx.Err(); cause != nil {
		err = errors.Join(err, cause)
	}
	if err == nil && (!status.Exited || status.Code != 0) {
		err = fmt.Errorf("Cargo diagnostic command did not report ordinary successful process exit")
	}
	if err != nil {
		status.Error = err.Error()
	}
	return rawStdout, rawStderr, status, err
}
