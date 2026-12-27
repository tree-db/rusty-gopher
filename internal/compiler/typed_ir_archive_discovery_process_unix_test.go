//go:build linux || darwin

package compiler

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strconv"
    "strings"
    "syscall"
    "testing"
    "time"
)

func TestTypedIRExpandedArchiveDiscoveryCancelsOwnChild(t *testing.T){
    trace:=filepath.Join(t.TempDir(),"owned-processes")
    // Neutral local command, not the original application. Wait on a
    // spawned child in the driver's actual process group, then produce a
    // complete row and excess bytes to trigger the ordinary output cap.
    const row="{\"ImportPath\":\"example.test/p\"}"
    script:=`sleep 20 &
child=$!
printf '%s %s\n' "$$" "$child" > "$1"
ps -o pgid= -p "$child" >> "$1"
printf '%s' '`+row+` trailing'
wait
`
    raw,rows,err:=typedIRArchiveDiscoveryList(exec.Command("sh","-c",script,"owned-discovery",trace),5*time.Second,len(row),1024)
    if err==nil||!strings.Contains(err.Error(),"stdout exceeds bound")||raw!=nil||rows!=nil{
        t.Fatalf("different owned discovery cap refusal: %v",err)
    }
    checkOwnedArchiveDiscoveryChildExited(t,trace)
}

func TestTypedIRExpandedArchiveDiscoveryDrainsOwnedChild(t *testing.T){
    trace:=filepath.Join(t.TempDir(),"owned-pipe-processes")
    // Direct driver exits first. Its own child holds only stderr, so
    // stdout reaches EOF and the independent drain bound must still
    // terminate the group, not just close the parent's copy pipe.
    script:=`sleep 20 >/dev/null &
child=$!
printf '%s %s\n' "$$" "$child" > "$1"
ps -o pgid= -p "$child" >> "$1"
exit 0
`
    raw,rows,err:=typedIRArchiveDiscoveryList(exec.Command("sh","-c",script,"owned-drain",trace),5*time.Second,1024,1024)
    if err==nil||!strings.Contains(err.Error(),"output drain exceeds bound")||raw!=nil||rows!=nil{
        t.Fatalf("different owned discovery drain refusal: %v",err)
    }
    checkOwnedArchiveDiscoveryChildExited(t,trace)
}

func checkOwnedArchiveDiscoveryChildExited(t *testing.T,trace string){
    t.Helper()
    data,err:=os.ReadFile(trace);if err!=nil{t.Fatal(err)}
    var parent,child,group int
    n,e:=fmt.Fscan(strings.NewReader(string(data)),&parent,&child,&group)
    if e!=nil||n!=3||parent<=1||child<=1||child==parent||group!=parent{
        t.Fatalf("different actual own child process group receipt: %q %v",data,e)
    }
    // If a broken implementation leaves this exact child alive, clean
    // up only its verified original dedicated group. The normal case
    // already terminated it; an unreaped zombie is exited, not running.
    exited:=false
    defer func(){if !exited{if actual,e:=syscall.Getpgid(child);e==nil&&actual==group{_=syscall.Kill(-group,syscall.SIGKILL)}}}()
    deadline:=time.Now().Add(2*time.Second)
    for{
        e=syscall.Kill(child,0)
        if e==syscall.ESRCH{exited=true;return}
        if e!=nil{t.Fatalf("different own child process status: %v",e)}
        state,readErr:=exec.Command("ps","-o","stat=","-p",strconv.Itoa(child)).Output()
        if readErr==nil&&strings.HasPrefix(strings.TrimSpace(string(state)),"Z"){exited=true;return}
        if e=syscall.Kill(child,0);e==syscall.ESRCH{exited=true;return}
        if time.Now().After(deadline){t.Fatalf("owned discovery child still running after cap: %d %q %v",child,state,readErr)}
        time.Sleep(20*time.Millisecond)
    }
}
