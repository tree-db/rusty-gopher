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

// First complete paired witness on the newly qualified generic entered
// format candidate. The installed Go source is unchanged; the fixture
// adds only a synthetic module envelope, as in source qualification.
// No prior failed compiler branch or unrelated original is rerun.
func TestTypedIRUntouchedOfficialDeferEnteredFmtProductionParity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    root,err:=filepath.EvalSymlinks(runtime.GOROOT())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("actual physical official SDK root",err)}
    filename:=filepath.Join(root,"test","defer.go")
    info,err:=os.Lstat(filename)
    if err!=nil||!info.Mode().IsRegular(){t.Fatal("actual regular official source",err)}
    physical,err:=filepath.EvalSymlinks(filename)
    if err!=nil||physical!=filename{t.Fatal("actual canonical official source",err)}
    source,err:=os.ReadFile(filename)
    if err!=nil{t.Fatal(err)}
    digest:=sha1.New()
    fmt.Fprintf(digest,"blob %d%c",len(source),byte(0));digest.Write(source)
    if len(source)!=875||fmt.Sprintf("%x",digest.Sum(nil))!="6731ab7ee8b0123a2a2fc64027cfebb115d49d45"||
        !bytes.HasPrefix(source,[]byte("// run\n\n")){t.Fatal("different actual Go1.26.3 official defer.go bytes")}
    // Native success is intentionally silent. Any failure branch emits
    // a diagnostic and panics; exact empty stdout/stderr and exit zero,
    // then independently linked Go-free Rust D/R, are required.
    typedIRNumericProductionParityExactStreams(t,"example.test/official-defer-entered-fmt",string(source),"","")
    after,err:=os.ReadFile(filename)
    if err!=nil||!bytes.Equal(after,source){t.Fatal("installed official source changed",err)}
}
