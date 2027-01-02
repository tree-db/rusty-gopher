package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "os"
    "path/filepath"
    "testing"
)

// This selected original ALP closure exercises valid finite transforms
// and parameter selection. It is not a whole TreeDB or whole PCO claim.
func TestTypedIRTreeDBALPRoundEvenCurrentCLIParity(t *testing.T) {
    const module="example.invalid/treedb-alp-finite"
    const expected=`f64 0 125 true 4608308318706860032 4608308318706860032
f64 1 -25 true 13836183955189006336 13836183955189006336
f64 2 0 true 0 0
f64 3 1200 true 4622945017495814144 4622945017495814144
f64 4 125 true 4593671619917905920 4593671619917905920
f32 0 125 true 1067450368 1067450368
f32 1 -25 true 3223322624 3223322624
f32 2 0 true 0 0
f32 3 1200 true 1094713344 1094713344
f32 4 125 true 1040187392 1040187392
sample 0 0
sample 1 3
sample 127 254
sample 255 512
select64-integer 0 0 true
select64-mixed 2 0 true
select64-sampled 1 0 true
select32-integer 0 0 true
select32-mixed 2 0 true
select32-sampled 3 0 true
`
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        aliases:map[string]string{module:"treedb_alp_finite",module+"/pco":"pco"},
        packages:map[string]string{"main.go":module,"pco/alp.go":module+"/pco","pco/alp_exercise.go":module+"/pco"},
        expectedStderr:expected,
        sourceLoader:func(t *testing.T)map[string]string {
            t.Helper()
            root:=filepath.Join("..","..","testdata","typed_ir","treedb_alp_round_even")
            read:=func(name string,n int,hash string)string{
                t.Helper()
                p:=filepath.Join(root,filepath.FromSlash(name))
                info,err:=os.Lstat(p)
                if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(n){t.Fatal("different exact ALP input",name,err)}
                raw,err:=os.ReadFile(p);sum:=sha256.Sum256(raw)
                if err!=nil||len(raw)!=n||hex.EncodeToString(sum[:])!=hash{t.Fatal("different exact ALP bytes",name,err)}
                return string(raw)
            }
            read("LICENSE-TreeDB",1071,"6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb")
            read("actual-evidence.json",8225,"6324d86a7f938db3c3cd03bd522dfac6b56ee6e4a6e0a5057bcba3c83318f646")
            if read("expected.stderr",610,"e2af4fc77c5a6a3ba23305d96ccf25aca584ec80259a53cfa73e2c2c227dd6e7")!=expected{t.Fatal("different actual frozen ALP oracle")}
            return map[string]string{
                "main.go":read("main.go.txt",96,"15cc2bf1c1881d2f1b05f41a7d2b6f015905121d7233b51c995a8b68941c9fcb"),
                "pco/alp.go":read("pco/alp.go.txt",5420,"a3905a54a510ba572186a55d3b69fad37ee1d5ca612643c6e12296fab2d3bd7c"),
                "pco/alp_exercise.go":read("pco/alp_exercise.go.txt",1358,"6c661939f37aaab4ff4f55986039efd47a8f3a1af7e30ef00d7527ff7384267c"),
                "go.mod":read("go.mod.txt",52,"d7761f1ddccea3698fe346f1298b52e348db6ae5a19150dc99f0cc30cf2d318d"),
            }
        },
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,layout:=range []string{plain,readable}{
                raw:=readFile(layout,"src/go/pco/alp.rs")
                if bytes.Count(raw,[]byte(".round_ties_even()"))!=2||bytes.Count(raw,[]byte("<= 0x3fe0000000000000u64"))!=2{t.Fatal("different selected ALP RoundToEven counterpart",layout)}
            }
        },
    })
}
