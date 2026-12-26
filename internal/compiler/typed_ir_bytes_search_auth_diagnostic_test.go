package compiler

import "testing"

// Capture the exact actual source receipt decision before production
// parity runs. This is source selection only; it does not compile or
// execute a Go or Rust application.
func TestTypedIRBytesSearchInventoryDiagnostic(t *testing.T){
    for key,value:=range map[string]string{
        "CGO_ENABLED":"0","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
        "GOEXPERIMENT":"","GOCOMPILEDEBUG":"",
    }{t.Setenv(key,value)}
    p,_:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0x9c,0x51};println(bytes.Index(a,a))}
`)
    source,err:=authenticateTypedIRBytesSource(p.StockProfile)
    if err==nil{
        _,err=prepareTypedIRBytesProvider(p,source)
    }
    if err!=nil{
        if p.StockProfile!=nil{
            for _,path:=range []string{"bytes","internal/bytealg","internal/cpu"}{
                meta:=p.StockProfile.packages[path]
                t.Logf("actual %s Go=%q compiled=%q asm=%q imports=%q header=%q",path,meta.GoFiles,p.StockProfile.compiledGoFiles[path],meta.SFiles,meta.Imports,meta.HFiles)
            }
        }
        t.Fatalf("actual ordinary byte search source receipt: %v",err)
    }
}
