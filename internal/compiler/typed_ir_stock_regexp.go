package compiler

// Bounded ordinary typed-IR regexp native owner. Stock source, actual
// typed operation, finite pattern origins, and runtime assets are separate
// rejoined obligations. No application identity or arbitrary pattern parser.
import (
    _ "embed"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "regexp/syntax"
    "runtime"
    "sort"
    "strconv"
    "strings"
    "unicode"
)

//go:embed runtime/go_regexp.rs
var typedIRRegexpRust []byte

type typedIRRegexpOwner struct{
    pkg *types.Package
    nominal *types.Named
    pointer *types.Pointer
    compile *types.Func
    methods map[*types.Func]string
}
func typedIRRegexpCheckedOwner(p *IRProgram)(*typedIRRegexpOwner,error){
    if p==nil||!p.StockPaths["regexp"]{return nil,nil}
    var pkg *types.Package
    for _,r:=range p.Packages[1:]{
        if r.Source==nil||r.Source.Type==nil{return nil,fmt.Errorf("missing actual regexp source owner")}
        for _,imp:=range r.Source.Type.Imports(){if imp.Path()=="regexp"&&p.packageIDs[imp]==0{
            if pkg!=nil&&pkg!=imp{return nil,fmt.Errorf("different actual regexp import objects")};pkg=imp
        }}
    }
    if pkg==nil{return nil,nil}
    if p.Compiler==nil||p.Compiler.ext==nil||!pkg.Complete(){return nil,fmt.Errorf("missing actual canonical regexp importer")}
    actual,err:=p.Compiler.ext.Import("regexp");if err!=nil||actual!=pkg{return nil,fmt.Errorf("different canonical regexp package")}
    ob,ok:=pkg.Scope().Lookup("Regexp").(*types.TypeName)
    if !ok||ob.Pkg()!=pkg{return nil,fmt.Errorf("missing actual canonical Regexp")}
    named,ok:=types.Unalias(ob.Type()).(*types.Named)
    if !ok||named.Obj()!=ob||typedIRParamLen(named.TypeParams())!=0{return nil,fmt.Errorf("different canonical Regexp nominal")}
    shape,ok:=named.Underlying().(*types.Struct)
    fields:=[]string{"expr","prog","onepass","numSubexp","maxBitStateLen","subexpNames","prefix","prefixBytes","prefixRune","prefixEnd","mpool","matchcap","prefixComplete","cond","minInputLen","longest"}
    if !ok||shape.NumFields()!=len(fields){return nil,fmt.Errorf("different canonical private Regexp record")}
    for j,name:=range fields{f:=shape.Field(j);if f.Name()!=name||f.Pkg()!=pkg||f.Embedded()||f.Exported(){return nil,fmt.Errorf("different actual private Regexp field")}}
    ptr:=types.NewPointer(named)
    fn,ok:=pkg.Scope().Lookup("MustCompile").(*types.Func)
    if !ok||fn.Pkg()!=pkg||fn.Origin()!=fn{return nil,fmt.Errorf("missing actual canonical MustCompile")}
    sig,ok:=fn.Type().(*types.Signature)
    str:=types.Typ[types.String]
    if !ok||sig.Recv()!=nil||!irStdSignature(sig,false,[]types.Type{str},[]types.Type{ptr}){return nil,fmt.Errorf("different canonical MustCompile signature")}
    o:=&typedIRRegexpOwner{pkg:pkg,nominal:named,pointer:ptr,compile:fn,methods:map[*types.Func]string{}}
    methods:=types.NewMethodSet(ptr)
    for _,row:=range []struct{name,operation string;params,results []types.Type}{
        {"MatchString","match_string",[]types.Type{str},[]types.Type{types.Typ[types.Bool]}},
        {"FindStringSubmatchIndex","find_string_submatch_index",[]types.Type{str},[]types.Type{types.NewSlice(types.Typ[types.Int])}},
        {"ReplaceAllString","replace_all_string",[]types.Type{str,str},[]types.Type{str}},
    }{
        sel:=methods.Lookup(pkg,row.name)
        if sel==nil||len(sel.Index())!=1{return nil,fmt.Errorf("missing actual canonical regexp method")}
        method,ok:=sel.Obj().(*types.Func)
        if !ok||method==nil{return nil,fmt.Errorf("different canonical regexp method object")}
        sig,yes:=method.Type().(*types.Signature)
        if !yes||method.Pkg()!=pkg||method.Origin()!=method||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||
            !irStdSignature(typedIRSignatureWithoutReceiver(sig),false,row.params,row.results){return nil,fmt.Errorf("different canonical regexp method signature")}
        o.methods[method]=row.operation
    }
    return o,nil
}
func(o *typedIRRegexpOwner) ptr(t types.Type)bool{return o!=nil&&t!=nil&&types.Identical(types.Unalias(t),o.pointer)}
func(o *typedIRRegexpOwner) value(t types.Type)bool{return o!=nil&&t!=nil&&types.Identical(types.Unalias(t),o.nominal)}
func typedIRRegexpNativeReceiver(p *IRProgram,ref typedIRCallableRef)(types.Type,bool,error){
    if ref.Origin==nil||ref.Origin.Pkg()==nil||ref.Origin.Pkg().Path()!="regexp"{return nil,false,nil}
    o,err:=typedIRRegexpCheckedOwner(p);if err!=nil{return nil,true,err}
    if o==nil||o.methods[ref.Origin]==""{return nil,false,nil}
    if ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Selection==nil||ref.ReceiverBase==nil||
        !o.ptr(ref.ReceiverType)||len(ref.ReceiverPath)!=0||ref.Selection.Obj()!=ref.Origin||
        len(ref.Selection.Index())!=1{return nil,true,fmt.Errorf("unproved canonical regexp receiver")}
    return o.pointer,true,nil
}

