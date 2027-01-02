package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "os"
    "path/filepath"
    "testing"
)

// This exact original latent.go exercises valid finite scalar and bulk transforms
// and reversible signed numeric mappings. It is not a whole TreeDB or whole PCO claim.
func TestTypedIRTreeDBPCOLatentCurrentCLIParity(t *testing.T) {
    const module="example.invalid/treedb-pco-latent"
    const expected=`i32 0 -2147483648 0 -2147483648 true true
i32 1 -123 2147483525 -123 true true
i32 2 -1 2147483647 -1 true true
i32 3 0 2147483648 0 true true
i32 4 1 2147483649 1 true true
i32 5 42 2147483690 42 true true
i32 6 2147483647 4294967295 2147483647 true true
i32-tail 99 -99
i64 0 -9223372036854775808 0 -9223372036854775808 true true
i64 1 -123456789 9223372036731319019 -123456789 true true
i64 2 -1 9223372036854775807 -1 true true
i64 3 0 9223372036854775808 0 true true
i64 4 1 9223372036854775809 1 true true
i64 5 42 9223372036854775850 42 true true
i64 6 9223372036854775807 18446744073709551615 9223372036854775807 true true
i64-tail 99 -99
f32 0 3242721280 1052246015 3242721280 true true
f32 1 3214934016 1080033279 3214934016 true true
f32 2 2147483648 2147483647 2147483648 true true
f32 3 0 2147483648 0 true true
f32 4 1040187392 3187671040 1040187392 true true
f32 5 1110048768 3257532416 1110048768 true true
f32-tail 99 1069547520
f64 0 13846598529327300608 4600145544382251007 13846598529327300608 true true
f64 1 13831680355561635840 4615063718147915775 13831680355561635840 true true
f64 2 9223372036854775808 9223372036854775807 9223372036854775808 true true
f64 3 0 9223372036854775808 0 true true
f64 4 4593671619917905920 13817043656772681728 4593671619917905920 true true
f64 5 4631178160564600832 13854550197419376640 4631178160564600832 true true
f64-tail 99 4609434218613702656
empty 0 0 1052246015 4600145544382251007
`
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        aliases:map[string]string{module:"treedb_pco_latent",module+"/pco":"pco"},
        packages:map[string]string{"main.go":module,"pco/latent.go":module+"/pco","pco/latent_exercise.go":module+"/pco"},
        expectedStderr:expected,
        sourceLoader:func(t *testing.T)map[string]string {
            t.Helper()
            root:=filepath.Join("..","..","testdata","typed_ir","treedb_pco_latent")
            read:=func(name string,n int,hash string)string{
                t.Helper()
                p:=filepath.Join(root,filepath.FromSlash(name))
                info,err:=os.Lstat(p)
                if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(n){t.Fatal("different exact latent input",name,err)}
                raw,err:=os.ReadFile(p);sum:=sha256.Sum256(raw)
                if err!=nil||len(raw)!=n||hex.EncodeToString(sum[:])!=hash{t.Fatal("different exact latent bytes",name,err)}
                return string(raw)
            }
            read("LICENSE-TreeDB",1071,"6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb")
            read("actual-evidence.json",5564,"79c9e69974c755b38f0151c79a1bb1f2980fa15f9e613c66464dcb5122e58716")
            if read("expected.stderr",1445,"19d458a5b8a03dada7ad75a9985570a2284ce732a121b12c9baef7593ffc171f")!=expected{t.Fatal("different actual frozen latent oracle")}
            return map[string]string{
                "main.go":read("main.go.txt",90,"d36ebf71c9c7fcf9612021c739b8fe22590726736bcbb3d655f9c20e640c98b7"),
                "pco/latent.go":read("pco/latent.go.txt",2717,"7021f15d5fecd427d49c10c7781eee7ed252e0e194c803df821690b66549727e"),
                "pco/latent_exercise.go":read("pco/latent_exercise.go.txt",2106,"384d758dabef47a78902cd4b87b461fe1ffadbc9169de048a439f8763cc38f77"),
                "go.mod":read("go.mod.txt",52,"28b913a7852541640e4af5cb895b9747eb6cb9dfef8f31c0e5d5a993057fa9ae"),
            }
        },
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,layout:=range []string{plain,readable}{
                raw:=readFile(layout,"src/go/pco/latent.rs")
                if bytes.Count(raw,[]byte(".to_bits()"))!=4||bytes.Count(raw,[]byte("::from_bits("))!=4||bytes.Count(raw,[]byte(".index_place("))!=16{t.Fatal("different original latent counterpart marker census",layout)}
            }
        },
    })
}
