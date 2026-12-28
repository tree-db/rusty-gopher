package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "testing"
)

func TestTypedIRFmtPointerMarkerOrdinaryArchiveNativeParity(t *testing.T){
    // The first row is byte-identical to the existing source-only
    // ordinary archive fixture. The second distinct row observes an
    // explicit nonnil marker and subsequent successful formatting.
    const base=`package base
type Label struct{ N int }
func (l *Label) String()string {if l.N<0{panic("negative")};return "label"}
`
    const middle=`package middle
import "example.test/base"
func Nil()*base.Label{return nil}
func Make()*base.Label{return &base.Label{N:3}}
`
    const main=`package main
import ("fmt";"example.test/middle")
func main(){fmt.Printf("%q %v",middle.Nil(),middle.Make())}
`
    const negativeMiddle=middle+`func Negative()*base.Label{return &base.Label{N:-3}}
`
    const continuation=`package main
import ("fmt";"example.test/middle")
func main(){fmt.Printf("nil=[%q] normal=%v panic=[%q] tail:%d\n",middle.Nil(),middle.Make(),middle.Negative(),17)}
`
    for _,row:=range []struct{name,middle,main,want string}{
        {"original",middle,main,"<nil> label"},
        {"nonnil-panic-and-continuation",negativeMiddle,continuation,"nil=[<nil>] normal=label panic=[%!q(PANIC=String method: negative)] tail:17\n"},
    }{
        t.Run(row.name,func(t *testing.T){
            expectedStderr:=""
            typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,row.want,&expectedStderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
                archiveTestProfile(t)
                variation:=archiveTestVariation{base:base,middle:row.middle,main:row.main}
                app:=archiveTestMakeFixture(t,variation)
                cache:=os.Getenv("GOMODCACHE")
                if !filepath.IsAbs(cache){t.Fatal("missing actual archive module cache")}
                const baseLogical="@modules/example.test/base@v1.0.0/same.go"
                const middleLogical="@modules/example.test/middle@v1.0.0/same.go"
                const baseRust="src/go/@modules/example.test/base@v1.0.0/same.rs"
                const middleRust="src/go/@modules/example.test/middle@v1.0.0/same.rs"
                const mainRust="src/go/same.rs"
                inputs:=map[string][]byte{
                    filepath.Join(app,"go.mod"):[]byte(variation.mainMod()),
                    filepath.Join(app,"same.go"):[]byte(row.main),
                    filepath.Join(cache,"example.test/base@v1.0.0/same.go"):[]byte(base),
                    filepath.Join(cache,"example.test/middle@v1.0.0/same.go"):[]byte(row.middle),
                }
                sum,err:=os.ReadFile(filepath.Join(app,"go.sum"))
                if err!=nil||len(sum)==0{t.Fatal("missing exact ordinary archive module sums",err)}
                inputs[filepath.Join(app,"go.sum")]=sum
                return typedIRNumericParityArchiveFixture{
                    root:app,inputs:inputs,mainRust:mainRust,linkedRust:[]string{mainRust,baseRust,middleRust},
                    verifyEmission:func(t *testing.T,generated string){
                        t.Helper()
                        raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-ordinary-archive-source.json"))
                        var receipt struct{
                            Schema,GoModSHA,GoSumSHA string
                            Modules []typedIRArchivedModulePin
                            Sources []struct{Go,Package,SHA256 string}
                        }
                        if err!=nil||json.Unmarshal(raw,&receipt)!=nil||receipt.Schema!="go2rust-ordinary-archive-source/v1"||
                            receipt.GoModSHA!=externalSHA([]byte(variation.mainMod()))||receipt.GoSumSHA!=externalSHA(sum)||
                            len(receipt.Modules)!=2||len(receipt.Sources)!=2{t.Fatal("different actual archive source receipt",err)}
                        packages:=map[string]string{"example.test/base":baseLogical,"example.test/middle":middleLogical}
                        for _,m:=range receipt.Modules{
                            if packages[m.Path]==""||m.Version!="v1.0.0"||len(m.Packages)!=1||m.Packages[0]!=m.Path||m.Sum==""||m.GoModSum==""{
                                t.Fatal("different actual selected archive module",m)
                            }
                        }
                        if receipt.Modules[0].Path==receipt.Modules[1].Path{t.Fatal("repeated actual archive module")}
                        expected:=map[string]string{baseLogical:externalSHA([]byte(base)),middleLogical:externalSHA([]byte(row.middle))}
                        for _,src:=range receipt.Sources{
                            want,ok:=expected[src.Go]
                            if !ok||packages[src.Package]!=src.Go||src.SHA256!=want{t.Fatal("different exact archived source owner",src)}
                            delete(expected,src.Go)
                        }
                        if len(expected)!=0{t.Fatal("missing exact archived source owner")}
                        emitted,err:=os.ReadFile(filepath.Join(generated,baseRust))
                        if err!=nil||bytes.Count(emitted,[]byte("crate::go_recover::recover_nil_pointer_dereference()"))!=1||
                            bytes.Count(emitted,[]byte("crate::go_recover::recover_string_panic("))!=1{
                            t.Fatal("different actual archived marker source",err)
                        }
                    },
                }
            })
        })
    }
}
