package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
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
                checksums:=map[string]string{}
                for _,line:=range strings.Split(strings.TrimSuffix(string(sum),"\n"),"\n"){
                    row:=strings.Fields(line)
                    if len(row)!=3||(row[0]!="example.test/base"&&row[0]!="example.test/middle")||
                        (row[1]!="v1.0.0"&&row[1]!="v1.0.0/go.mod")||!strings.HasPrefix(row[2],"h1:"){
                        t.Fatal("different exact fixture module checksum row",line)
                    }
                    key:=row[0]+" "+row[1]
                    if checksums[key]!=""{t.Fatal("duplicate actual fixture module checksum",key)}
                    checksums[key]=row[2]
                }
                if len(checksums)!=4{t.Fatal("incomplete exact fixture module checksum roster")}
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
                        matchesModules:=func(modules []typedIRArchivedModulePin)bool{
                            if len(modules)!=2||modules[0].Path==modules[1].Path{return false}
                            for _,m:=range modules{
                                key:=m.Path+" "+m.Version
                                if packages[m.Path]==""||m.Version!="v1.0.0"||m.Language!=variation.moduleLanguage()||
                                    len(m.Packages)!=1||m.Packages[0]!=m.Path||checksums[key]==""||checksums[key+"/go.mod"]==""||
                                    m.Sum!=checksums[key]||m.GoModSum!=checksums[key+"/go.mod"]{return false}
                            }
                            return true
                        }
                        if !matchesModules(receipt.Modules){t.Fatal("different actual fixture module checksum or language receipt")}
                        // Copied stale module metadata cannot borrow the
                        // correct enclosing go.sum hash or runtime result.
                        bad:=append([]typedIRArchivedModulePin(nil),receipt.Modules...)
                        bad[0].Sum,bad[1].Sum=bad[1].Sum,bad[0].Sum
                        if matchesModules(bad){t.Fatal("accepted copied swapped module archive sums")}
                        bad=append([]typedIRArchivedModulePin(nil),receipt.Modules...)
                        bad[0].GoModSum,bad[1].GoModSum=bad[1].GoModSum,bad[0].GoModSum
                        if matchesModules(bad){t.Fatal("accepted copied swapped module manifest sums")}
                        bad=append([]typedIRArchivedModulePin(nil),receipt.Modules...)
                        bad[0].Language="1.23"
                        if matchesModules(bad){t.Fatal("accepted copied module language")}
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
