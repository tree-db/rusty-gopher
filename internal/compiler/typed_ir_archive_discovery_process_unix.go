//go:build linux || darwin

package compiler

import (
    "fmt"
    "os"
    "os/exec"
    "syscall"
    "sync"
)

// This command is our own fresh Go discovery driver. It receives a
// dedicated process group before starting, so cancellation can terminate
// its spawned compiler children as well as the direct driver, without
// signalling the compiler's own or any ambient process group.
func typedIRArchiveDiscoveryOwnProcessGroup(cmd *exec.Cmd)(func()error,error){
    if cmd==nil||cmd.Cancel==nil||cmd.SysProcAttr!=nil||cmd.Process!=nil{
        return nil,fmt.Errorf("different own bounded archive discovery process")
    }
    cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
    var once sync.Once
    var result error
    terminate:=func()error{
        once.Do(func(){
            if cmd.Process==nil{result=os.ErrProcessDone;return}
            pgid:=cmd.Process.Pid
            if pgid<=1{result=fmt.Errorf("invalid own archive discovery process group");return}
            if err:=syscall.Kill(-pgid,syscall.SIGKILL);err!=nil{
                if err==syscall.ESRCH{result=os.ErrProcessDone}else{result=err}
            }
        })
        return result
    }
    cmd.Cancel=terminate
    return terminate,nil
}
