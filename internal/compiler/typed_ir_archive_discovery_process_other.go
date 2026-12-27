//go:build !linux && !darwin

package compiler

import (
    "fmt"
    "os/exec"
)

// The ordinary/default route does not use this explicit expanded
// discovery primitive. Until a host has a bounded owned process-group
// implementation, fail closed rather than launch an unbounded driver.
func typedIRArchiveDiscoveryOwnProcessGroup(_ *exec.Cmd)(func()error,error){
    return nil,fmt.Errorf("expanded archive discovery requires a supported owned process-group host")
}
