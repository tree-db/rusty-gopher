package compiler

import (
    "bytes"
    "strings"
    "testing"
)

// Three complete, independently pinned Go1.26.3 generics programs
// already admitted by the pristine typed-IR compiler in both layouts.
// Keep the untouched original filenames and bytes. Fresh native Go
// and Go-free generated Rust debug/release must actually execute;
// there is no retained native observation or source-only success
// substituted for whole-command qualification.
func TestTypedIRUntouchedOfficialGenericCallableDictionaryProductionParity(t *testing.T){
    for _,row:=range []struct{
        name,path,blob,module,alias,method string
        length int
        noinline bool
    }{
        {"devirtualize1","devirtualize1.go","fb26225e6e8c46af3ced9f78d528b1a1b0cee033","example.test/official-devirtualize1","official_devirtualize1","M1",318,false},
        {"devirtualize2","devirtualize2.go","ca6dc8fa86bdc5e020c490ea6bea1a602fbf5c2c","example.test/official-devirtualize2","official_devirtualize2","M2",363,false},
        {"dictionaryCapture-noinline","dictionaryCapture-noinline.go","4c5e7ec7a6e008b8c0aecadbc4488549a717692e","example.test/official-dictionaryCapture-noinline","official_dictionary_capture_noinline","",1850,true},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
                layout:"readable",
                sourceLoader:func(t *testing.T)map[string]string{
                    t.Helper()
                    raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/"+row.path,row.blob)
                    if len(raw)!=row.length{t.Fatal("different complete original generic callable source")}
                    // The SDK dictionary test has a precise native run
                    // directive. Preserve its bytes and apply the one
                    // canonical flag only to the independent native build.
                    directive:="// run\n"
                    if row.noinline{directive="// run -gcflags=\"-l\"\n"}
                    if !strings.HasPrefix(string(raw),directive){t.Fatal("different original SDK native run directive")}
                    return map[string]string{"go.mod":"module "+row.module+"\n\ngo 1.26.3\n",row.path:string(raw)}
                },
                aliases:map[string]string{row.module:row.alias},
                packages:map[string]string{row.path:row.module},
                canonicalNativeNoInline:row.noinline,
                verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
                    t.Helper()
                    counterpart:="src/go/"+strings.TrimSuffix(row.path,".go")+".rs"
                    for _,dir:=range []string{plain,readable}{
                        body:=readFile(dir,counterpart)
                        if !row.noinline{
                            // These two different source paths must retain
                            // actual interface assertion and method invoke
                            // on the original dynamic pointer type.
                            if bytes.Count(body,[]byte(".assert_interface("))!=1||
                                bytes.Count(body,[]byte(".bind_method::<(),()>("))!=1||
                                !bytes.Contains(body,[]byte("name: \"*main.S\""))||
                                !bytes.Contains(body,[]byte("_g_"+row.method+"(")){
                                t.Fatal("different actual generic pointer/interface dispatch source",row.name,dir)
                            }
                        }else{
                            // The richer independent SDK program exercises
                            // retained generic direct functions, method
                            // expressions and interface-bound global values,
                            // including concrete ordered tuple results.
                            for _,want:=range []string{
                                "crate::go_callable::Func::direct(",
                                "crate::go_callable::Func::new(move",
                                "crate::go_callable::Func<(i64,), (i64, i64)>",
                                "crate::go_callable::Func<(), (i64, i64)>",
                                "_g_gg2","_g_hh2","_g_ii2",
                                "name: \"main.s[int]\"",
                            }{if !bytes.Contains(body,[]byte(want)){t.Fatal("missing actual retained generic callable source",want,dir)}}
                        }
                    }
                },
            })
        })
    }
}
