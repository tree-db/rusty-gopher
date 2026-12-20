package compiler

import (
	_ "embed"
	"strings"
)

//go:embed runtime/stdout_sigpipe.rs
var stdoutSigpipeRuntime string

// Both runtimes have the same closed Linux GNU signal rules. Splicing also
// preserves the byte-for-byte frozen process-spawn emission.
func withStdoutSigpipe(template string) string {
	declarations, action, ok := strings.Cut(stdoutSigpipeRuntime, "// rustygopher:stdout-sigpipe-split\n")
	if !ok {
		panic("missing stdout SIGPIPE runtime split")
	}
	return strings.NewReplacer(
		"// rustygopher:stdout-sigpipe-declarations\n", declarations,
		"// rustygopher:stdout-sigpipe-action\n", action,
	).Replace(template)
}