// Actual selected Go1.26.3 linux/amd64/v1 CGO0 dependency closure.
// Runtime's mandatory process closure is separate from the regexp delta.
var typedIRRegexpRuntimeBaseline = []string{"internal/abi","internal/asan","internal/bytealg","internal/byteorder","internal/chacha8rand","internal/coverage/rtcov","internal/cpu","internal/goarch","internal/godebugs","internal/goexperiment","internal/goos","internal/msan","internal/profilerecord","internal/race","internal/runtime/atomic","internal/runtime/cgroup","internal/runtime/exithook","internal/runtime/gc","internal/runtime/gc/scan","internal/runtime/maps","internal/runtime/math","internal/runtime/pprof/label","internal/runtime/sys","internal/runtime/syscall/linux","internal/strconv","internal/stringslite","internal/trace/tracev2","math/bits","runtime","unsafe"}
type typedIRRegexpStartupRow struct {
    name string
    selected, ignored, asm, ignoredAsm, imports []string
    physical map[string]string
}
var typedIRRegexpStartupRows=map[string]typedIRRegexpStartupRow{
    "bytes":{name:"bytes", selected:[]string{"buffer.go","bytes.go","iter.go","reader.go"}, ignored:[]string{"bytes_js_wasm_test.go"}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"errors","internal/bytealg","io","iter","math/bits","unicode","unicode/utf8","unsafe"},physical:map[string]string{
        "buffer.go":"4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
        "bytes.go":"2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c",
        "bytes_js_wasm_test.go":"c88682cbf01293171b452e8c295565e96eb791cb7a7542b9d1290ab17108f7ea",
        "iter.go":"628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f",
        "reader.go":"5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab",
    }},
    "cmp":{name:"cmp", selected:[]string{"cmp.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{},physical:map[string]string{
        "cmp.go":"9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b",
    }},
    "errors":{name:"errors", selected:[]string{"errors.go","join.go","wrap.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/reflectlite","unsafe"},physical:map[string]string{
        "errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
        "join.go":"87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba",
        "wrap.go":"098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40",
    }},
    "internal/reflectlite":{name:"reflectlite", selected:[]string{"swapper.go","type.go","value.go"}, ignored:[]string{}, asm:[]string{"asm.s"}, ignoredAsm:[]string{}, imports:[]string{"internal/abi","internal/goarch","internal/unsafeheader","runtime","unsafe"},physical:map[string]string{
        "asm.s":"f92c821a60f978ed528d1bfe5846212b5047eba1628f7735abcd95e9f444e9e5",
        "swapper.go":"9e94a5d672db8bf6e0b3a4dba575e0345e069a0d2fefafc7c98ac9a93e126f64",
        "type.go":"5ce048cf76070f0c0734694bc5c15e96886bd44f726c32f5f72ca33a1c5f94dd",
        "value.go":"37526f8c1c775bf455060cd93c6cfcc2518ba0de38f63d78cdd1def75b597212",
    }},
    "internal/sync":{name:"sync", selected:[]string{"hashtriemap.go","mutex.go","runtime.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/abi","internal/goarch","internal/race","sync/atomic","unsafe"},physical:map[string]string{
        "hashtriemap.go":"ac36cd5db5c5c659b17255056d88b25c132ed1550bc35c1437be70e0e7d537cc",
        "mutex.go":"0535ca03e44cb62cf3e4a511b989ffd0f08ec899d864e2a817b77c4025bec48c",
        "runtime.go":"e3445cf3a17f6b322cb3136e30a28eab7a70c0f37fac44ba5dc7912a19930a17",
    }},
    "internal/synctest":{name:"synctest", selected:[]string{"synctest.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/abi","unsafe"},physical:map[string]string{
        "synctest.go":"3291fd3debb2430be3017c9a3cd783ad4d1a2791d8b4133b473a11a29e250449",
    }},
    "internal/unsafeheader":{name:"unsafeheader", selected:[]string{"unsafeheader.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"unsafe"},physical:map[string]string{
        "unsafeheader.go":"aeb2bf9d6c18b361ef4d2830dd63675960268432a4c5dd6131a374d654094da4",
    }},
    "io":{name:"io", selected:[]string{"io.go","multi.go","pipe.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"errors","sync"},physical:map[string]string{
        "io.go":"3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
        "multi.go":"acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
        "pipe.go":"75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
    }},
    "iter":{name:"iter", selected:[]string{"iter.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/race","runtime","unsafe"},physical:map[string]string{
        "iter.go":"ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019",
    }},
    "regexp":{name:"regexp", selected:[]string{"backtrack.go","exec.go","onepass.go","regexp.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"bytes","io","regexp/syntax","slices","strconv","strings","sync","unicode","unicode/utf8"},physical:map[string]string{
        "backtrack.go":"ac5a1e4cf49b1c7f4372c0a7c2e8d156100c17d3a114fcf9539f55d223d06092",
        "exec.go":"cc9fda63ad7056d4c4abaaa49c00470f726be35ccee53f1c3fe73259e9634dd5",
        "onepass.go":"fd0e29803438c6ea3021c78227d4f69de163f693e82c155dc62d721eaacbd24b",
        "regexp.go":"addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772",
    }},
    "regexp/syntax":{name:"syntax", selected:[]string{"compile.go","doc.go","op_string.go","parse.go","perl_groups.go","prog.go","regexp.go","simplify.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"slices","sort","strconv","strings","sync","unicode","unicode/utf8"},physical:map[string]string{
        "compile.go":"2e1f753be77bf1fa54aed2a7f98932394324b82c91109e19d93283f482f7ee01",
        "doc.go":"d61fed6f5a70cb4a0883f2c70da086d52edc80faf79ecb33a95393f28f24711e",
        "op_string.go":"391e4d0f59334da7c36c0a32f0a661139f181aecb2f7c209ca63280b030dfa0a",
        "parse.go":"d0f657113901da39d6118e4172206a0358b71c96ef43051cc0a741a0a4d04820",
        "perl_groups.go":"d060a0645b60b210eaec7c3dba6d554dc297c14fe71cdbcc9c25b4fc7562c3a4",
        "prog.go":"7a24ebd22eec504ceaeffbd33641ae330d3ca666d54f6a29ce6d96fc127e6c64",
        "regexp.go":"72fad4645d96cf8b0ef0ea4a9dae21f09e7bea090d1bdd500732d811982b2192",
        "simplify.go":"d22b48ecde668bc22cd8998492c752ec088da5d027d61b7f04f7a9298796eec0",
    }},
    "slices":{name:"slices", selected:[]string{"iter.go","slices.go","sort.go","zsortanyfunc.go","zsortordered.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"cmp","iter","math/bits","unsafe"},physical:map[string]string{
        "iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
        "slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
        "sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
        "zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
        "zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
    }},
    "sort":{name:"sort", selected:[]string{"search.go","slice.go","sort.go","zsortfunc.go","zsortinterface.go"}, ignored:[]string{"gen_sort_variants.go"}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/reflectlite","math/bits","slices"},physical:map[string]string{
        "gen_sort_variants.go":"0c2986c0c298521ccace8efceb71d6d3703f58b1b2aaefea1c335b87054dc207",
        "search.go":"78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686",
        "slice.go":"842b1095d5a97a239e0d88726de1e7a7bbcf5bb7417e2d6a4dd7706dd6645ae9",
        "sort.go":"100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1",
        "zsortfunc.go":"35cdbcbc3a63372e12eebc815c249adfd420e9d783a99b0405998a7ccb00ac1a",
        "zsortinterface.go":"8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b",
    }},
    "strconv":{name:"strconv", selected:[]string{"bytealg.go","doc.go","isprint.go","number.go","quote.go"}, ignored:[]string{"bytealg_bootstrap.go","makeisprint.go"}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"errors","internal/bytealg","internal/strconv","internal/stringslite","unicode/utf8"},physical:map[string]string{
        "bytealg.go":"210ed5dd413d26575dabbb917c047ba52a144d133414f5e06b9595a4b30d3c60",
        "bytealg_bootstrap.go":"2d0fd3eb11f2db64c3c3212de4a3d99e6a344c0a3ac5dff0c925460e758814da",
        "doc.go":"aea030aeaf555c48ae648dad6421aca2cb9df369265ab31bb1cdf956dac8ce97",
        "isprint.go":"24114557c2b3cad7b80c8e71683831bfbe1c72eb99e8fd28a3a48eaf77705fb4",
        "makeisprint.go":"225e414c850c0aabd9cef26c098a393cc7f811a296a9379569a90d2ced4261ec",
        "number.go":"dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
        "quote.go":"6602960ec8777de9926c1d02fbf5cb0828d4aefa38083865f4af17b6892c09a2",
    }},
    "strings":{name:"strings", selected:[]string{"builder.go","clone.go","compare.go","iter.go","reader.go","replace.go","search.go","strings.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"},physical:map[string]string{
        "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
        "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
        "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
        "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
        "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
        "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
        "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
        "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
    }},
    "sync":{name:"sync", selected:[]string{"cond.go","map.go","mutex.go","once.go","oncefunc.go","pool.go","poolqueue.go","runtime.go","runtime2.go","rwmutex.go","waitgroup.go"}, ignored:[]string{"runtime2_lockrank.go"}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{"internal/race","internal/sync","internal/synctest","runtime","sync/atomic","unsafe"},physical:map[string]string{
        "cond.go":"324314fd3a484897ce540a242f9de85d00407040c8cd2ee7db5d5761f5d14d4f",
        "map.go":"ea2b7b418426ba83ed9b77c5926dcb28a6a94dc84b26ea7b581c782a36a646b4",
        "mutex.go":"3dec4264678744c4ce15a05ba0cc88e5e8b155f071b71d74eb7ed229ca72c114",
        "once.go":"3bc00bab32acd134ddf50c87fdbd1dd70502f224b7684a801a077dfe0a05eb3f",
        "oncefunc.go":"0853c1ad885c593d2810e601c495f00abe197b10d12b679f94badf3efe5fa365",
        "pool.go":"d03a971c04ba5be782e997ba2c20e24d313f3540595b0a51b52f0081143a29c2",
        "poolqueue.go":"25b900ffeb803a9ecd4c1926a5faaa3ba8d7b4adcd71bbfbd373cb8606910dae",
        "runtime.go":"a2be85512b59e11270b099f264581343cc1589bb782e03a476102406defd5f33",
        "runtime2.go":"5bc4014718a892af6591e26e6c87105a001b7d1d1f93c3ec4c289128c80f6ba4",
        "runtime2_lockrank.go":"425d173cb9125b8fb5f2b176705df1b0a9acf650015d6074bc7588d270c57c50",
        "rwmutex.go":"4ecc9b2fa7771cbe37e1670e4caefd7a28939683bfe1614fcf5e9d545261d17f",
        "waitgroup.go":"274e43a7cbc76eb0da4635a2680785200dfaf94d85e2d55cdd5122c76a4791d9",
    }},
    "sync/atomic":{name:"atomic", selected:[]string{"doc.go","doc_64.go","type.go","value.go"}, ignored:[]string{"doc_32.go"}, asm:[]string{"asm.s"}, ignoredAsm:[]string{"race.s"}, imports:[]string{"unsafe"},physical:map[string]string{
        "asm.s":"0d82e9b2a1e68008568b03a6eda89769a33d141beac22d20124e89e951d452d4",
        "doc.go":"fb448dacfc6b4d5c74ae203224dc31088c2cf45fc42391a4fdb04a47ccc62413",
        "doc_32.go":"851b68cecc0ce83d1d19fec013ae302694f889297b51008cb9d24e57ba3c44b4",
        "doc_64.go":"0434f660a650bc6a1eaf9b8c48205ed0ce8c18b53001e949dde7662d04bde9ea",
        "race.s":"02a09e8cbde7b3a7f8e83facc6c8987b02cbe9b79a694e7efd8f76e054b3f6d7",
        "type.go":"448abbf2d0dfe655fc8d096d2aed2fa37e43b10558c2132f1d0b17c8e4de69b9",
        "value.go":"e87f0ad5c37b11b69effbb2c58b34b3fd7d4d4300b9e83a63847ff3b4835b8cc",
    }},
    "unicode":{name:"unicode", selected:[]string{"casetables.go","digit.go","graphic.go","letter.go","tables.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{},physical:map[string]string{
        "casetables.go":"b70c5009086ffaef3d8191924481b9b2a39108afb42d9f2b979ecf670c77670c",
        "digit.go":"dfb14dbbcb918a6c7ee9be15293327d022f9d64a4c1a90f9c8049b682e799761",
        "graphic.go":"46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be",
        "letter.go":"b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe",
        "tables.go":"6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1",
    }},
    "unicode/utf8":{name:"utf8", selected:[]string{"utf8.go"}, ignored:[]string{}, asm:[]string{}, ignoredAsm:[]string{}, imports:[]string{},physical:map[string]string{
        "utf8.go":"3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
    }},
}
var typedIRRegexpStartupInitializerCensus=map[string]string{
    "bytes":"ccfca6b7cfa9c4aafde806269c05bb4aecf4e9211791ddf3bd9a8ca2f45d8e77", // 4 explicit RHS names
    "cmp":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "errors":"09f6ce22e88319735ebc58aca0ec7a1f528dfb1f8d948b39b4765cc94bf310e7", // 2 explicit RHS names
    "internal/reflectlite":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "internal/sync":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "internal/synctest":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "internal/unsafeheader":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "io":"d5dc0ae1310b3865a8d93896f7542cd8bec16a153b153ce708cf5430d3b83f53", // 14 explicit RHS names
    "iter":"debdb77829c60731c04228f1121eb9956878f4ebd4af2ae6c6f7166bde315df0", // 1 explicit RHS names
    "regexp":"adba8772e6dbfa5840f0f3a6f73ce42d7d61ad3d5f9c1505686f4843b81be466", // 5 explicit RHS names
    "regexp/syntax":"8ea9feba427297e3e8c9357914eba203b8219406f1ab4ac81d20fe20c159076d", // 26 explicit RHS names
    "slices":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "sort":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "strconv":"2711f06546166d0110813d9236f9fe6eadae7edef661a1fd42553c01eae82357", // 7 explicit RHS names
    "strings":"fa1f396279ff57382451bf44e98796112541236270cca69d4aa8d92846013ed7", // 1 explicit RHS names
    "sync":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", // 0 explicit RHS names
    "sync/atomic":"395ea9649e9964dc89422426f8967a63efce68881b03b0106b9eb6f6bc79e5e2", // 1 explicit RHS names
    "unicode":"2db32b341a76023e641ad3dd36081db4251397a86ed21f480c67d92c6f8f1d89", // 507 explicit RHS names
    "unicode/utf8":"3c37a26e8d4893a459ce0737b2f4a420aa7f7d09e3a4d45c49046fc78249bad4", // 2 explicit RHS names
}

