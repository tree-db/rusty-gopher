//go:build go1.25 && linux && amd64

package compiler

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "syscall"
    "unsafe"
)

func typedIRInitializedLibraryDiagnosticWriteReport(parent,destination string,raw []byte)error{
    dir,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
    if err!=nil{return err}
    defer dir.Close()
    return typedIRInitializedLibraryDiagnosticPublish(dir,stable,destination,raw)
}

// Bind all report publication and cleanup to the same actual validated
// directory. Rechecking the pathname is not used as a substitute for
// directory-relative operations.
func typedIRInitializedLibraryDiagnosticReportRoot(parent string)(*os.File,func()bool,error){
    if !filepath.IsAbs(parent)||filepath.Clean(parent)!=parent{return nil,nil,fmt.Errorf("diagnostic report parent is not canonical")}
    physical,err:=filepath.EvalSymlinks(parent)
    if err!=nil||physical!=parent{return nil,nil,fmt.Errorf("diagnostic report parent changed")}
    expected,err:=os.Lstat(parent)
    if err!=nil||!expected.IsDir(){return nil,nil,fmt.Errorf("diagnostic report parent is not a directory")}
    // A path-only descriptor needs no directory read permission. The
    // kernel still enforces search/write permissions on the actual
    // relative anonymous creation and exclusive link.
    fd,err:=syscall.Open(parent,typedIRDiagnosticLinuxPathOnly|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0)
    if err!=nil{
        if errors.Is(err,syscall.EOPNOTSUPP)||errors.Is(err,syscall.EINVAL)||errors.Is(err,syscall.ENOSYS){
            return nil,nil,fmt.Errorf("%w: path-only report directory: %v",errTypedIRInitializedLibraryDiagnosticReportCapability,err)
        }
        return nil,nil,err
    }
    dir:=os.NewFile(uintptr(fd),"initialized-library-report-directory")
    if dir==nil{_ = syscall.Close(fd);return nil,nil,fmt.Errorf("missing opened diagnostic report directory")}
    stable:=func()bool{
        opened,e:=dir.Stat()
        if e!=nil||!opened.IsDir()||!os.SameFile(expected,opened){return false}
        resolved,e:=filepath.EvalSymlinks(parent)
        if e!=nil||resolved!=parent{return false}
        current,e:=os.Lstat(parent)
        return e==nil&&current.IsDir()&&os.SameFile(expected,current)
    }
    if !stable(){dir.Close();return nil,nil,fmt.Errorf("diagnostic report parent identity changed")}
    return dir,stable,nil
}

// Linux amd64's documented unnamed inode flags and self-descriptor link
// require no additional capability. No path for a temporary directory
// entry is ever created, resolved or removed. Other hosts and filesystems
// must fail closed rather than falling back to named-temp publication.
const (
    typedIRDiagnosticLinuxPathOnly = 0x200000
    typedIRDiagnosticLinuxUnnamedFile = 0x400000 | syscall.O_DIRECTORY
    typedIRDiagnosticLinuxProcFSMagic = 0x9fa0
    typedIRDiagnosticLinuxATFollow = 0x400
)

func typedIRInitializedLibraryDiagnosticAnonymousReport(dir *os.File)(*os.File,error){
    if dir==nil{return nil,fmt.Errorf("missing opened diagnostic report directory")}
    info,err:=dir.Stat()
    if err!=nil||!info.IsDir(){return nil,fmt.Errorf("unproved opened diagnostic report directory")}
    fd,err:=syscall.Openat(int(dir.Fd()),".",typedIRDiagnosticLinuxUnnamedFile|syscall.O_RDWR|syscall.O_CLOEXEC,0600)
    runtime.KeepAlive(dir)
    if err!=nil{
        if errors.Is(err,syscall.EOPNOTSUPP)||errors.Is(err,syscall.EINVAL)||errors.Is(err,syscall.ENOSYS)||
            errors.Is(err,syscall.EISDIR)||errors.Is(err,syscall.EPERM){
            return nil,fmt.Errorf("%w: anonymous inode: %v",errTypedIRInitializedLibraryDiagnosticReportCapability,err)
        }
        return nil,fmt.Errorf("could not open anonymous diagnostic report: %w",err)
    }
    file:=os.NewFile(uintptr(fd),"anonymous-initialized-library-diagnostic")
    if file==nil{_ = syscall.Close(fd);return nil,fmt.Errorf("missing opened anonymous diagnostic report")}
    if _,err=typedIRInitializedLibraryDiagnosticAnonymousIdentity(file);err!=nil{file.Close();return nil,err}
    return file,nil
}

func typedIRInitializedLibraryDiagnosticAnonymousIdentity(file *os.File)(os.FileInfo,error){
    if file==nil{return nil,fmt.Errorf("missing opened anonymous diagnostic report")}
    info,err:=file.Stat()
    if err!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0077!=0{return nil,fmt.Errorf("unproved opened anonymous diagnostic report")}
    stat,ok:=info.Sys().(*syscall.Stat_t)
    if !ok||stat.Nlink!=0{return nil,fmt.Errorf("diagnostic report temporary inode is not anonymous")}
    return info,nil
}

