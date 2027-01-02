package compiler

import (
    "bytes"
    "os"
    "path/filepath"
    "runtime"
    "testing"
)

// Ordinary legal UTF-8 only: empty, nil, ASCII, multi-byte scalar values,
// the encoded replacement rune, and nonzero-offset views with spare capacity.
// No original invalid-input or error path execution.
const typedIRUTF8ValidBytesProgram = `package main
import "unicode/utf8"
func show(v []byte) { println(utf8.Valid(v)) }
func main() {
    var zero []byte
    show(zero)
    show([]byte{})
    backing := []byte{65,0xe7,0x8c,0xab,0xef,0xbf,0xbd,0xf0,0x9f,0x99,0x82,90}
    show(backing)
    show(backing[1:11])
    show(backing[4:7])
    backing[0]=66
    show(backing[:1])
    show(backing[11:])
    println(utf8.ValidString("猫�🙂"))
}
`

func TestTypedIRStockUTF8ValidBytesActualSource(t *testing.T) {
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64" {t.Skip("exact ordinary selected stock profile unavailable")}
    dir:=t.TempDir()
    for n,raw:=range map[string]string{"go.mod":"module example.invalid/utf8-valid-bytes\n\ngo 1.26.3\n","main.go":typedIRUTF8ValidBytesProgram} {
        if err:=os.WriteFile(filepath.Join(dir,n),[]byte(raw),0600);err!=nil{t.Fatal(err)}
    }
    for _,layout:=range []string{"default","readable"}{
        t.Run(layout,func(t *testing.T){
            out:=filepath.Join(t.TempDir(),"generated")
            readable:=layout=="readable"
            if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary checked UTF8 byte validity source emission",status)}
            main,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
            for _,marker:=range []string{"crate::go_native_utf8_string::valid_bytes(","crate::go_native_utf8_string::valid("}{
                if bytes.Count(main,[]byte(marker))!=1{t.Fatal("different exact checked UTF8 call census",marker)}
            }
            asset,err:=os.ReadFile(filepath.Join(out,"src","go_native_utf8_string.rs"));if err!=nil{t.Fatal(err)}
            if !bytes.Equal(asset,[]byte(typedIRUTF8Runtime+typedIRUTF8ValidBytesRuntime)){t.Fatal("different exact emitted UTF8 byte validity asset")}
            if bytes.Count(asset,[]byte("pub(crate) fn valid_bytes("))!=1 {t.Fatal("different exact byte-slice validity helper")}
        })
    }
}