func typedIRRegexpStartupMetadata(profile *typedIRStockProfile,root,host string) error {
    // Runtime's mandatory baseline is the actual graph reachable from
    // runtime in this very profile, not a name-only exemption.
    baseline:=map[string]bool{}
    for _,path:=range typedIRRegexpRuntimeBaseline{baseline[path]=true}
    visited:=map[string]bool{}
    var runtimeVisit func(string)error
    runtimeVisit=func(path string)error{
        if visited[path]{return nil}
        if !baseline[path]{return fmt.Errorf("different actual regexp runtime baseline dependency: %s",path)}
        meta,ok:=profile.packages[path]
        if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name==""||meta.ForTest!=""||len(meta.ImportMap)!=0{return fmt.Errorf("missing actual regexp runtime baseline metadata")}
        if _,err:=typedIRPrivateInitActualStockMetadata(profile,path,meta.Name);err!=nil{return err}
        if path!="unsafe"&&(meta.Export==""||len(profile.compiledGoFiles[path])==0){return fmt.Errorf("missing selected compiled runtime baseline")}
        visited[path]=true
        for _,dep:=range meta.Imports{if err:=runtimeVisit(dep);err!=nil{return err}}
        return nil
    }
    if err:=runtimeVisit("runtime");err!=nil{return err}
    if len(visited)!=len(baseline){return fmt.Errorf("different actual regexp runtime baseline census")}
    if _,err:=typedIRPrivateInitRuntimeBaselineFacts(profile);err!=nil{return err}
    if _,err:=typedIRPrivateInitNonraceFacts(profile);err!=nil{return err}
    // The only path used by errors.errorType is an immutable compiler
    // type descriptor read of (*error)(nil), then its element. Rejoin
    // the actual selected ABI source; no general unsafe/reflect grant.
    abi:=profile.packages["internal/abi"]
    abiDir,err:=filepath.EvalSymlinks(abi.Dir);if err!=nil{return err}
    compiled,err:=typedIRStockInventoryNames(abiDir,profile.compiledGoFiles["internal/abi"],true);if err!=nil{return err}
    for filename,sum:=range map[string]string{
        "type.go":"b7245bd743802e2b5eced71a1f87963c395c2536cd7ea1b77f2364d20a79bf3d",
        "escape.go":"494d85e5231a20cd88b56fbcf02028e927a56e62c8d4f7212c08156bbed58457",
        "iface.go":"a4d66e19e604838666eba4c6c71734eb5485d10983d386f9e0eef48edd71ebbf",
    }{
        if !typedIRProcessExitContainsOnce(abi.GoFiles,filename)||!typedIRProcessExitContainsOnce(compiled,filename){return fmt.Errorf("missing actual selected private descriptor source")}
        if err:=typedIRRegexpPinnedPath(root,"internal/abi/"+filename,sum);err!=nil{return err}
    }
    // Exact additional selected file inventory and actual import graph.
    // Both the original SDK and the executing parser's SDK pins are
    // checked. Only existing pure-Go source inventory and the two
    // independently pinned assembly exceptions are permitted.
    for path,row:=range typedIRRegexpStartupRows{
        if baseline[path]{return fmt.Errorf("overlapping actual regexp startup baseline")}
        meta,err:=typedIRPrivateInitActualStockMetadata(profile,path,row.name);if err!=nil{return err}
        if meta.Export==""||len(meta.ImportMap)!=0||
            len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.HFiles)+len(meta.MFiles)+len(meta.FFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0||
            !typedIRStockInventorySameSet(meta.GoFiles,row.selected)||!typedIRStockInventorySameSet(meta.IgnoredGoFiles,row.ignored)||
            !typedIRStockInventorySameSet(meta.SFiles,row.asm)||!typedIRStockInventorySameSet(meta.IgnoredOtherFiles,row.ignoredAsm)||
            !typedIRStockInventorySameSet(meta.Imports,row.imports){return fmt.Errorf("different actual selected regexp dependency inventory: %s",path)}
        dir,err:=filepath.EvalSymlinks(meta.Dir);if err!=nil{return err}
        compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[path],true)
        if err!=nil||!typedIRStockInventorySameSet(compiled,row.selected){return fmt.Errorf("different actual compiled regexp dependency inventory: %s",path)}
        if len(row.physical)!=len(row.selected)+len(row.ignored)+len(row.asm)+len(row.ignoredAsm){return fmt.Errorf("different pinned regexp dependency physical inventory")}
        for name,sum:=range row.physical{
            if err:=typedIRRegexpPinnedPath(root,path+"/"+name,sum);err!=nil{return err}
            if err:=typedIRRegexpPinnedPath(host,path+"/"+name,sum);err!=nil{return err}
        }
        // The generic pure-source checker below separately authenticates
        // every production .go file. The two assembly inventories need
        // this independent inverse, including ignored assembly.
        if len(row.asm)+len(row.ignoredAsm)!=0{
            entries,err:=os.ReadDir(dir);if err!=nil{return err}
            for _,entry:=range entries{
                name:=entry.Name()
                if strings.HasSuffix(name,".s")||strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,"_test.go"){
                    if row.physical[name]==""||!entry.Type().IsRegular(){return fmt.Errorf("additional actual selected private assembly source: %s/%s",path,name)}
                }
            }
        }
    }
    actual:=map[string]bool{}
    var visit func(string)error
    visit=func(path string)error{
        if baseline[path]{return nil}
        if actual[path]{return nil}
        row,ok:=typedIRRegexpStartupRows[path];if !ok{return fmt.Errorf("unproved additional regexp dependency: %s",path)}
        actual[path]=true
        for _,dep:=range row.imports{if err:=visit(dep);err!=nil{return err}}
        return nil
    }
    if err=visit("regexp");err!=nil{return err}
    if len(actual)!=len(typedIRRegexpStartupRows){return fmt.Errorf("incomplete actual regexp additional startup closure")}
    observer:=map[string]bool{"io":true,"regexp":true,"regexp/syntax":true,"strings":true}
    observed:=map[string]bool{}
    for path,meta:=range profile.packages{
        if meta.Standard&&meta.Goroot&&!baseline[path]&&!actual[path]{return fmt.Errorf("additional actual selected stock startup owner: %s",path)}
        for _,dep:=range meta.Imports{if dep=="sync"{if !observer[path]{return fmt.Errorf("unproved extra selected regexp sync observer: %s",path)};observed[path]=true}}
    }
    if !reflect.DeepEqual(observer,observed){return fmt.Errorf("incomplete actual selected regexp sync observer census")}
    return typedIRSyncPrivateStartupSourceFacts(profile,observer)
}
func typedIRRegexpPureSpecs()[]typedIRStockInventorySpec{
    var specs []typedIRStockInventorySpec
    for path,row:=range typedIRRegexpStartupRows{
        if len(row.asm)+len(row.ignoredAsm)!=0 {continue}
        pins:=map[string]string{}
        for name,sum:=range row.physical{if strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,"_test.go"){pins[name]=sum}}
        specs=append(specs,typedIRStockInventorySpec{path:path,name:row.name,selected:append([]string(nil),row.selected...),sources:pins})
    }
    sort.Slice(specs,func(i,j int)bool{return specs[i].path<specs[j].path})
    return specs
}

// The shared selected source graph intentionally refuses assembly.
// Read the exact two separately authenticated selected Go source
// inventories without pretending they were pure-source graph nodes.
// Their direct checked imports must match the actual physical edges.
func typedIRRegexpAssemblyCheck(g *typedIRStockDependencyGraph,path string)(*typedIRCheckedStockStartupSource,error){
    row,ok:=typedIRRegexpStartupRows[path]
    if !ok||(path!="internal/reflectlite"&&path!="sync/atomic")||g.unresolved[path]==nil{return nil,fmt.Errorf("different selected regexp assembly dependency")}
    owner:=g.unresolved[path]
    actual,err:=g.canonicalOwner(path);if err!=nil||actual!=owner{return nil,fmt.Errorf("different actual selected regexp assembly owner")}
    im:=typedIRStartupSourceImporter{}
    for _,dep:=range row.imports{target,err:=g.canonicalOwner(dep);if err!=nil{return nil,err};im[dep]=target}
    fset:=token.NewFileSet()
    var files []*ast.File
    dir,err:=filepath.EvalSymlinks(g.profile.packages[path].Dir);if err!=nil{return nil,err}
    seen:=map[string]bool{}
    for _,file:=range g.profile.packages[path].GoFiles{
        raw,err:=typedIRPrivateInitReadPinned(dir,file,row.physical[file]);if err!=nil{return nil,err}
        f,err:=parser.ParseFile(fset,filepath.Join(dir,file),raw,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err};if f.Name==nil||f.Name.Name!=row.name{return nil,fmt.Errorf("different selected assembly source package")}
        for _,site:=range f.Imports{
            dep,err:=strconv.Unquote(site.Path.Value);if err!=nil||im[dep]==nil{return nil,fmt.Errorf("different physical assembly package dependency")};seen[dep]=true
        }
        files=append(files,f)
    }
    if len(seen)!=len(im){return nil,fmt.Errorf("different actual selected assembly source import census")}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{},FileVersions:map[*ast.File]string{}}
    cfg:=types.Config{Importer:im,Sizes:g.program.GoSizes,GoVersion:g.profile.GoVersion}
    checked,err:=cfg.Check(path,fset,files,info);if err!=nil{return nil,err}
    if checked==nil||checked==owner||!checked.Complete()||checked.Path()!=path||checked.Name()!=row.name||g.program.packageIDs[checked]!=0||len(checked.Imports())!=len(im){return nil,fmt.Errorf("different actual checked assembly package")}
    for _,dep:=range checked.Imports(){if im[dep.Path()]!=dep{return nil,fmt.Errorf("different actual checked assembly source import")}}
    // Reflectlite's pinned asm.s is a comment-only build marker; its
    // bodyless runtime declarations are not entered by TypeOf/Elem.
    // sync/atomic's real target trampolines and selected source are
    // independently authenticated in typedIRSyncPrivateStartupSourceFacts.
    return &typedIRCheckedStockStartupSource{graph:g,owner:owner,checked:checked,fs:fset,files:files,info:info},nil
}

func typedIRRegexpPrivateConst(info *types.Info,e ast.Expr)bool{
    if e==nil{return false}
    v,ok:=info.Types[e]
    return ok&&v.Value!=nil
}
func typedIRRegexpPrivateStatic(s *typedIRCheckedStockStartupSource,e ast.Expr)bool{
    if e==nil{return false}
    if typedIRRegexpPrivateConst(s.info,e){return true}
    e=ast.Unparen(e)
    switch x:=e.(type){
    case *ast.Ident:
        obj:=s.info.Uses[x]
        if obj==types.Universe.Lookup("nil"){return true}
        v,ok:=obj.(*types.Var)
        return ok&&v.Pkg()==s.checked&&v.Parent()==s.checked.Scope()
    case *ast.SelectorExpr:
        q,ok:=ast.Unparen(x.X).(*ast.Ident)
        if !ok{return false}
        pkg,ok:=s.info.Uses[q].(*types.PkgName);if !ok{return false}
        owner:=pkg.Imported()
        v,ok:=s.info.Uses[x.Sel].(*types.Var)
        // A selected literal/table dependency, never a general
        // dynamic field read or a runtime-baseline mutable value.
        if !ok||owner==nil||v.Pkg()!=owner||v.Parent()!=owner.Scope()||s.graph.owners[owner.Path()]!=owner{return false}
        _,ok=typedIRRegexpStartupRows[owner.Path()];return ok
    case *ast.CompositeLit:
        t:=s.info.TypeOf(x);if t==nil{return false}
        shape:=t.Underlying();if ptr,ok:=shape.(*types.Pointer);ok{shape=ptr.Elem().Underlying()}
        _,isStruct:=shape.(*types.Struct)
        switch shape.(type){case *types.Struct,*types.Array,*types.Slice,*types.Map:default:return false}
        for _,element:=range x.Elts{
            if kv,ok:=element.(*ast.KeyValueExpr);ok{
                if isStruct{
                    key,ok:=kv.Key.(*ast.Ident);if !ok{return false}
                    field,ok:=s.info.Uses[key].(*types.Var);if !ok||!field.IsField(){return false}
                }else if !typedIRRegexpPrivateStatic(s,kv.Key){return false}
                if !typedIRRegexpPrivateStatic(s,kv.Value){return false}
            }else if !typedIRRegexpPrivateStatic(s,element){return false}
        }
        return true
    case *ast.UnaryExpr:
        // Actual static literal allocations/pointers to selected global
        // data. No dynamic dereference, channel receive or unsafe call.
        if x.Op!=token.AND{return false}
        switch ast.Unparen(x.X).(type){case *ast.CompositeLit,*ast.Ident,*ast.SelectorExpr:return typedIRRegexpPrivateStatic(s,x.X)}
    case *ast.CallExpr:
        // Go type conversion, not ordinary function invocation.
        return !x.Ellipsis.IsValid()&&len(x.Args)==1&&s.info.Types[x.Fun].IsType()&&typedIRRegexpPrivateStatic(s,x.Args[0])
    }
    return false
}

var typedIRRegexpSentinelNames=map[string]map[string]bool{
    "bytes":{"ErrTooLarge":true,"errNegativeRead":true,"errUnreadByte":true},
    "errors":{"ErrUnsupported":true},
    "io":{"ErrShortWrite":true,"errInvalidWrite":true,"ErrShortBuffer":true,"EOF":true,"ErrUnexpectedEOF":true,"ErrNoProgress":true,"errWhence":true,"errOffset":true,"ErrClosedPipe":true},
    "strconv":{"ErrRange":true,"ErrSyntax":true},
}

