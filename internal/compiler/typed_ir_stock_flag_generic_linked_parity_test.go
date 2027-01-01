package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "reflect"
    "testing"
)

// This ordinary production CLI fixture is the original measured neutral
// command. Its exact argv/status/stream oracle includes Go's normal help
// and invalid-input exits, residual slice alias/capacity, and UTF-8 values.
// Each layout uses fresh native Go and standard Go-free Cargo debug/release.
func TestTypedIRGenericFlagCommandLinkedParity(t *testing.T) {
    source := "package main\n\nimport (\n\t\"flag\"\n\t\"fmt\"\n)\n\nvar greeting = flag.String(\"g\", \"Hello\", \"Greet with `greeting`\")\nvar reverse = flag.Bool(\"r\", false, \"reverse\")\n\nfunc main() {\n\tflag.Parse()\n\targs := flag.Args()\n\tretained := flag.Args()\n\tfmt.Printf(\"value=%q reverse=%t len=%d cap=%d\\n\", *greeting, *reverse, len(args), cap(args))\n\tfor _, arg := range args {\n\t\tfmt.Printf(\"arg=%q\\n\", arg)\n\t}\n\tif len(args) > 0 {\n\t\targs[0] = \"changed\"\n\t\tfmt.Printf(\"alias=%q\\n\", retained[0])\n\t}\n}\n"
    mod := "module example.test/flag_matrix\n\ngo 1.26.3\n"
    rows := []typedIRNumericParityArgvCase{
        {name:"bad_syntax",args:[]string{"---g"},status:2,stdout:"",stderr:"bad flag syntax: ---g\nUsage of flag-neutral:\n  -g greeting\n    \tGreet with greeting (default \"Hello\")\n  -r\treverse\n"},
        {name:"dash_string",args:[]string{"-g","-r","tail"},status:0,stdout:"value=\"-r\" reverse=false len=1 cap=1\narg=\"tail\"\nalias=\"changed\"\n",stderr:""},
        {name:"default",args:[]string{},status:0,stdout:"value=\"Hello\" reverse=false len=0 cap=0\n",stderr:""},
        {name:"empty",args:[]string{"-g",""},status:0,stdout:"value=\"\" reverse=false len=0 cap=0\n",stderr:""},
        {name:"first_position",args:[]string{"lead","-g","ignored"},status:0,stdout:"value=\"Hello\" reverse=false len=3 cap=3\narg=\"lead\"\narg=\"-g\"\narg=\"ignored\"\nalias=\"changed\"\n",stderr:""},
        {name:"help",args:[]string{"-h"},status:0,stdout:"",stderr:"Usage of flag-neutral:\n  -g greeting\n    \tGreet with greeting (default \"Hello\")\n  -r\treverse\n"},
        {name:"implicit_bool",args:[]string{"-r"},status:0,stdout:"value=\"Hello\" reverse=true len=0 cap=0\n",stderr:""},
        {name:"inline_separator",args:[]string{"--g=世界","--r=false","--","-dash","world"},status:0,stdout:"value=\"世界\" reverse=false len=2 cap=2\narg=\"-dash\"\narg=\"world\"\nalias=\"changed\"\n",stderr:""},
        {name:"invalid_bool",args:[]string{"-r=bad"},status:2,stdout:"",stderr:"invalid boolean value \"bad\" for -r: parse error\nUsage of flag-neutral:\n  -g greeting\n    \tGreet with greeting (default \"Hello\")\n  -r\treverse\n"},
        {name:"missing",args:[]string{"-g"},status:2,stdout:"",stderr:"flag needs an argument: -g\nUsage of flag-neutral:\n  -g greeting\n    \tGreet with greeting (default \"Hello\")\n  -r\treverse\n"},
        {name:"repeat",args:[]string{"-g","first","-g","second","-r","-r=0"},status:0,stdout:"value=\"second\" reverse=false len=0 cap=0\n",stderr:""},
        {name:"separate",args:[]string{"-g","aloha","-r","tail"},status:0,stdout:"value=\"aloha\" reverse=true len=1 cap=1\narg=\"tail\"\nalias=\"changed\"\n",stderr:""},
        {name:"unknown",args:[]string{"-unknown"},status:2,stdout:"",stderr:"flag provided but not defined: -unknown\nUsage of flag-neutral:\n  -g greeting\n    \tGreet with greeting (default \"Hello\")\n  -r\treverse\n"},
    }
    for _, readable := range []bool{false,true} {
        name := "default"
        if readable {name="readable"}
        t.Run(name,func(t *testing.T){
            empty:=""
            typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,0,"",&empty,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
                root,err:=filepath.EvalSymlinks(t.TempDir())
                if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary flag source root",err)}
                inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte(mod),filepath.Join(root,"main.go"):[]byte(source)}
                for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
                return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},
                    ordinaryArgvMatrix:&typedIRNumericParityArgvMatrix{argv0:"flag-neutral",rows:rows},
                    verifyEmission:func(t *testing.T,generated string){
                        read:=func(name string)[]byte{t.Helper();raw,err:=os.ReadFile(filepath.Join(generated,name));if err!=nil{t.Fatal(err)};return raw}
                        var manifest struct{Schema,Backend string;Files []Entry}
                        if err:=json.Unmarshal(read("go2rust-manifest.json"),&manifest);err!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{t.Fatal("different ordinary flag source manifest",err)}
                        row:=manifest.Files[0]
                        if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!="example.test/flag_matrix"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){t.Fatal("different ordinary flag source counterpart",row)}
                        var flag struct{Schema string;Private bool `json:"private_process_backing_only"`;Direct bool `json:"direct_user_os_owner"`;Operations []struct{Operation string};Startup []string `json:"startup_action_order"`}
                        if err:=json.Unmarshal(read("go2rust-stock-flag-command.json"),&flag);err!=nil||flag.Schema!="go2rust-stock-flag-command/v1"||!flag.Private||flag.Direct||!reflect.DeepEqual(flag.Startup,[]string{"iter","flag"}){t.Fatal("different ordinary flag source receipt",err)}
                        var ops []string;for _,op:=range flag.Operations{ops=append(ops,op.Operation)}
                        if !reflect.DeepEqual(ops,[]string{"String","Bool","Parse","Args","Args"}){t.Fatal("different ordinary flag operation roster",ops)}
                        var process struct{Schema string;Direct bool `json:"direct_user_os_owner"`;Operations []json.RawMessage}
                        if err:=json.Unmarshal(read("go2rust-stock-process-exit.json"),&process);err!=nil||process.Schema!="go2rust-ordinary-flag-private-process-backing/v1"||process.Direct||len(process.Operations)!=0{t.Fatal("different private ordinary flag backing",err)}
                    }}
            },"",readable)
        })
    }
}