func typedIRInitializedLibraryDiagnosticLinkReport(dir,file *os.File,destination string)error{
    if dir==nil||destination==""||destination=="."||destination==".."||filepath.Base(destination)!=destination{
        return fmt.Errorf("unproved diagnostic report destination")
    }
    dirInfo,err:=dir.Stat()
    if err!=nil||!dirInfo.IsDir(){return fmt.Errorf("unproved opened diagnostic report directory")}
    expected,err:=typedIRInitializedLibraryDiagnosticAnonymousIdentity(file)
    if err!=nil{return err}
    // This single kernel-generated self descriptor is the documented
    // unprivileged source for linkat of an O_TMPFILE inode. Never inspect
    // another process, enumerate descriptors, or request AT_EMPTY_PATH
    // capability. Verify the exact already opened file before linking.
    const selfFD="/proc/self/fd"
    var fs syscall.Statfs_t
    if err=syscall.Statfs(selfFD,&fs);err!=nil{
        if errors.Is(err,syscall.ENOENT)||errors.Is(err,syscall.ENOTDIR)||errors.Is(err,syscall.EPERM)||errors.Is(err,syscall.EACCES){
            return fmt.Errorf("%w: current process descriptor filesystem",errTypedIRInitializedLibraryDiagnosticReportCapability)
        }
        return fmt.Errorf("could not inspect current process descriptor filesystem: %w",err)
    }
    if fs.Type!=typedIRDiagnosticLinuxProcFSMagic{return fmt.Errorf("%w: current process descriptor filesystem",errTypedIRInitializedLibraryDiagnosticReportCapability)}
    selfPath:=selfFD+"/"+strconv.FormatUint(uint64(file.Fd()),10)
    actual,err:=os.Stat(selfPath)
    if err!=nil{
        if errors.Is(err,syscall.ENOENT)||errors.Is(err,syscall.EPERM)||errors.Is(err,syscall.EACCES){
            return fmt.Errorf("%w: current process anonymous descriptor",errTypedIRInitializedLibraryDiagnosticReportCapability)
        }
        return fmt.Errorf("could not inspect current process anonymous report descriptor: %w",err)
    }
    if !actual.Mode().IsRegular()||!os.SameFile(expected,actual)||actual.Size()!=expected.Size(){
        return fmt.Errorf("different current process anonymous diagnostic report descriptor")
    }
    oldPath,err:=syscall.BytePtrFromString(selfPath)
    if err!=nil{return err}
    newPath,err:=syscall.BytePtrFromString(destination)
    if err!=nil{return err}
    cwd:=-100 // Linux AT_FDCWD; source above is absolute and self-only.
    _,_,errno:=syscall.Syscall6(syscall.SYS_LINKAT,uintptr(cwd),uintptr(unsafe.Pointer(oldPath)),
        dir.Fd(),uintptr(unsafe.Pointer(newPath)),typedIRDiagnosticLinuxATFollow,0)
    runtime.KeepAlive(file)
    runtime.KeepAlive(dir)
    if errno!=0{
        switch errno{
        case syscall.EOPNOTSUPP,syscall.ENOSYS,syscall.EXDEV,syscall.EPERM,syscall.EINVAL,syscall.ENOENT:
            return fmt.Errorf("%w: exclusive anonymous inode link: %v",errTypedIRInitializedLibraryDiagnosticReportCapability,errno)
        }
        return fmt.Errorf("exclusive anonymous diagnostic report publication: %w",errno)
    }
    return nil
}

// Observe only the known final leaf in the same held directory, without
// following a replaced symlink or requiring directory read permission.
func typedIRInitializedLibraryDiagnosticPublishedIdentity(dir *os.File,destination string)(os.FileInfo,error){
    if dir==nil||destination==""||destination=="."||destination==".."||filepath.Base(destination)!=destination{
        return nil,fmt.Errorf("unproved diagnostic report destination")
    }
    fd,err:=syscall.Openat(int(dir.Fd()),destination,typedIRDiagnosticLinuxPathOnly|syscall.O_NOFOLLOW|syscall.O_CLOEXEC,0)
    runtime.KeepAlive(dir)
    if err!=nil{return nil,err}
    file:=os.NewFile(uintptr(fd),"published-initialized-library-diagnostic")
    if file==nil{_ = syscall.Close(fd);return nil,fmt.Errorf("missing opened published diagnostic report")}
    defer file.Close()
    return file.Stat()
}

func typedIRInitializedLibraryDiagnosticPublish(dir *os.File,stable func()bool,destination string,raw []byte)error{
    if dir==nil||stable==nil||destination=="."||destination==".."||destination==""||filepath.Base(destination)!=destination||!stable(){
        return fmt.Errorf("diagnostic report parent identity changed")
    }
    directory,err:=dir.Stat()
    if err!=nil||!directory.IsDir(){return fmt.Errorf("different opened diagnostic report directory")}
    tmp,err:=typedIRInitializedLibraryDiagnosticAnonymousReport(dir)
    if err!=nil{return err}
    defer tmp.Close() // Closing the anonymous inode needs no path cleanup.
    original,err:=typedIRInitializedLibraryDiagnosticAnonymousIdentity(tmp)
    if err!=nil{return err}
    n,err:=tmp.Write(raw)
    if err!=nil{return err};if n!=len(raw){return fmt.Errorf("short initialized library diagnostic report write")}
    current,err:=typedIRInitializedLibraryDiagnosticAnonymousIdentity(tmp)
    if err!=nil||!os.SameFile(original,current)||current.Size()!=int64(len(raw))||!stable(){
        return fmt.Errorf("diagnostic report directory or anonymous inode identity changed")
    }
    if err=typedIRInitializedLibraryDiagnosticLinkReport(dir,tmp,destination);err!=nil{return err}
    published,err:=typedIRInitializedLibraryDiagnosticPublishedIdentity(dir,destination)
    if err!=nil||!published.Mode().IsRegular()||!os.SameFile(current,published)||published.Size()!=int64(len(raw))||!stable(){
        // The exclusive link already succeeded. Report that distinction,
        // never claim a prepublication failure or delete by pathname.
        return errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified
    }
    // Do not remove a destination if the pathname changed after
    // publication; the successful exclusive link was the only write.
    return nil
}