// Source-only proof of the fresh private sentinel constructor. The
// existing full Error renderer receipt also installs interface-method
// keys; this startup no-entry proof deliberately does not do so.
func typedIRRegexpPrivateErrorConstructor(s *typedIRCheckedStockStartupSource) (*types.Func,error){
    if s==nil||s.owner==nil||s.owner.Path()!="errors"||s.node==nil||
        !typedIRStockStartupSameSpec(s.node.spec,typedIRStockErrorsSourceSpec()){return nil,fmt.Errorf("different actual private regexp error constructor source")}
    actual,_:=s.owner.Scope().Lookup("New").(*types.Func)
    fn,_:=s.checked.Scope().Lookup("New").(*types.Func)
    ob,_:=s.checked.Scope().Lookup("errorString").(*types.TypeName)
    if actual==nil||fn==nil||ob==nil||actual.Pkg()!=s.owner||fn.Pkg()!=s.checked||ob.Pkg()!=s.checked||ob.IsAlias(){return nil,fmt.Errorf("different actual private error constructor objects")}
    sig,ok:=fn.Type().(*types.Signature)
    actualSig,_:=actual.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||actualSig==nil||!types.Identical(sig,actualSig)||!irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Universe.Lookup("error").Type()}){return nil,fmt.Errorf("different actual private error constructor signature")}
    nominal,ok:=ob.Type().(*types.Named);if !ok||nominal.Obj()!=ob{return nil,fmt.Errorf("different actual private error nominal")}
    shape,ok:=nominal.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=1||shape.Field(0).Name()!="s"||shape.Field(0).Pkg()!=s.checked||shape.Field(0).Exported()||shape.Field(0).Embedded()||!types.Identical(shape.Field(0).Type(),types.Typ[types.String])||s.graph.program.GoSizes.Sizeof(nominal)<=0{return nil,fmt.Errorf("different private immutable error text shape")}
    d:=s.declaration(fn)
    addr,_:=typedIRStockErrorReturn(d).(*ast.UnaryExpr)
    if addr==nil||addr.Op!=token.AND||!types.Identical(s.info.TypeOf(addr),types.NewPointer(nominal)){return nil,fmt.Errorf("different private fresh allocation")}
    lit,_:=addr.X.(*ast.CompositeLit)
    if lit==nil||len(lit.Elts)!=1||!types.Identical(s.info.TypeOf(lit),nominal){return nil,fmt.Errorf("different private fresh error construction")}
    ty,_:=lit.Type.(*ast.Ident);param,_:=lit.Elts[0].(*ast.Ident)
    if ty==nil||param==nil||s.info.Uses[ty]!=ob||s.info.Uses[param]!=sig.Params().At(0){return nil,fmt.Errorf("different private fresh error sampled text")}
    return fn,nil
}
func typedIRRegexpPrivateSentinel(s *typedIRCheckedStockStartupSource,e ast.Expr,errorsSource *typedIRCheckedStockStartupSource,errorsNew *types.Func)bool{
    c,ok:=ast.Unparen(e).(*ast.CallExpr)
    if !ok||c.Ellipsis.IsValid()||len(c.Args)!=1||!types.Identical(s.info.TypeOf(c),types.Universe.Lookup("error").Type()){return false}
    fn:=typedIRStockRootExprObject(c.Fun,s.info)
    if s==errorsSource{if fn!=errorsNew{return false}
    }else if fn!=errorsSource.owner.Scope().Lookup("New"){return false}
    arg:=s.info.Types[c.Args[0]]
    return arg.Value!=nil&&arg.Value.Kind()==constant.String
}
func typedIRRegexpPrivateErrorType(s *typedIRCheckedStockStartupSource,e ast.Expr)bool{
    outer,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||outer.Ellipsis.IsValid()||len(outer.Args)!=0{return false}
    elem,ok:=outer.Fun.(*ast.SelectorExpr);if !ok{return false}
    inner,ok:=ast.Unparen(elem.X).(*ast.CallExpr);if !ok||inner.Ellipsis.IsValid()||len(inner.Args)!=1{return false}
    reflectOwner:=s.graph.owners["internal/reflectlite"];if reflectOwner==nil{return false}
    typeName,ok:=reflectOwner.Scope().Lookup("Type").(*types.TypeName);if !ok{return false}
    typeOf,ok:=reflectOwner.Scope().Lookup("TypeOf").(*types.Func);if !ok||typedIRStockRootExprObject(inner.Fun,s.info)!=typeOf||!types.Identical(s.info.TypeOf(inner),typeName.Type())||!types.Identical(s.info.TypeOf(outer),typeName.Type()){return false}
    sel:=s.info.Selections[elem]
    if sel==nil||sel.Kind()!=types.MethodVal||sel.Obj().Name()!="Elem"||sel.Obj().Pkg()!=reflectOwner||
        !types.Identical(sel.Recv(),typeName.Type()){return false}
    cast,ok:=ast.Unparen(inner.Args[0]).(*ast.CallExpr);if !ok||cast.Ellipsis.IsValid()||len(cast.Args)!=1||!s.info.Types[cast.Fun].IsType(){return false}
    ptr,ok:=s.info.TypeOf(cast).(*types.Pointer)
    nilID,yes:=ast.Unparen(cast.Args[0]).(*ast.Ident)
    return ok&&types.Identical(ptr.Elem(),types.Universe.Lookup("error").Type())&&yes&&s.info.Uses[nilID]==types.Universe.Lookup("nil")
}
func typedIRRegexpPrivateLazyPool(s *typedIRCheckedStockStartupSource,e ast.Expr)bool{
    lit,ok:=ast.Unparen(e).(*ast.CompositeLit)
    if !ok||len(lit.Elts)!=1{return false}
    syncOwner:=s.graph.owners["sync"];if syncOwner==nil{return false}
    pool,ok:=syncOwner.Scope().Lookup("Pool").(*types.TypeName)
    if !ok||!types.Identical(s.info.TypeOf(lit),pool.Type()){return false}
    kv,ok:=lit.Elts[0].(*ast.KeyValueExpr);if !ok{return false}
    key,ok:=kv.Key.(*ast.Ident);if !ok||key.Name!="New"{return false}
    field,ok:=s.info.Uses[key].(*types.Var)
    closure,yes:=kv.Value.(*ast.FuncLit)
    if !ok||!field.IsField()||field.Pkg()!=syncOwner||!yes||!types.Identical(s.info.TypeOf(closure),field.Type())||closure.Body==nil{return false}
    // Exact pinned function literal is merely stored, never called
    // during startup. The separate no-entry proof means no Go pool
    // operation can invoke this closure later in this native profile.
    return len(closure.Body.List)==2
}
func typedIRRegexpPrivateIterInit(s *typedIRCheckedStockStartupSource,e ast.Expr)bool{
    call,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
    id,ok:=call.Fun.(*ast.Ident);if !ok||s.info.Uses[id]!=types.Universe.Lookup("new"){return false}
    arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    return ok&&s.info.Uses[arg]==types.Universe.Lookup("int")&&types.Identical(s.info.TypeOf(call),types.NewPointer(types.Typ[types.Int]))
}

func typedIRRegexpStartupEffects(s *typedIRCheckedStockStartupSource,errorsSource *typedIRCheckedStockStartupSource,errorsNew *types.Func)error{
    path:=s.owner.Path()
    var rhsNames []string
    type sourceInit struct{ident *ast.Ident; variable *types.Var}
    rows:=map[ast.Expr]sourceInit{}
    explicit:=map[string]int{}
    sentinel:=map[string]bool{}
    other:=map[string]bool{}
    for _,file:=range s.files{
        name:=filepath.Base(s.fs.PositionFor(file.Pos(),false).Filename)
        for _,group:=range file.Comments{for _,comment:=range group.List{
            d:=comment.Text
            if !strings.HasPrefix(d,"//go:")||strings.HasPrefix(d,"//go:build ")||strings.HasPrefix(d,"//go:generate "){continue}
            // These pinned existing linkages attach to declarations,
            // not executable initializers. The external entry census
            // and exact sync/iter/descriptor path proofs are separate.
            if d=="//go:noescape"||d=="//go:noinline"||strings.HasPrefix(d,"//go:linkname "){continue}
            return fmt.Errorf("unproved selected regexp dependency source directive: %s/%s",path,name)
        }}
        for _,decl:=range file.Decls{
            switch d:=decl.(type){
            case *ast.FuncDecl:
                if d.Recv==nil&&d.Name.Name=="init"{
                    explicit[name]++
                    if path=="regexp"&&name=="regexp.go"&&d.Body!=nil&&len(d.Body.List)==1{
                        // The exact pinned bitmap source is emitted by
                        // the provider's real initializer.
                    }else if path=="sync"&&(name=="pool.go"||name=="runtime.go")&&d.Body!=nil{
                        // Exact existing pinned sync hooks proven by
                        // typedIRSyncPrivateStartupSourceFacts.
                    }else{return fmt.Errorf("unproved selected regexp dependency initializer: %s/%s",path,name)}
                }
            case *ast.GenDecl:
                if d.Tok!=token.VAR{continue}
                for _,raw:=range d.Specs{
                    v,ok:=raw.(*ast.ValueSpec);if !ok{return fmt.Errorf("different selected regexp dependency variable source")}
                    if len(v.Values)==0{continue} // checked zero values, no executed RHS
                    if len(v.Values)!=len(v.Names){return fmt.Errorf("unproved selected regexp dependency tuple initializer")}
                    for j,e:=range v.Values{
                        id:=v.Names[j]
                        variable,_:=s.info.Defs[id].(*types.Var)
                        if id.Name!="_"&&(variable==nil||variable.Name()!=id.Name||variable.Pkg()!=s.checked||variable.Parent()!=s.checked.Scope()){return fmt.Errorf("different checked private initializer variable")}
                        rhsNames=append(rhsNames,name+"\x00"+id.Name)
                        if _,exists:=rows[e];exists{return fmt.Errorf("duplicate selected private initializer expression")}
                        rows[e]=sourceInit{id,variable}
                        switch {
                        case typedIRRegexpSentinelNames[path][id.Name]:
                            if sentinel[id.Name]||!typedIRRegexpPrivateSentinel(s,e,errorsSource,errorsNew){return fmt.Errorf("unproved selected private error initializer")}
                            sentinel[id.Name]=true
                        case path=="errors"&&id.Name=="errorType":
                            if other[id.Name]||!typedIRRegexpPrivateErrorType(s,e){return fmt.Errorf("unproved selected private error descriptor initializer")}
                            other[id.Name]=true
                        case path=="io"&&id.Name=="blackHolePool":
                            if other[id.Name]||!typedIRRegexpPrivateLazyPool(s,e){return fmt.Errorf("unproved selected private lazy pool initializer")}
                            other[id.Name]=true
                        case path=="iter"&&id.Name=="goexitPanicValue":
                            if other[id.Name]||!typedIRRegexpPrivateIterInit(s,e){return fmt.Errorf("unproved selected actual iterator allocation")}
                            other[id.Name]=true
                        default:
                            if !typedIRRegexpPrivateStatic(s,e){return fmt.Errorf("unproved selected regexp dependency initializer: %s.%s",path,id.Name)}
                        }
                    }
                }
            }
        }
    }
    sort.Strings(rhsNames)
    if fmt.Sprintf("%x",sha256.Sum256([]byte(strings.Join(rhsNames,"\x00"))))!=typedIRRegexpStartupInitializerCensus[path]||
        len(sentinel)!=len(typedIRRegexpSentinelNames[path]){return fmt.Errorf("different complete selected regexp private initializer census: %s",path)}
    switch path{
    case "regexp":if len(explicit)!=1||explicit["regexp.go"]!=1{return fmt.Errorf("different actual regexp bitmap startup")}
    case "sync":if len(explicit)!=2||explicit["pool.go"]!=1||explicit["runtime.go"]!=1{return fmt.Errorf("different actual sync startup census")}
    default:if len(explicit)!=0{return fmt.Errorf("unexpected actual selected regexp dependency init")}
    }
    // Rejoin every actual checked InitOrder row to the independently
    // parsed and classified source RHS. A compiler-elided blank
    // compile-only static assertion is harmless, never any named row.
    actual:=map[ast.Expr]bool{}
    for _,init:=range s.info.InitOrder{
        if init==nil||len(init.Lhs)!=1||actual[init.Rhs]{return fmt.Errorf("different actual selected regexp InitOrder")}
        row,ok:=rows[init.Rhs]
        if !ok||init.Lhs[0]==nil||init.Lhs[0].Name()!=row.ident.Name||init.Lhs[0].Pos()!=row.ident.Pos()||
            row.variable!=nil&&init.Lhs[0]!=row.variable{return fmt.Errorf("different actual checked regexp initializer binding")}
        actual[init.Rhs]=true
    }
    for e,row:=range rows{if !actual[e]&&(row.ident.Name!="_"||!typedIRRegexpPrivateStatic(s,e)){return fmt.Errorf("missing actual checked regexp InitOrder row")}}
    return nil
}

