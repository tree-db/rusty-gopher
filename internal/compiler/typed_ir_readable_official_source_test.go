package compiler

import (
 "bytes"
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

// Read exact original source. Absence is distinguished from other I/O
// failures and identity mismatch; callers never adopt a different file.
func typedIRReadableOfficialSourceRead(path,wantBlob string)([]byte,error){
 source,err:=os.ReadFile(path)
 if err!=nil{return nil,err}
 hash:=sha1.New()
 fmt.Fprintf(hash,"blob %d",len(source))
 hash.Write([]byte{0})
 hash.Write(source)
 if got:=fmt.Sprintf("%x",hash.Sum(nil));got!=wantBlob{return nil,fmt.Errorf("different official source object %s: got %s want %s",path,got,wantBlob)}
 return source,nil
}

// Some optional local Go distributions omit the upstream test tree.
// Required Core qualification rejects every skipped Go test; only
// genuine missing prerequisites may skip here, never a wrong source.
func typedIRReadablePinnedOfficialSource(t *testing.T,name,wantBlob string)[]byte{
 t.Helper()
 if runtime.Version()!="go1.26.3"{t.Skip("requires the pinned Go1.26.3 official test source")}
 path:=filepath.Join(runtime.GOROOT(),"test",filepath.FromSlash(name))
 source,err:=typedIRReadableOfficialSourceRead(path,wantBlob)
 if os.IsNotExist(err){t.Skipf("optional upstream official test fixture absent: %s",name)}
 if err!=nil{t.Fatal("could not authenticate pinned official source",err)}
 return source
}

func TestTypedIRReadableOfficialSourcePrerequisiteControls(t *testing.T){
 root:=t.TempDir()
 path:=filepath.Join(root,"fixture.go")
 const blob="ce013625030ba8dba906f756967f9e9ca394464a" // Git blob of hello\n.
 if _,err:=typedIRReadableOfficialSourceRead(path,blob);!os.IsNotExist(err){t.Fatal("missing upstream fixture not distinguishable",err)}
 if err:=os.WriteFile(path,[]byte("hello\n"),0600);err!=nil{t.Fatal(err)}
 source,err:=typedIRReadableOfficialSourceRead(path,blob)
 if err!=nil||!bytes.Equal(source,[]byte("hello\n")){t.Fatal("exact original fixture not authenticated",err)}
 if err=os.WriteFile(path,[]byte("changed\n"),0600);err!=nil{t.Fatal(err)}
 if _,err=typedIRReadableOfficialSourceRead(path,blob);err==nil||os.IsNotExist(err){t.Fatal("identity mismatch treated as optional absence",err)}
 if _,err=typedIRReadableOfficialSourceRead(root,blob);err==nil||os.IsNotExist(err){t.Fatal("unexpected read failure treated as optional absence",err)}
}
