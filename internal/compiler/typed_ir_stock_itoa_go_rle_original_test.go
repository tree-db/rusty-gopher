package compiler

import (
    "crypto/sha256"
    "fmt"
    "path/filepath"
    "strings"
    "testing"
)

// Original kirkegaard/go-rle commit a429ae7b24300ba8916a10c6619063d1037efb03,
// canonical pkg/rle tree 1fd0c7dc630afdbfa5c1ce09e11e3b705edd983d. Preserve
// the upstream module root AND nested pkg/rle paths. The three staged
// provenance descriptors authenticate the five original leaves; they are
// not additional upstream source files. Earlier legacy parity supplies
// no typed-IR runtime evidence. This is the real default original-unit
// route, not the unsupported readable-unit layout or an app rewrite.
func TestTypedIRStockItoaOriginalGoRLEParity(t *testing.T){
    typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
        t.Helper()
        pins:=map[string]string{
            "GIT-BLOBS": "2ef8d8f3c8e8dbd01c478661c535e1355d7776f0717fb83d907fbbd1bacba7db",
            "SHA256SUMS": "3aad5687a29b46763b7e5c50aca140094061d780c6aeea7295d2aed730e096b2",
            "SOURCE.md": "6a7e25295f29274905b0360c0902652bb3f12d4fa5c5cede021906e4275d8647",
            "LICENSE": "be8f3266f893bef08c9c1aa312b866efc3b58aa6e73ee1b8855d4f3d39c12acc",
            "go.mod": "5d4ed7d69ebf0a45dc28355938e5899cbd9db98fedce02c04205a8c3a18c2a3e",
            "go.sum": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
            "pkg/rle/rle.go": "a7753e3379f50886b11e03dd24d8d36f6adcc8f426b2bd0a4261dabb3fa5417e",
            "pkg/rle/rle_test.go": "2265f7450d5b791be630d1448db9516182b283381d1fa62d574ab30846fe420b",
        }
        names:=map[string]bool{}
        for name:=range pins{names[name]=true}
        root:=filepath.Join("..","..","upstream","go-rle-a429ae7")
        archive,err:=typedIRNestedUnitRead(root,names)
        if err!=nil{t.Fatal("different physical original go-rle archive",err)}
        for name,pin:=range pins{
            if fmt.Sprintf("%x",sha256.Sum256([]byte(archive[name])))!=pin{
                t.Fatal("different exact original go-rle archive bytes",name)
            }
        }
        source:=map[string]string{}
        for _,name:=range []string{"LICENSE","go.mod","go.sum","pkg/rle/rle.go","pkg/rle/rle_test.go"}{source[name]=archive[name]}
        seen:=map[string]bool{}
        for _,row:=range strings.Split(strings.TrimSuffix(archive["SHA256SUMS"],"\n"),"\n"){
            fields:=strings.Fields(row)
            if len(fields)!=2{t.Fatal("different original go-rle SHA256SUMS row",row)}
            name:=fields[1]
            if _,ok:=source[name];!ok||seen[name]||pins[name]!=fields[0]{t.Fatal("different original go-rle source pin",row)}
            seen[name]=true
        }
        if len(seen)!=len(source){t.Fatal("incomplete original go-rle source manifest")}
        const pkg="github.com/kirkegaard/go-rle/pkg/rle"
        roots:=map[string]typedIRMathUnitTestRoot{}
        for _,name:=range []string{"TestEncode","TestDecode"}{
            roots[name]=typedIRMathUnitTestRoot{Name:name,Package:pkg,Go:"pkg/rle/rle_test.go"}
        }
        t.Logf("actual pinned original go-rle five upstream leaves and three archive descriptors; source manifest SHA256 %x",sha256.Sum256([]byte(archive["SHA256SUMS"])))
        return typedIRMathUnitFixture{source:source,roots:roots,nativePackage:pkg,stockIter:true,packageArg:"./pkg/rle"}
    })
    t.Log("actual original go-rle two Test roots: native Go and Go-free typed-IR Rust debug/release")
}