func typedIRRegexpStartupClosure(s *preparedTypedIRStock,root,host string)(*typedIRStockDependencyGraph,error){
    if err:=typedIRRegexpStartupMetadata(s.profile,root,host);err!=nil{return nil,err}
    g,err:=prepareTypedIRStockDependencyGraph(s.owner,s.profile,typedIRRegexpPureSpecs()...);if err!=nil{return nil,err}
    if g==nil||g.nodes["regexp"]==nil||len(g.roots)==0{return nil,fmt.Errorf("missing actual selected regexp dependency graph")}
    // This separate source checker authenticates the actual assembly
    // package's Go source/imports. Its unsafeheader direct edge is
    // actual physical source, not a synthetic local import root.
    reflectSource,err:=typedIRRegexpAssemblyCheck(g,"internal/reflectlite");if err!=nil{return nil,err}
    header:=g.owners["internal/unsafeheader"]
    if header==nil{return nil,fmt.Errorf("missing actual reflectlite unsafeheader source dependency")}
    if err=g.visit(header,map[string]bool{});err!=nil{return nil,err}
    atomicSource,err:=typedIRRegexpAssemblyCheck(g,"sync/atomic");if err!=nil{return nil,err}
    if len(g.nodes)!=len(typedIRRegexpStartupRows)-2{return nil,fmt.Errorf("incomplete actual pure regexp dependency closure")}
    checked:=map[string]*typedIRCheckedStockStartupSource{"internal/reflectlite":reflectSource,"sync/atomic":atomicSource}
    for path,row:=range typedIRRegexpStartupRows{
        if checked[path]!=nil{continue}
        node:=g.nodes[path]
        if node==nil||node.owner!=g.owners[path]||node.inventory==nil{return nil,fmt.Errorf("missing actual checked regexp dependency node")}
        var deps []string
        for _,dep:=range node.deps{deps=append(deps,dep.Path())}
        if !typedIRStockInventorySameSet(deps,row.imports){return nil,fmt.Errorf("different actual checked regexp dependency imports")}
        source,err:=checkTypedIRStockStartupSource(g,node.owner);if err!=nil{return nil,err}
        checked[path]=source
    }
    baseline:=map[string]bool{};for _,path:=range typedIRRegexpRuntimeBaseline{baseline[path]=true}
    for path,owner:=range g.unresolved{
        if owner!=g.owners[path]||!baseline[path]&&path!="internal/reflectlite"&&path!="sync/atomic"{return nil,fmt.Errorf("unproved selected regexp dependency frontier: %s",path)}
    }
    errorsSource:=checked["errors"]
    errorsNew,err:=typedIRRegexpPrivateErrorConstructor(errorsSource);if err!=nil{return nil,err}
    // Every actual additional source initializer is classified. This
    // is not itself a runtime startup grant. The provider must finish
    // its actual local source/call/escape/no-entry proof before the
    // registry may omit these private unobserved Go effects.
    for path:=range typedIRRegexpStartupRows{
        if checked[path]==nil{return nil,fmt.Errorf("missing actual regexp source initializer proof: %s",path)}
        if err=typedIRRegexpStartupEffects(checked[path],errorsSource,errorsNew);err!=nil{return nil,err}
    }
    return g,nil
}

func typedIRRegexpPinnedPath(root,rel,digest string)error{
    path:=filepath.Join(root,"src",filepath.FromSlash(rel))
    physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fmt.Errorf("unproved actual regexp SDK file: %s",rel)}
    info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("different actual regexp SDK file: %s",rel)}
    raw,err:=os.ReadFile(path);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=digest{return fmt.Errorf("different actual regexp SDK source: %s",rel)}
    return nil
}
// A normal trimpath-built CLI has no compiled-in GOROOT. In that
// exact empty case, use the separately checked selected SDK root;
// a nonempty host root is never replaced. The caller still joins
// both roots to the actual pinned source/Unicode/runtime profile.
func typedIRRegexpHostSDKRoot(selected,host string)(string,error){
    if host==""{host=selected}
    actual,err:=filepath.EvalSymlinks(host)
    if err!=nil||!filepath.IsAbs(actual){return "",fmt.Errorf("different actual regexp host SDK root")}
    return actual,nil
}
func typedIRRegexpExactSDK(s *preparedTypedIRStock,o *typedIRRegexpOwner)(*typedIRStockDependencyGraph,error){
    p:=s.program;profile:=s.profile
    if p==nil||profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
        profile.GoFlags!=""||profile.GoExperiment!=""||p.IntBits!=64||runtime.Version()!="go1.26.3"||unicode.Version!="15.0.0"||
        !typedIRMathPureOrdinaryCommand(p,profile)||len(p.Packages)!=2{return nil,fmt.Errorf("regexp requires actual checked ordinary pinned command")}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil||!filepath.IsAbs(root){return nil,fmt.Errorf("different actual regexp SDK root")}
    host,err:=typedIRRegexpHostSDKRoot(root,runtime.GOROOT());if err!=nil{return nil,err}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil||len(source.Type.Imports())!=1||source.Type.Imports()[0]!=o.pkg{return nil,fmt.Errorf("regexp requires its exact ordinary direct stock import")}
    g,err:=typedIRRegexpStartupClosure(s,root,host);if err!=nil{return nil,err}
    if g.nodes["regexp"]==nil||g.nodes["regexp"].owner!=o.pkg{return nil,fmt.Errorf("different actual regexp declaration owner")}
    if s.iterStartup==nil||!s.iterStartup.dueFor(1){return nil,fmt.Errorf("missing actual regexp transitive iterator initialization")}
    // Exact Go runtime int result capacity: cap-zero append of an even
    // number of up to32 noscan int64 slots rounds to that exact class.
    _,classes,err:=typedIRCollectLocalHeapPolicy(profile);if err!=nil{return nil,err}
    sizes:=map[int]bool{}
    for _,part:=range strings.Split(classes,","){n,err:=strconv.Atoi(strings.TrimSpace(part));if err!=nil{return nil,err};sizes[n]=true}
    for n:=16;n<=256;n+=16{if !sizes[n]{return nil,fmt.Errorf("unproved exact regexp capture allocation class")}}
    for _,rel:=range []string{"runtime/slice.go","runtime/msize.go","runtime/malloc.go","internal/runtime/gc/malloc.go"}{
        if err=typedIRRegexpPinnedPath(root,rel,heapSources[rel]);err!=nil{return nil,err}
    }
    return g,nil
}

