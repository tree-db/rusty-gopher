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

// Measured ordinary custom Usage callback and PrintDefaults parity.
// Exact native rows are frozen; each production test rechecks current translation and linked Rust.
func TestTypedIRGenericFlagUsageCallbackLinkedParity(t *testing.T) {
    source := typedIRGenericFlagUsageMeasuredMain
    mod := typedIRGenericFlagUsageMeasuredModule
    rows := []typedIRNumericParityArgvCase{
        {name:"default",args:[]string{},status:0,stdout:"name=\"world\" verbose=false\n",stderr:""},
        {name:"name_verbose",args:[]string{"-name","aloha","-v"},status:0,stdout:"name=\"aloha\" verbose=true\n",stderr:""},
        {name:"explicit_usage",args:[]string{"-usage"},status:0,stdout:"continued\n",stderr:"usage callback\n  -name name\n    \tgreet name (default \"world\")\n  -usage\n    \tshow usage and return\n  -v\tverbose output\n"},
        {name:"help",args:[]string{"-h"},status:0,stdout:"",stderr:"usage callback\n  -name name\n    \tgreet name (default \"world\")\n  -usage\n    \tshow usage and return\n  -v\tverbose output\n"},
        {name:"unknown",args:[]string{"-unknown"},status:2,stdout:"",stderr:"flag provided but not defined: -unknown\nusage callback\n  -name name\n    \tgreet name (default \"world\")\n  -usage\n    \tshow usage and return\n  -v\tverbose output\n"},
        {name:"invalid_bool",args:[]string{"-v=bad"},status:2,stdout:"",stderr:"invalid boolean value \"bad\" for -v: parse error\nusage callback\n  -name name\n    \tgreet name (default \"world\")\n  -usage\n    \tshow usage and return\n  -v\tverbose output\n"},
    }
    for _, readable := range []bool{false,true} {
        name := "default"
        if readable {name="readable"}
        t.Run(name,func(t *testing.T){
            empty:=""
            typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,0,"",&empty,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
                root,err:=filepath.EvalSymlinks(t.TempDir())
                if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary Usage source root",err)}
                inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte(mod),filepath.Join(root,"main.go"):[]byte(source)}
                for path,data:=range inputs{if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}}
                return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},
                    ordinaryArgvMatrix:&typedIRNumericParityArgvMatrix{argv0:"flag-usage-neutral",rows:rows},
                    verifyEmission:func(t *testing.T,generated string){
                        read:=func(name string)[]byte{t.Helper();raw,err:=os.ReadFile(filepath.Join(generated,name));if err!=nil{t.Fatal(err)};return raw}
                        var manifest struct{Schema,Backend string;Files []Entry}
                        if err:=json.Unmarshal(read("go2rust-manifest.json"),&manifest);err!=nil||manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{t.Fatal("different ordinary flag source manifest",err)}
                        row:=manifest.Files[0]
                        if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!="example.test/flag_usage"||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(source))){t.Fatal("different ordinary flag source counterpart",row)}
                        var flag struct{Schema string;Private bool `json:"private_process_backing_only"`;Direct bool `json:"direct_user_os_owner"`;Operations []struct{Operation string};Startup []string `json:"startup_action_order"`;Usage struct{Frame IRSymbolID;Physical []struct{Operation string};Defaults int `json:"defaults_calls"`} `json:"usage_callback"`}
                        if err:=json.Unmarshal(read("go2rust-stock-flag-command.json"),&flag);err!=nil||flag.Schema!="go2rust-stock-flag-command/v2"||flag.Private||!flag.Direct||flag.Usage.Frame==0||flag.Usage.Defaults!=1||!reflect.DeepEqual(flag.Startup,[]string{"iter","flag"}){t.Fatal("different ordinary flag source receipt",err)}
                        var ops []string;for _,op:=range flag.Operations{ops=append(ops,op.Operation)}
                        if !reflect.DeepEqual(ops,[]string{"String","Bool","Bool","Parse","PrintDefaults"}){t.Fatal("different ordinary flag operation roster",ops)}
                        var physical []string;for _,op:=range flag.Usage.Physical{physical=append(physical,op.Operation)}
                        if !reflect.DeepEqual(physical,[]string{"Usage callback reference","Usage store","Usage load","Usage indirect call"}){t.Fatal("different ordinary Usage physical roster",physical)}
                        var process struct{Schema string;Direct bool `json:"direct_user_os_owner"`;Operations []string;StreamSites int `json:"stream_sites"`;Source *int `json:"args_actual_checked_source_sites"`;Physical *int `json:"args_actual_physical_loads"`}
                        if err:=json.Unmarshal(read("go2rust-stock-process-exit.json"),&process);err!=nil||process.Schema!="go2rust-ordinary-flag-private-backing-with-inherited-streams/v1"||!process.Direct||process.StreamSites!=1||process.Source==nil||*process.Source!=0||process.Physical==nil||*process.Physical!=0||!reflect.DeepEqual(process.Operations,[]string{"fmt.Fprintf(inherited standard stream)"}){t.Fatal("different private ordinary flag backing",err)}
                    }}
            },"",readable)
        })
    }
}
