//go:build linux || darwin

package compiler

import (
    "fmt"
    "os"
    "os/exec"
    "syscall"
)

// This command is our own fresh Go discovery driver. It receives a
// dedicated process group before starting, so cancellation can terminate
// its spawned compiler children as well as the direct driver, without
// signalling the compiler's own or any ambient process group.
func typedIRArchiveDiscoveryOwnProcessGroup(cmd *exec.Cmd)error{
    if cmd==nil||cmd.Cancel==nil||cmd.SysProcAttr!=nil||cmd.Process!=nil{
        return fmt.Errorf("different own bounded archive discovery process")
    }
    cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
    cmd.Cancel=func()error{
        if cmd.Process==nil{return os.ErrProcessDone}
        pgid:=cmd.Process.Pid
        if pgid<=1{return fmt.Errorf("invalid own archive discovery process group")}
        if err:=syscall.Kill(-pgid,syscall.SIGKILL);err!=nil{
            if err==syscall.ESRCH{return os.ErrProcessDone}
            return err
        }
        return nil
    }
    return nil
}