type typedIRRegexpDescriptor struct{
    raw,pattern string
    names []string
}
func typedIRRegexpClass(runes []rune)(string,error){
    if len(runes)==0||len(runes)%2!=0||len(runes)>1024{return "",fmt.Errorf("unproved regexp class range budget")}
    var b strings.Builder;b.WriteByte('[')
    add:=func(lo,hi rune){if lo>hi{return};fmt.Fprintf(&b,"\\x{%x}",lo);if hi!=lo{fmt.Fprintf(&b,"-\\x{%x}",hi)}}
    for i:=0;i<len(runes);i+=2{
        lo,hi:=runes[i],runes[i+1]
        if lo<0||hi>unicode.MaxRune||lo>hi{return "",fmt.Errorf("unproved regexp class range")}
        if lo<0xd800{end:=hi;if end>0xd7ff{end=0xd7ff};add(lo,end)}
        if hi>0xdfff{start:=lo;if start<0xe000{start=0xe000};add(start,hi)}
    }
    b.WriteByte(']');if b.String()=="[]"{return "",fmt.Errorf("unproved empty regexp class")};return b.String(),nil
}
func typedIRRegexpNormalize(raw string)(typedIRRegexpDescriptor,error){
    none:=typedIRRegexpDescriptor{}
    if len(raw)>4096{return none,fmt.Errorf("regexp raw pattern exceeds checked budget")}
    ast,err:=syntax.Parse(raw,syntax.Perl);if err!=nil{return none,fmt.Errorf("unproved valid Go regexp pattern")}
    // Bound actual normalizer AST and expanded program before Simplify,
    // with extra conservative grammar limits below the Rust engine caps.
    nodes,work,captures:=0,0,0
    // Repeated nullable captures have subtle priority/reset behavior
    // across native engines. This first profile refuses that unproved
    // family instead of treating the engine's result as Go authority.
    var nullable func(*syntax.Regexp)bool
    nullable=func(x *syntax.Regexp)bool{
        switch x.Op{
        case syntax.OpEmptyMatch,syntax.OpBeginLine,syntax.OpEndLine,syntax.OpBeginText,syntax.OpEndText,
             syntax.OpWordBoundary,syntax.OpNoWordBoundary,syntax.OpStar,syntax.OpQuest:return true
        case syntax.OpCapture,syntax.OpPlus:
            return len(x.Sub)==1&&nullable(x.Sub[0])
        case syntax.OpRepeat:return x.Min==0||len(x.Sub)==1&&nullable(x.Sub[0])
        case syntax.OpConcat:
            for _,sub:=range x.Sub{if !nullable(sub){return false}};return true
        case syntax.OpAlternate:
            for _,sub:=range x.Sub{if nullable(sub){return true}};return false
        case syntax.OpLiteral:return len(x.Rune)==0
        }
        return false
    }
    var hasCapture func(*syntax.Regexp)bool
    hasCapture=func(x *syntax.Regexp)bool{
        if x.Op==syntax.OpCapture{return true}
        for _,sub:=range x.Sub{if hasCapture(sub){return true}}
        return false
    }
    // A repeated subtree whose optional or alternative branch owns a
    // capture may retain an earlier iteration's value in Go. Until that
    // priority/reset behavior is proved for the engine, refuse the family
    // even when the complete repeated subtree cannot match empty.
    var variableCapture func(*syntax.Regexp)bool
    variableCapture=func(x *syntax.Regexp)bool{
        if (x.Op==syntax.OpQuest||x.Op==syntax.OpStar||x.Op==syntax.OpRepeat&&x.Min==0||x.Op==syntax.OpAlternate)&&hasCapture(x){return true}
        for _,sub:=range x.Sub{if variableCapture(sub){return true}}
        return false
    }
    var count func(*syntax.Regexp,int,int)bool
    count=func(x *syntax.Regexp,depth,mult int)bool{
        if x==nil||depth>48||mult>1024{return false}
        nodes++;work+=mult*(1+len(x.Rune))
        if nodes>512||work>8192{return false}
        if x.Op==syntax.OpCapture{captures++;if captures>15{return false}}
        if (x.Op==syntax.OpStar||x.Op==syntax.OpPlus||x.Op==syntax.OpRepeat)&&len(x.Sub)==1&&(nullable(x.Sub[0])&&hasCapture(x.Sub[0])||variableCapture(x.Sub[0])){return false}
        if x.Op==syntax.OpRepeat{n:=x.Max;if n<0{n=x.Min+1};if n==0{n=1};if n>100||mult>1024/n{return false};mult*=n}
        for _,sub:=range x.Sub{if !count(sub,depth+1,mult){return false}}
        return true
    }
    if !count(ast,0,1){return none,fmt.Errorf("regexp expanded pattern budget exceeded")}
    original,err:=regexp.Compile(raw);if err!=nil{return none,fmt.Errorf("unproved valid Go regexp pattern")}
    prog,err:=syntax.Compile(ast.Simplify());if err!=nil||prog.NumCap!=2*(1+original.NumSubexp())||
        original.NumSubexp()!=captures||len(prog.Inst)>4096{return none,fmt.Errorf("unproved complete regexp capture program")}
    n:=0
    var normal func(*syntax.Regexp)(string,error)
    normal=func(r *syntax.Regexp)(string,error){
        sub:=func() (string,error){if len(r.Sub)!=1{return "",fmt.Errorf("different regexp child arity")};return normal(r.Sub[0])}
        group:=func()(string,error){x,e:=sub();return "(?:"+x+")",e}
        repeat:=func(op string)(string,error){x,e:=group();if r.Flags&syntax.NonGreedy!=0{op+="?"};return x+op,e}
        switch r.Op{
        case syntax.OpEmptyMatch:return "(?:)",nil
        case syntax.OpLiteral:
            var b strings.Builder
            for _,x:=range r.Rune{
                if r.Flags&syntax.FoldCase!=0{rs:=[]rune{x,x};for y:=unicode.SimpleFold(x);y!=x;y=unicode.SimpleFold(y){rs=append(rs,y,y)};c,e:=typedIRRegexpClass(rs);if e!=nil{return "",e};b.WriteString(c)
                }else{if x<0||x>unicode.MaxRune||x>=0xd800&&x<=0xdfff{return "",fmt.Errorf("unproved regexp scalar")};fmt.Fprintf(&b,"\\x{%x}",x)}
            };return b.String(),nil
        case syntax.OpCharClass:return typedIRRegexpClass(r.Rune)
        case syntax.OpAnyCharNotNL:return "[^\\x{a}]",nil
        case syntax.OpAnyChar:return "(?s:.)",nil
        case syntax.OpBeginLine:return "(?m:^)",nil
        case syntax.OpEndLine:return "(?m:$)",nil
        case syntax.OpBeginText:return "\\A",nil
        case syntax.OpEndText:return "\\z",nil
        case syntax.OpWordBoundary:return "(?-u:\\b)",nil
        case syntax.OpNoWordBoundary:return "(?-u:\\B)",nil
        case syntax.OpCapture:
            n++;if n!=r.Cap{return "",fmt.Errorf("unproved regexp capture ordinal")}
            x,e:=sub();return "("+x+")",e
        case syntax.OpStar:return repeat("*")
        case syntax.OpPlus:return repeat("+")
        case syntax.OpQuest:return repeat("?")
        case syntax.OpRepeat:
            op:="{"+strconv.Itoa(r.Min)
            if r.Max<0{op+=","}else if r.Max!=r.Min{op+=","+strconv.Itoa(r.Max)}
            return repeat(op+"}")
        case syntax.OpConcat,syntax.OpAlternate:
            parts:=make([]string,len(r.Sub));for i,child:=range r.Sub{x,e:=normal(child);if e!=nil{return "",e};parts[i]=x}
            if r.Op==syntax.OpAlternate{return "(?:"+strings.Join(parts,"|")+")",nil};return strings.Join(parts,""),nil
        default:return "",fmt.Errorf("unsupported checked Go regexp syntax node")
        }
    }
    pattern,err:=normal(ast)
    if err!=nil||len(pattern)>32768||n!=captures{return none,fmt.Errorf("unproved native regexp descriptor")}
    names:=original.SubexpNames()
    if len(names)!=n+1||names[0]!=""{return none,fmt.Errorf("different original Go regexp capture names")}
    return typedIRRegexpDescriptor{raw,pattern,append([]string(nil),names...)},nil
}
type typedIRRegexpCallSite struct{
    f *IRFunction
    block IRBlockID
    index int
    instruction IRInstr
    call *ast.CallExpr
    operation string
    descriptors []typedIRRegexpDescriptor
}
func(s *typedIRRegexpCallSite) sameInstruction(i IRInstr)bool{return s!=nil&&reflect.DeepEqual(s.instruction,i)}
type typedIRRegexpProvider struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    stock *preparedTypedIRStock
    owner *typedIRRegexpOwner
    source *typedIRStockDependencyGraph
    calls map[*IRFunction]map[IRSpan]*typedIRRegexpCallSite
}
func(q *typedIRRegexpProvider) site(f *IRFunction,sp IRSpan)*typedIRRegexpCallSite{
    if q==nil{return nil};return q.calls[f][sp]
}
func(q *typedIRRegexpProvider) checkedSite(f *IRFunction,block IRBlockID,index int,i IRInstr)(*typedIRRegexpCallSite,error){
    p,b,o:=q.program,q.bindings,q.owner
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil,nil}
    symbol:=p.Symbols[i.Symbol]
    fn,ok:=symbol.Object.(*types.Func)
    if !ok||fn.Pkg()!=o.pkg{return nil,nil}
    op:=o.methods[fn];compile:=fn==o.compile
    if !compile&&op==""{return nil,fmt.Errorf("unsupported canonical regexp method or function")}
    if i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)+len(i.Places)+len(i.CompositeKeys)+len(i.SelectCases)!=0||
        i.Spread||i.Ellipsis||i.BoundMask!=0||i.Index!=0||i.SelectDefault||i.Token!=token.ILLEGAL||i.Constant!=nil||
        i.Instance==0||i.Type==0||int(i.Type)>=len(p.Types)||!symbol.External{return nil,fmt.Errorf("unproved canonical regexp direct call")}
    if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{return nil,err}
    expr,src,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
    if !ok||src!=p.SourcePackage(f.Package)||src.Info==nil{return nil,fmt.Errorf("missing canonical regexp checked call source")}
    call:=expr.(*ast.CallExpr)
    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||call.Ellipsis.IsValid()||src.Info.Uses[sel.Sel]!=fn{return nil,fmt.Errorf("different actual regexp source callable")}
    ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Origin!=fn||ref.Instance!=i.Instance||ref.DynamicInterface||ref.Closure!=0{return nil,fmt.Errorf("different actual regexp graph target")}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||ref.Signature==nil||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig)||
        !typedIRStockBoundSignatureMatches(ref.Signature,sig){return nil,fmt.Errorf("different actual regexp callable ABI")}
    operand:=func(v IRValueID,e ast.Expr,want types.Type)bool{
        e=ast.Unparen(e)
        if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Span!=p.SpanNode(e){return false}
        actual,err:=irInterfaceValueType(p,f,v)
        return err==nil&&types.Identical(actual,want)&&src.Info.TypeOf(e)!=nil&&types.Identical(types.Default(src.Info.TypeOf(e)),want)
    }
    samples:=typedIRStockScalarProducerFrame(p,f,nil)
    if samples==nil{return nil,fmt.Errorf("missing actual regexp argument producer census")}
    at:=typedIRFormatFloatPoint{block:block,row:index}
    last,budget:=-1,512
    skip:=0
    if compile{
        id,ok:=ast.Unparen(sel.X).(*ast.Ident)
        pkgName,yes:=src.Info.Uses[id].(*types.PkgName)
        if !ok||!yes||pkgName.Imported()!=o.pkg||ref.Kind!=typedIRDirectFunction||i.Receiver!=IRReceiverNone||
            src.Info.Selections[sel]!=nil||len(i.Results)!=1{return nil,fmt.Errorf("unproved canonical regexp constructor source")}
        op="must_compile"
    }else{
        selected:=src.Info.Selections[sel]
        if selected==nil||selected.Kind()!=types.MethodVal||selected.Obj()!=fn||len(selected.Index())!=1||
            ref.Kind!=typedIRBoundMethod||ref.ReceiverBase!=sel.X||len(ref.ReceiverPath)!=0||
            i.Receiver!=IRReceiverPointer||len(i.Inputs)==0||!operand(i.Inputs[0],sel.X,o.pointer){return nil,fmt.Errorf("unproved actual regexp receiver sample")}
        _,receiverPoint,ok:=samples.producer(f,i.Inputs[0],at)
        if !ok||receiverPoint.block!=block{return nil,fmt.Errorf("unproved actual regexp receiver evaluation order")}
        last=receiverPoint.row
        skip=1
    }
    if len(call.Args)!=sig.Params().Len()||len(i.Inputs)!=skip+len(call.Args)||len(i.Results)!=0&&len(i.Results)!=sig.Results().Len(){return nil,fmt.Errorf("different actual regexp argument/result arity")}
    // Use the existing owner-neutral, checked sampled scalar custody,
    // including exact ordered source constants/variable objects and
    // nested direct scalar calls. Opaque string-producing expressions
    // can still be sampled through an ordinary lexical local; this
    // does not give them finite pattern origin. No span-only grant.
    for j,arg:=range call.Args{
        v,want:=i.Inputs[j+skip],sig.Params().At(j).Type()
        _,sample,ok:=typedIRStockSampledScalarArgument(p,f,samples,i,at,arg,v,want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,samples,at,sample,arg,v,want,0,&budget,&last){
            return nil,fmt.Errorf("different actual regexp ordered source argument")
        }
    }
    for j,v:=range i.Results{
        got,err:=irInterfaceValueType(p,f,v)
        if err!=nil||!types.Identical(got,sig.Results().At(j).Type())||f.Values[v].Span!=i.Span{return nil,fmt.Errorf("different actual regexp result")}
    }
    return &typedIRRegexpCallSite{f:f,block:block,index:index,instruction:typedIRMethodSiteCloneInstruction(i),call:call,operation:op},nil
}
func(q *typedIRRegexpProvider) handleFlow(f *IRFunction,files *typedIRRecursiveMethodFileIndex,census *typedIRRetainedMethodCensus)error{
    p,b,o:=q.program,q.bindings,q.owner
    typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    isPtr:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&o.ptr(typeAt(f.Values[v].Type))}
    contains:=func(t types.Type)bool{
        seen:=map[types.Type]bool{};var walk func(types.Type)bool
        walk=func(t types.Type)bool{
            if t==nil{return false};t=types.Unalias(t);if seen[t]{return false};seen[t]=true
            if o.ptr(t)||o.value(t){return true}
            switch x:=t.Underlying().(type){
            case *types.Pointer:return walk(x.Elem())
            case *types.Slice:return walk(x.Elem())
            case *types.Array:return walk(x.Elem())
            case *types.Map:return walk(x.Key())||walk(x.Elem())
            case *types.Chan:return walk(x.Elem())
            case *types.Struct:for j:=0;j<x.NumFields();j++{if walk(x.Field(j).Type()){return true}}
            case *types.Signature:
                if x.Recv()!=nil&&walk(x.Recv().Type()){return true}
                for _,tuple:=range []*types.Tuple{x.Params(),x.Results()}{for j:=0;j<tuple.Len();j++{if walk(tuple.At(j).Type()){return true}}}
            case *types.Tuple:for j:=0;j<x.Len();j++{if walk(x.At(j).Type()){return true}}
            }
            return false
        };return walk(t)
    }
    anyHandle:=false
    for _,v:=range f.Values[1:]{t:=typeAt(v.Type);if contains(t)&&!o.ptr(t){return fmt.Errorf("opaque regexp value/composite/callable storage is unproved")};anyHandle=anyHandle||o.ptr(t)}
    for _,id:=range append(append([]IRSymbolID(nil),f.Params...),f.Results...){if id==0||int(id)>=len(p.Symbols)||contains(typeAt(p.Symbols[id].Type)){return fmt.Errorf("opaque regexp formal/result escape is unproved")}}
    slots:=map[IRSymbolID]*types.Var{}
    for _,id:=range f.Locals{
        if id==0||int(id)>=len(p.Symbols){return fmt.Errorf("different actual regexp local slot")}
        s:=p.Symbols[id];t:=typeAt(s.Type)
        if !contains(t){continue};anyHandle=true
        ob,ok:=s.Object.(*types.Var)
        if !o.ptr(t)||!ok||s.Global||s.External||s.Package!=f.Package||s.Kind!=IRSymbolVar||s.ID!=id||
            b.locals[f.Instance][ob]!=id||!o.ptr(ob.Type())||slots[id]!=nil{return fmt.Errorf("unproved canonical regexp local handle")}
        slots[id]=ob
    }
    for _,pl:=range f.Places[1:]{
        if contains(typeAt(pl.Type))&&(!o.ptr(typeAt(pl.Type))||pl.Kind!=IRPlaceSymbol||slots[pl.Symbol]==nil||
            pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type){return fmt.Errorf("unproved opaque regexp place")}
        if isPtr(pl.Base)||isPtr(pl.Index)||pl.Parent!=0&&int(pl.Parent)<len(f.Places)&&slots[f.Places[pl.Parent].Symbol]!=nil{return fmt.Errorf("unproved opaque regexp projected place")}
    }
    if !anyHandle{return nil}
    ix:=newTypedIRStaticCallableIndex(b,f,files)
    frame:=newTypedIRRetainedMethodFrame(ix,census)
    if frame==nil||frame.graph()==nil{return fmt.Errorf("missing actual ordinary regexp local CFG")}
    src:=p.SourcePackage(f.Package)
    posFor:=func(v IRValueID)(typedIRStaticCallablePosition,bool){pos,ok:=ix.positions[v];return pos,ok&&ix.definitions[v]==1}
    type slotProof struct{
        store typedIRStaticCallablePosition
        value IRValueID
        source *ast.AssignStmt
    }
    proofs:=map[IRSymbolID]slotProof{}
    for id,ob:=range slots{
        rows:=frame.declarations[ob]
        if len(rows)!=1{return fmt.Errorf("regexp local must have one checked short declaration")}
        a:=rows[0]
        if a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return fmt.Errorf("different checked regexp local initialization")}
        decls:=frame.symbolEffects[id]
        if len(decls)!=1{return fmt.Errorf("unproved regexp local symbol effect")}
        decl,ok:=frame.instruction(decls[0]);if !ok||decl.Op!=IRDeclare||decl.Span!=p.SpanNode(a)||decl.Type!=p.Symbols[id].Type||
            len(decl.Places)+len(decl.Inputs)+len(decl.Results)!=0||!typedIRRetainedPlainLocalEffect(decl){return fmt.Errorf("different actual regexp local declaration")}
        var stored *slotProof
        checkedLoads:=map[*ast.Ident]bool{}
        var loads []typedIRStaticCallablePosition
        for _,pid:=range frame.roots[id]{
            if pid==0||int(pid)>=len(f.Places)||frame.projected[pid]{return fmt.Errorf("unproved regexp local projection")}
            pl:=f.Places[pid]
            if pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=id||pl.Type!=p.Symbols[id].Type||
                pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fmt.Errorf("different actual whole regexp slot")}
            uses:=frame.placeUses[pid];if len(uses)!=1{return fmt.Errorf("unproved regexp local place use census")}
            at:=uses[0];op,ok:=frame.instruction(at);if !ok||len(op.Places)!=1||op.Places[0]!=pid||!typedIRRetainedPlainLocalEffect(op){return fmt.Errorf("different actual regexp local effect")}
            switch op.Op{
            case IRStore:
                if stored!=nil||len(op.Inputs)!=1||len(op.Results)!=0||!isPtr(op.Inputs[0])||op.Span!=p.SpanNode(a)||
                    pl.Span!=p.SpanNode(a.Lhs[0])||f.Values[op.Inputs[0]].Span!=p.SpanNode(ast.Unparen(a.Rhs[0]))||
                    !frame.dominates(decls[0],at)||!frame.once(at.block){return fmt.Errorf("unproved exact regexp local initializing store")}
                stored=&slotProof{at,op.Inputs[0],a}
            case IRLoad:
                if len(op.Inputs)!=0||len(op.Results)!=1||!isPtr(op.Results[0])||op.Span!=pl.Span{return fmt.Errorf("different actual regexp local read")}
                e,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.Ident);return yes},files)
                x,yes:=e.(*ast.Ident)
                if !ok||!yes||owner!=src||src.Info.Uses[x]!=ob||checkedLoads[x]||f.Values[op.Results[0]].Span!=op.Span{return fmt.Errorf("different actual regexp lexical local read")}
                checkedLoads[x]=true;loads=append(loads,at)
            default:return fmt.Errorf("unproved opaque regexp local operation")
            }
        }
        if stored==nil{return fmt.Errorf("missing actual regexp local initializing store")}
        for _,load:=range loads{if !frame.dominates(stored.store,load){return fmt.Errorf("possibly uninitialized regexp local handle")}}
        refs:=census.checkedUses(src,ob)
        if len(refs)!=len(checkedLoads){return fmt.Errorf("incomplete lexical regexp local use census")}
        for _,ref:=range refs{if !checkedLoads[ref]{return fmt.Errorf("unproved regexp lexical handle use")}}
        proofs[id]=*stored
    }
    proved:=map[IRValueID]bool{}
    active:=map[IRValueID]bool{}
    var prove func(IRValueID)bool
    prove=func(v IRValueID)bool{
        if proved[v]{return true};if !isPtr(v)||active[v]{return false};active[v]=true;defer delete(active,v)
        at,ok:=posFor(v);if !ok{return false}
        op,ok:=frame.instruction(at);if !ok||len(op.Results)!=1||op.Results[0]!=v{return false}
        if site:=q.site(f,op.Span);site!=nil&&site.operation=="must_compile"&&site.sameInstruction(op){proved[v]=true;return true}
        if op.Op!=IRLoad||len(op.Places)!=1{return false}
        pl:=f.Places[op.Places[0]]
        proof,ok:=proofs[pl.Symbol]
        if !ok||!frame.dominates(proof.store,at)||!prove(proof.value){return false}
        proved[v]=true;return true
    }
    for _,v:=range f.Values[1:]{if isPtr(v.ID){
        if !prove(v.ID)||frame.nonInput[v.ID]{return fmt.Errorf("unproved actual nonnil regexp handle origin/escape")}
        for _,use:=range frame.inputUses[v.ID]{
            op,ok:=frame.instruction(use);if !ok{return fmt.Errorf("missing actual regexp handle input")}
            count:=0;for _,input:=range op.Inputs{if input==v.ID{count++}}
            if count!=1{return fmt.Errorf("different actual regexp handle input census")}
            if op.Op==IRStore&&len(op.Places)==1{
                pl:=f.Places[op.Places[0]]
                if proof,ok:=proofs[pl.Symbol];ok&&proof.store==use&&proof.value==v.ID{continue}
            }
            site:=q.site(f,op.Span)
            if site==nil||site.operation=="must_compile"||!site.sameInstruction(op)||len(op.Inputs)==0||op.Inputs[0]!=v.ID{return fmt.Errorf("unproved regexp handle escape or operation")}
        }
    }}
    return nil
}

// Closed ordinary local source imports only regexp; the origin graph
// has already authenticated every actual direct local/builtin/native
// call and refused indirect/closure/defer/go execution. Independently
// forbid actual operational symbol/place references into all other
// additional selected Go owners. Their private startup data and
// linkages cannot be observed or entered by this Rust replacement.
func(q *typedIRRegexpProvider) startupNoEntry()error{
    if q==nil||q.source==nil||q.program==nil||q.program.SourcePackage(1)==nil||len(q.program.SourcePackage(1).Type.Imports())!=1||
        q.program.SourcePackage(1).Type.Imports()[0]!=q.owner.pkg{return fmt.Errorf("missing actual sole regexp startup observer")}
    p:=q.program
    other:=func(id IRSymbolID)bool{
        if id==0{return false}
        if int(id)>=len(p.Symbols){return true}
        obj:=p.Symbols[id].Object;if obj==nil||obj.Pkg()==nil{return false}
        _,extra:=typedIRRegexpStartupRows[obj.Pkg().Path()]
        return extra&&obj.Pkg()!=q.owner.pkg
    }
    for _,f:=range p.Functions{
        for _,place:=range f.Places[1:]{if other(place.Symbol){return fmt.Errorf("unproved actual regexp dependency storage observer")}}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if other(i.Symbol){return fmt.Errorf("unproved actual regexp dependency operation observer")}
            if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
                obj:=p.Symbols[i.Symbol].Object
                if obj!=nil&&obj.Pkg()==q.owner.pkg{
                    site:=q.site(f,i.Span)
                    if site==nil||!site.sameInstruction(i){return fmt.Errorf("unproved private regexp runtime entry")}
                }
            }
        }}
    }
    return nil
}
func prepareTypedIRRegexpProvider(s *preparedTypedIRStock)(*typedIRRegexpProvider,error){
    p:=s.program;if p==nil||!p.StockPaths["regexp"]{return nil,nil}
    o,err:=typedIRRegexpCheckedOwner(p);if err!=nil||o==nil{return nil,err}
    q:=&typedIRRegexpProvider{program:p,bindings:s.bindings,stock:s,owner:o,calls:map[*IRFunction]map[IRSpan]*typedIRRegexpCallSite{}}
    source,err:=typedIRRegexpExactSDK(s,o);if err!=nil{return nil,err};q.source=source
    if len(p.Packages[1].Globals)+len(p.Packages[1].InitFuncs)!=0{return nil,fmt.Errorf("regexp initial ordinary scope has no local globals or explicit init")}
    files:=newTypedIRRecursiveMethodFileIndex(p)
    census:=newTypedIRRetainedMethodCensus(p)
    constructors:=0
    for _,f:=range p.Functions{
        if f==nil||f.Package!=1||f.Receiver!=0||f.Closure!=0||len(f.Captures)+len(f.CapturedCells)!=0{return nil,fmt.Errorf("unproved ordinary regexp body owner")}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            site,err:=q.checkedSite(f,block.ID,j,i);if err!=nil{return nil,irUnsupported(i.Span,"%s",err)}
            if site!=nil{
                if f.InitOwner{return nil,fmt.Errorf("unproved regexp command startup call")}
                rows:=q.calls[f];if rows==nil{rows=map[IRSpan]*typedIRRegexpCallSite{};q.calls[f]=rows}
                if rows[i.Span]!=nil{return nil,fmt.Errorf("duplicate checked regexp call source")}
                rows[i.Span]=site;if site.operation=="must_compile"{constructors++}
            }
        }}
        if f.Body!=nil{
            selectors:=map[*ast.SelectorExpr]bool{}
            for _,site:=range q.calls[f]{sel,_:=ast.Unparen(site.call.Fun).(*ast.SelectorExpr);if sel==nil||selectors[sel]{return nil,fmt.Errorf("different selected regexp source selector")};selectors[sel]=true}
            src:=p.SourcePackage(f.Package);bad:=false
            ast.Inspect(f.Body,func(n ast.Node)bool{
                sel,ok:=n.(*ast.SelectorExpr);if !ok{return !bad}
                ob:=src.Info.Uses[sel.Sel]
                if ob!=nil&&ob.Pkg()==o.pkg&&!selectors[sel]{bad=true}
                return !bad
            })
            if bad{return nil,fmt.Errorf("unproved regexp type, retained method, or other stock use")}
        }
        if err=q.handleFlow(f,files,census);err!=nil{return nil,err}
    }
    if constructors==0{return nil,fmt.Errorf("regexp import lacks actual checked runtime constructor")}
    origins:=prepareTypedIRFiniteStringOrigins(p,s.bindings,q)
    if origins==nil{return nil,fmt.Errorf("unproved closed ordinary regexp pattern origin")}
    if err=q.startupNoEntry();err!=nil{return nil,err}
    total:=0
    for f,rows:=range q.calls{for _,site:=range rows{
        if site.operation!="must_compile"{continue}
        values,ok:=origins.values(stringOriginNode{f:f,value:site.instruction.Inputs[0]})
        if !ok{return nil,fmt.Errorf("unproved finite runtime regexp pattern")}
        for _,raw:=range values{
            descriptor,err:=typedIRRegexpNormalize(raw);if err!=nil{return nil,err}
            total+=len(raw)+len(descriptor.pattern)
            if total>512*1024{return nil,fmt.Errorf("regexp whole program descriptor budget exceeded")}
            site.descriptors=append(site.descriptors,descriptor)
        }
    }}
    return q,nil
}
func(q *typedIRRegexpProvider) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.owner==nil||q.source==nil||q.program==nil||q.stock==nil||q.stock.program!=q.program||
        q.program.SourcePackage(1)==nil||source!=q.program.SourcePackage(1).Type||dep!=q.owner.pkg||
        len(q.calls)==0{return false}
    imports:=source.Imports()
    return len(imports)==1&&imports[0]==dep&&q.program.StockPaths["regexp"]&&q.program.packageIDs[dep]==0
}
func(q *typedIRRegexpProvider) startupOwner(p *IRProgram,owner *typedIRInterfacePlanner)(*types.Package,error){
    if q==nil||q.program!=p||q.stock.owner!=owner||owner==nil||owner.stock!=q.stock||
        q.stock.regexpProvider!=q||!q.ownsStandardImport(p.SourcePackage(1).Type,q.owner.pkg){return nil,fmt.Errorf("different actual regexp startup owner")}
    return q.owner.pkg,nil
}
func(q *typedIRRegexpProvider) dueFor(id IRPackageID)bool{return q!=nil&&q.source!=nil&&id==1}
func(q *typedIRRegexpProvider) revalidate()error{
    if q==nil||q.stock==nil||q.stock.regexpProvider!=q{return fmt.Errorf("missing retained regexp provider")}
    now,err:=prepareTypedIRRegexpProvider(q.stock)
    if err!=nil{return err}
    if now==nil||now.owner.pkg!=q.owner.pkg||now.owner.nominal!=q.owner.nominal||!q.source.same(now.source)||len(q.calls)!=len(now.calls){return fmt.Errorf("different final checked regexp source/provider receipt")}
    for f,rows:=range q.calls{
        fresh:=now.calls[f];if len(fresh)!=len(rows){return fmt.Errorf("different final regexp call roster")}
        for sp,site:=range rows{
            n:=fresh[sp]
            if n==nil||n.f!=site.f||n.block!=site.block||n.index!=site.index||n.call!=site.call||n.operation!=site.operation||
                !site.sameInstruction(n.instruction)||!reflect.DeepEqual(site.descriptors,n.descriptors){return fmt.Errorf("different final regexp call/finite origin")}
        }
    }
    return nil
}
func(q *typedIRRegexpProvider) startupCode(e irRustEmitter)(string,error){
    if e.p!=q.program||e.interfaces==nil||e.interfaces.stock!=q.stock{return "",fmt.Errorf("different actual regexp initializer emitter")}
    return "    crate::go_regexp::initialize();\n",nil
}
func(e irRustEmitter) regexpOpaqueType(id IRTypeID)bool{
    if e.p==nil||id==0||int(id)>=len(e.p.Types)||e.interfaces==nil||e.interfaces.stock==nil{return false}
    q:=e.interfaces.stock.regexpProvider
    if q==nil||q.program!=e.p||q.owner==nil{return false}
    t:=e.p.Types[id].Go;return q.owner.ptr(t)||q.owner.value(t)
}
func(e irRustEmitter) regexpRustType(id IRTypeID)(string,bool,error){
    if !e.regexpOpaqueType(id){return "",false,nil}
    q:=e.interfaces.stock.regexpProvider
    if q.owner.ptr(e.p.Types[id].Go){return "crate::go_regexp::Handle",true,nil}
    return "",true,fmt.Errorf("opaque Regexp value is outside checked pointer scope")
}
func(e irRustEmitter) regexpZero(id IRTypeID)(string,bool,error){
    t,handled,err:=e.regexpRustType(id);if !handled||err!=nil{return "",handled,err}
    return t+"::default()",true,nil
}
func(q *typedIRRegexpProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||e.fn==nil||e.p!=q.program||e.interfaces==nil||e.interfaces.stock!=q.stock{return "",false,nil}
    site:=q.site(e.fn,i.Span)
    if site==nil{
        if i.Symbol!=0&&int(i.Symbol)<len(e.p.Symbols){
            ob:=e.p.Symbols[i.Symbol].Object
            if ob!=nil&&ob.Pkg()==q.owner.pkg{return "",true,fmt.Errorf("unprepared regexp stock operation")}
        }
        return "",false,nil
    }
    // Several other ordinary lowered operations may share a source
    // span. Only the actual checked direct invocation owns this site.
    if i.Op!=IRCall{return "",false,nil}
    if !site.sameInstruction(i){return "",true,fmt.Errorf("different final checked regexp instruction")}
    arg:=func(j int)string{return "(&"+e.value(i.Inputs[j])+")"}
    var expr string
    switch site.operation{
    case "must_compile":
        var rows strings.Builder;rows.WriteString("&[")
        for _,d:=range site.descriptors{
            for _,c:=range d.pattern{if c>=128{return "",true,fmt.Errorf("different checked normalized regexp descriptor")}}
            fmt.Fprintf(&rows,"crate::go_regexp::Descriptor { raw: %s, pattern: %s, names: &[",rustByteLiteral(d.raw),strconv.Quote(d.pattern))
            for _,name:=range d.names{rows.WriteString(rustByteLiteral(name));rows.WriteByte(',')}
            rows.WriteString("] },")
        }
        rows.WriteString("]")
        expr="crate::go_regexp::Handle::must_compile("+arg(0)+", "+rows.String()+")"
    case "match_string","find_string_submatch_index":
        expr="("+e.value(i.Inputs[0])+")."+site.operation+"("+arg(1)+")"
    case "replace_all_string":
        expr="("+e.value(i.Inputs[0])+").replace_all_string("+arg(1)+", "+arg(2)+", crate::go_regexp::REPLACEMENT_NAME_RANGES)"
    default:return "",true,fmt.Errorf("unproved prepared regexp operation")
    }
    if len(i.Results)==0{return expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}

const typedIRRegexpCargoManifest = `[package]
name = "go2rust-output"
version = "0.0.0"
edition = "2021"
publish = false

[dependencies]
regex = "=1.12.4"
`
const typedIRRegexpCargoLock = `# This file is automatically @generated by Cargo.
# It is not intended for manual editing.
version = 4

[[package]]
name = "aho-corasick"
version = "1.1.4"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "ddd31a130427c27518df266943a5308ed92d4b226cc639f5a8f1002816174301"
dependencies = [
 "memchr",
]

[[package]]
name = "go2rust-output"
version = "0.0.0"
dependencies = [
 "regex",
]

[[package]]
name = "memchr"
version = "2.7.6"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "f52b00d39961fc5b2736ea853c9cc86238e165017a493d1d5c8eac6bdc4cc273"

[[package]]
name = "regex"
version = "1.12.4"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "f1292b7759ae1cb9ec195452d1390a074f0cd8541ab7a5a8c31cd6db45d4a6ba"
dependencies = [
 "aho-corasick",
 "memchr",
 "regex-automata",
 "regex-syntax",
]

[[package]]
name = "regex-automata"
version = "0.4.13"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "5276caf25ac86c8d810222b3dbb938e512c55c6831a10f3e6ed1c93b84041f1c"
dependencies = [
 "aho-corasick",
 "memchr",
 "regex-syntax",
]

[[package]]
name = "regex-syntax"
version = "0.8.11"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "d6f6ff9a378485b298a5286656da665ba74413d36db0979633275d2e708145d4"
`

type typedIRRegexpAssetDescriptor struct{RawSHA256,NormalizedSHA256 string;Captures int}
type typedIRRegexpAssetSite struct{File IRFileID;Start,End int;Symbol IRSymbolID;Operation string;Descriptors []typedIRRegexpAssetDescriptor}
type typedIRRegexpAssetReceipt struct{
    Schema,GoVersion,UnicodeVersion,RuntimeSHA256,CargoManifestSHA256,CargoLockSHA256 string
    ReplacementRanges int
    Sites []typedIRRegexpAssetSite
}

// Rebind only the published runtime digest after the existing staged
// formatter/check/fix inventory validation. The input map is the raw
// checked emitter output, not tool-controlled staged metadata. Require
// the exact canonical raw receipt and locked Cargo/runtime asset pair;
// no other source or receipt field is changed.
func typedIRRegexpPublishedReceipt(files map[string][]byte,finalRuntime []byte)([]byte,error){
    raw,hasReceipt:=files["go2rust-stock-regexp.json"]
    runtime,hasRuntime:=files["src/go_regexp.rs"]
    if !hasReceipt&&!hasRuntime{return nil,nil}
    if !hasReceipt||!hasRuntime||len(raw)==0||len(runtime)==0||len(finalRuntime)==0{return nil,fmt.Errorf("missing paired prepared regexp publication asset")}
    var receipt typedIRRegexpAssetReceipt
    if err:=json.Unmarshal(raw,&receipt);err!=nil{return nil,fmt.Errorf("invalid raw prepared regexp publication receipt: %w",err)}
    canonical,err:=json.MarshalIndent(receipt,"","  ")
    if err!=nil{return nil,err}
    if string(append(canonical,'\n'))!=string(raw){return nil,fmt.Errorf("noncanonical raw prepared regexp publication receipt")}
    sum:=func(data []byte)string{return fmt.Sprintf("%x",sha256.Sum256(data))}
    if receipt.Schema!="go2rust-stock-regexp/v1"||receipt.GoVersion!="go1.26.3"||receipt.UnicodeVersion!="15.0.0"||
        receipt.ReplacementRanges!=706||len(receipt.Sites)==0||receipt.RuntimeSHA256!=sum(runtime)||
        string(files["Cargo.toml"])!=typedIRRegexpCargoManifest||string(files["Cargo.lock"])!=typedIRRegexpCargoLock||
        receipt.CargoManifestSHA256!=sum(files["Cargo.toml"])||receipt.CargoLockSHA256!=sum(files["Cargo.lock"]){
        return nil,fmt.Errorf("different raw prepared regexp publication custody")
    }
    receipt.RuntimeSHA256=sum(finalRuntime)
    refreshed,err:=json.MarshalIndent(receipt,"","  ")
    if err!=nil{return nil,err}
    return append(refreshed,'\n'),nil
}

func(q *typedIRRegexpProvider) appendAssets(root *strings.Builder,out map[string][]byte)error{
    if err:=q.revalidate();err!=nil{return err}
    if root==nil||out==nil||out["src/go_regexp.rs"]!=nil||out["go2rust-stock-regexp.json"]!=nil{return fmt.Errorf("different actual regexp asset owner")}
    // Exact host/target Unicode source and version were revalidated.
    // Preserve Go's replacement-name classification, independent of
    // the Rust engine's Unicode release.
    var ranges strings.Builder
    ranges.WriteString("\npub(crate) const REPLACEMENT_NAME_RANGES: &[(u32,u32)] = &[\n")
    start,count:=-1,0
    for r:=0;r<=unicode.MaxRune;r++{
        member:=unicode.IsLetter(rune(r))||unicode.IsDigit(rune(r))||r=='_'
        if member&&start<0{start=r}
        if !member&&start>=0{fmt.Fprintf(&ranges,"    (%d,%d),\n",start,r-1);count++;start=-1}
    }
    if start>=0{fmt.Fprintf(&ranges,"    (%d,%d),\n",start,unicode.MaxRune);count++}
    ranges.WriteString("];\n")
    if count!=706{return fmt.Errorf("different pinned Go replacement-name Unicode range census")}
    data:=append(append([]byte(nil),typedIRRegexpRust...),[]byte(ranges.String())...)
    root.WriteString("mod go_regexp;\n")
    out["src/go_regexp.rs"]=data
    var sites []typedIRRegexpAssetSite
    for f,rows:=range q.calls{for sp,site:=range rows{
        row:=typedIRRegexpAssetSite{File:sp.File,Start:sp.Start,End:sp.End,Symbol:f.Symbol,Operation:site.operation}
        for _,d:=range site.descriptors{row.Descriptors=append(row.Descriptors,typedIRRegexpAssetDescriptor{
            fmt.Sprintf("%x",sha256.Sum256([]byte(d.raw))),fmt.Sprintf("%x",sha256.Sum256([]byte(d.pattern))),len(d.names)-1})}
        sites=append(sites,row)
    }}
    sort.Slice(sites,func(i,j int)bool{a,b:=sites[i],sites[j];if a.File!=b.File{return a.File<b.File};if a.Start!=b.Start{return a.Start<b.Start};return a.Symbol<b.Symbol})
    receipt,err:=json.MarshalIndent(typedIRRegexpAssetReceipt{"go2rust-stock-regexp/v1","go1.26.3","15.0.0",fmt.Sprintf("%x",sha256.Sum256(data)),
        fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRRegexpCargoManifest))),fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRRegexpCargoLock))),
        count,sites},"","  ")
    if err!=nil{return err}
    out["go2rust-stock-regexp.json"]=append(receipt,'\n')
    return nil
}
