package compiler

// Generic explicitly selected raw-byte string and Linux lexical basename
// operations. The source role declarations, canonical direct call proof,
// actual stock source graph and final observer/effect transaction remain
// separate. This leaf is not an ordinary name-based standard-library grant,
// a filesystem adapter, or a general Unicode provider.

import (
    "crypto/sha256"
    _ "embed"
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

//go:embed runtime/go_native_byte_lexical.rs
var typedIRByteLexicalRust []byte

type typedIRByteLexicalOperation struct {
    path,name,kernel,role string
    inputs []types.BasicKind
    output types.BasicKind
}

func typedIRByteLexicalOperations() []typedIRByteLexicalOperation {
    return []typedIRByteLexicalOperation{
        {"path/filepath","Base","base","filepath-base",[]types.BasicKind{types.String},types.String},
        {"strings","TrimSpace","trim_space","strings-trim-space",[]types.BasicKind{types.String},types.String},
        {"strings","HasPrefix","has_prefix","strings-has-prefix",[]types.BasicKind{types.String,types.String},types.Bool},
        {"strings","HasSuffix","has_suffix","strings-has-suffix",[]types.BasicKind{types.String,types.String},types.Bool},
        {"strings","TrimPrefix","trim_prefix","strings-trim-prefix",[]types.BasicKind{types.String,types.String},types.String},
        {"strings","TrimSuffix","trim_suffix","strings-trim-suffix",[]types.BasicKind{types.String,types.String},types.String},
        {"strings","IndexByte","index_byte","strings-index-byte",[]types.BasicKind{types.String,types.Uint8},types.Int},
    }
}

type typedIRByteLexicalSourcePin struct {
    pkg,file,name string
    start,end int
    sha,fileSHA string
}

type typedIRByteLexicalSourceProof struct {
    pins []typedIRByteLexicalSourcePin
    spaces [][2]uint32 // exact actual selected Go IsSpace source property, nil if unused
}

type typedIRByteLexicalSite struct {
    site *typedIRCheckedExternalFunctionSite
    importSite typedIRStockStartupRoot
    operation typedIRByteLexicalOperation
}

type typedIRSelectedByteLexicalCalls struct {
    stock *preparedTypedIRStock
    graph *typedIRStockDependencyGraph
    filepathOwner,stringsOwner *types.Package
    extendedPath bool // v5 exact three-member Linux path operation proof
    extendedRuntime bool // separate explicit runtime request, never sufficient on its own
    operations map[*types.Func]typedIRByteLexicalOperation
    source typedIRByteLexicalSourceProof
    sites []typedIRByteLexicalSite
}

// A supplied owner is not an admission. Match the explicit checked
// capsule role and precisely its actual canonical supported member rows.
// Selected subsets are legal, but every listed operation must later have
// an actual physical retained site; no dummy calls or broad sibling grant.
func typedIRByteLexicalOwnerMembers(plan *typedIRDependencyCapsulePlan,owner *types.Package,
    path,role string,ops []typedIRByteLexicalOperation)(map[*types.Func]typedIRByteLexicalOperation,error){
    fail:=func()(map[*types.Func]typedIRByteLexicalOperation,error){
        return nil,fmt.Errorf("different actual selected byte lexical owner/member scope: %s",path)
    }
    if plan==nil{return fail()}
    spec:=plan.specs[path]
    if owner==nil{
        if spec!=nil&&spec.Provider==role{return fail()}
        return nil,nil
    }
    actual:=plan.owners[path]
    if spec==nil||actual==nil||actual.plan!=plan||actual.spec!=spec||
        spec.Path!=path||spec.Role!="stock_checked"||spec.Provider!=role||
        owner.Path()!=path||owner.Name()!=spec.Name||!owner.Complete()||
        actual.Package==nil||actual.Package.Type!=owner||actual.Export!=owner||
        actual.Source==nil||len(spec.Supported)==0||len(actual.supported)!=len(spec.Supported){
        return fail()
    }
    byName:=map[string]typedIRByteLexicalOperation{}
    for _,op:=range ops{if op.path==path{byName[op.name]=op}}
    out:=map[*types.Func]typedIRByteLexicalOperation{}
    for _,member:=range spec.Supported{
        op,ok:=byName[member.Name]
        fn,_:=owner.Scope().Lookup(member.Name).(*types.Func)
        row:=actual.supported[fn]
        if !ok||member.Kind!="function"||fn==nil||fn.Pkg()!=owner||fn.Origin()!=fn||
            fn.Parent()!=owner.Scope()||row==nil||row.Object!=fn||row.spec!=member||
            out[fn].name!=""{return fail()}
        out[fn]=op
    }
    return out,nil
}

// Complete actual physical owner roster from the same H95baae71
// source selection. Digest rows are sorted filename, role, SHA256 and
// decimal byte length, NUL-separated with one LF per row. This check
// does not claim a disposition for any private declaration or effect.
func typedIRByteLexicalOwnerInventory(plan *typedIRDependencyCapsulePlan,owner *types.Package,path string)error{
    fail:=func()error{return fmt.Errorf("different actual selected byte lexical physical owner: %s",path)}
    if plan==nil||owner==nil||owner.Path()!=path{return fail()}
    spec:=map[string]struct{count int;digest string}{
        "strings":{8,"60b602b96bc2ad90c6fb4ac167fbdd4f83be458238df99e5e3c3ecfcfc7fcf18"},
        "internal/stringslite":{1,"fd618620632c346e5edbfffa040db9859c1898d72c6e448c91476111c4af1ee2"},
        "path/filepath":{9,"cf1b638b47fb1918e3f6160dc2b7269062314a72d3a174c39ac27697bde924dd"},
        "internal/filepathlite":{5,"85c5e1b2b67fd203c5d32edb1414f40c20a4bb029190824870b72a5f4dae87e2"},
        "unicode":{5,"298a2c8fe1ecafc1cdc122434a1946d7cc4193d860830b3de2600ca17a718c4f"},
        "unicode/utf8":{1,"697ce4773143f884af8cf0c8750ddf5735fdcb629c2dadacb00786488495446c"},
        "internal/bytealg":{63,"cfb821dc31533ea0a3cb827f34e0104d3fd2fd2dd16541da395363ad159568e1"},
    }
    want,ok:=spec[path];if !ok{return fail()}
    actual:=plan.owners[path]
    if actual==nil||actual.plan!=plan||actual.spec==nil||actual.Package==nil||
        actual.Package.Type!=owner||actual.Export!=owner||len(actual.files)!=want.count{return fail()}
    if path!="strings"&&path!="path/filepath"&&
        ((actual.spec.Role!="stock_inventory"&&actual.spec.Role!="stock_checked")||
            len(actual.spec.Supported)!=0||len(actual.supported)!=0){return fail()}
    if err:=actual.revalidate();err!=nil{return err}
    files:=append([]*typedIRDependencyCapsuleFile(nil),actual.files...)
    for _,file:=range files{
        if file==nil||file.name==""||strings.ContainsAny(file.name,"\x00\r\n")||
            !typedIRDependencyCapsuleFileRole(file.role)||
            fmt.Sprintf("%x",sha256.Sum256(file.raw))!=file.sha256{return fail()}
    }
    sort.Slice(files,func(i,j int)bool{return files[i].name<files[j].name})
    var rows strings.Builder
    for j,file:=range files{
        if j!=0&&files[j-1].name==file.name{return fail()}
        fmt.Fprintf(&rows,"%s\x00%s\x00%s\x00%d\n",file.name,file.role,file.sha256,len(file.raw))
    }
    if fmt.Sprintf("%x",sha256.Sum256([]byte(rows.String())))!=want.digest{return fail()}
    return nil
}

// Retain physical region identity in the independent source checker,
// not an identifier spelling or a digest supplied by the manifest.
// The stock graph has already authenticated the complete selected
// source files and exact dependency objects; re-read the same pinned
// original bytes and require the actual parsed node's exact byte span.
func typedIRByteLexicalCheckRegion(source *typedIRCheckedStockStartupSource,node ast.Node,
    pin typedIRByteLexicalSourcePin)error{
    fail:=func()error{return fmt.Errorf("different actual selected byte lexical source region: %s.%s",pin.pkg,pin.name)}
    if source==nil||source.node==nil||source.node.inventory==nil||source.owner==nil||
        source.owner.Path()!=pin.pkg||source.fs==nil||node==nil||pin.start<0||pin.end<=pin.start||
        !typedIRStockInventoryName(pin.file)||len(pin.sha)!=64||len(pin.fileSHA)!=64{return fail()}
    a,b:=source.fs.PositionFor(node.Pos(),false),source.fs.PositionFor(node.End(),false)
    if !a.IsValid()||!b.IsValid()||a.Filename!=b.Filename||
        a.Filename!=filepath.Join(source.node.inventory.dir,pin.file)||
        a.Offset<pin.start||b.Offset>pin.end||b.Offset<=a.Offset{return fail()}
    if _,fn:=node.(*ast.FuncDecl);fn&&(a.Offset!=pin.start||b.Offset!=pin.end){return fail()}
    sum:=source.node.spec.sources[pin.file]
    if sum!=pin.fileSHA{return fail()}
    raw,err:=typedIRPrivateInitReadPinned(source.node.inventory.dir,pin.file,sum)
    if err!=nil{return err}
    if pin.end>len(raw)||fmt.Sprintf("%x",sha256.Sum256(raw[pin.start:pin.end]))!=pin.sha{return fail()}
    return nil
}

// Use the same selected graph owner for actual transitive stock source.
// Export-data references alone may omit a real private source dependency,
// so do not infer that dependency from a local direct-import census.
func typedIRByteLexicalCheckedDependency(g *typedIRStockDependencyGraph,path string)(*typedIRCheckedStockStartupSource,error){
    if g==nil||g.nodes[path]==nil||g.owners[path]==nil||g.nodes[path].owner!=g.owners[path]{
        return nil,fmt.Errorf("missing actual selected byte lexical source dependency: %s",path)
    }
    owner,err:=g.canonicalOwner(path);if err!=nil{return nil,err}
    if owner!=g.owners[path]{return nil,fmt.Errorf("different actual selected byte lexical source dependency")}
    return checkTypedIRStockStartupSource(g,owner)
}

func typedIRByteLexicalKnownPins() []typedIRByteLexicalSourcePin {
    return []typedIRByteLexicalSourcePin{
        {"strings","strings.go","IndexByte",2878,2954,"e738cf8e54ed6f27f9406f2802161ad6ea988a3e1bc62add8d64da734a509d92","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","asciiSpace",9279,9359,"e656e7799d7624f85c08e3b173c4bdc4dce175c009dfe7420657800a8378fa12","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","HasPrefix",13183,13265,"e20cb6bb420d980d0eb0380d7085ff154a39eeeb68c6bd4f5e08d29f0f5cbfa3","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","HasSuffix",13327,13409,"faee1a0f7908a3190df5a029e18975c7fed343998749977bec63c7df0db46cb2","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimLeftFunc",22726,22855,"0c13b4ccd3938b28edd11fbeff789df8ea9ebbd042abd49c4c79eaaabef9ada4","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimRightFunc",22974,23166,"b8a60d0299e156b556b84eec5648c740e7bc23c66d3e00c161f9a21ca490cd60","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimFunc",23292,23390,"65ef87ae9d24c43c4ac6ec0860cb8628da5942d0ade617456bbb897d4479aeaf","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","indexFunc",23907,24044,"69f7b632be4146fa29e5080b77cccc0da69c33544746a73b37056a720192955a","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","lastIndexFunc",24176,24382,"58617d07b488c2e3eaa6d3776141ace3b69776cb638b7aa8bb6554f9aa85fb55","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimSpace",27902,28702,"9be98e6e9e7284c0252db3970239e66d97bd3e8c80cc63ce2c79906391231079","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimPrefix",28832,28918,"2a3ecaf876180127816e5843f8480ba621cae61b19e3ec2768aa1524a4f2ab7e","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"strings","strings.go","TrimSuffix",29047,29133,"439b75d05d1236507ebcc0fe9c67c016db98ebec4a6bb1c85b1fca35b4af55f0","ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        {"internal/stringslite","strings.go","HasPrefix",391,491,"ad615ff653efef669de08cdf6ade7cc62447ed2683ed3cd6213b727fe82ab67c","764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        {"internal/stringslite","strings.go","HasSuffix",493,600,"02e76aa390c87c94c7835b4d65b1273e7259a44ff5255b4c7c1e22d85b5fdc1e","764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        {"internal/stringslite","strings.go","IndexByte",602,680,"b404a53b77601050a1d6782d69a43bd2332178040da438f229f21151d7ce74d7","764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        {"internal/stringslite","strings.go","TrimPrefix",2631,2740,"913157c18fe1739edee756ce8c93a4d8a80c6dff1c15eb53f686015c62e4e30f","764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        {"internal/stringslite","strings.go","TrimSuffix",2742,2858,"6d6cdedc4365c4384136ef6cde87e7dc2f9f1a91897e2f19a5977f716d5adf73","764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        {"path/filepath","path.go","FromSlash",3775,3850,"b80cee604a637089b29681f709a1a38a136af82098464a1c8262a17bfc85dc53","eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a"},
        {"path/filepath","path.go","Base",15082,15147,"b13737a9cb88016c1e687f8340431136dfe94949ca3ee0cf6bedd1ec5ad23e2d","eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a"},
        {"path/filepath","path.go","Dir",15538,15601,"d381a5ce976e01dfb52ae10d04e898c7913bb5377161b62b3e265353ad686f54","eb7d1ddb99b53810f008faf096d15cdcb28ae04c66024345fcfcd0b08397d93a"},
        {"internal/filepathlite","path.go","lazybuf",697,809,"30b47653f2efab688eaf6ac6e24c393e47d06eef4fd94424a0db6a1609805054","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","lazybuf.index",811,908,"942e4c9844b23023b51969138c4048f44388d6fbec36fa85f09b957dd356c8ea","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","lazybuf.append",910,1123,"8a70165bfb79b50d0dcee9d95cae746eabbbce679510074f9268e3dcba5fa07a","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","lazybuf.string",1236,1386,"d75b51388de161ff9a64a17464482be0e009a2f2a38204e594ff91085aa7139b","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","Clean",1416,3262,"2c70d172f868e97737b48e97ec0c4a40f8c47ae93cb0bb0feadea0d206969333","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","Dir",5367,5623,"165b1e7370259cf0f751a867065e51016d411f58aa6ca24cf647d7e25aa7e481","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path_nonwindows.go","postClean",203,234,"6ec77ebe1edce69e79ce31a043e1f77e30a2e90e714fb2ebd350ca5b5eb4a1c9","11ed265feded7213c38bff7b28ed9924fd4d664f81ed5cb408f76d5aed9d8fc5"},
        {"internal/filepathlite","path.go","FromSlash",4097,4223,"e7d633d38b1c685ee476d058b5d4e8978b77cd3cb8d78480effea217ed634c44","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","Base",4857,5341,"a435ff7d2bffb2f5fae001a821aaab620321574507237c3ee65656874dff6e64","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path.go","VolumeName",5663,5748,"7614c64aa6728fe343cef72faa2912e84696ab482836b8cf4a3ebd8c3de80871","dd1a0138328d6353d089d6ba8e04905d9e951bedfef1b85913c64de2ca2fd223"},
        {"internal/filepathlite","path_unix.go","Separator",289,339,"f92fe461710f498c3651d5e10e011968b13d622fd42904c82053adafb175edd7","91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af"},
        {"internal/filepathlite","path_unix.go","IsPathSeparator",399,460,"715d43cf5c948d5dde3b51566d838378568087e26e97b3a75abd5dd626b2018c","91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af"},
        {"internal/filepathlite","path_unix.go","volumeNameLen",885,934,"e6a42b2b17177c08e71a974c420696156db425f8d3989dbf0998d5ff6b2895fb","91b9b7d3719089cf1d6decc8cae667fe7ee32230b43d567def169d0ff66505af"},
        {"unicode","graphic.go","IsSpace",4043,4302,"1dd6d04304e5f569ead06ac67e8a059dcef430ac92643827d7d20373d80f5352","46a43107a87c88cf17a05a557e00dbf6b0f4bb53ebcd7d3035e02f1e67c428be"},
        {"unicode","letter.go","MaxLatin1",475,532,"e968f3f1b632f1be45a28e9a4a1af7a34986ff4bbee728a48f45b10944df4a98","b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
        {"unicode","letter.go","linearMax",3088,3108,"dd53f592b3590c21e228f2c7398a7f1b4109ac97643335a89fedab47314c3292","b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
        {"unicode","letter.go","is16",3177,3794,"b36b608ed5b01fc48352d6f5e9c2fa8786a6418f0bb4afedb991db002876fece","b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
        {"unicode","letter.go","is32",3863,4461,"2712cdc0126ee2f48c5a8e69e2dd9136ec670b23d7925891217474595ac4b62b","b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
        {"unicode","letter.go","isExcludingLatin",4864,5246,"2763049303fa5419f0742a75ede5d534a0095c6e1f051dedc9377f08587888f2","b35a6d259313cef88d07e9e4027b8bd72c60ae140418f5be2c41a2ecea6074fe"},
        {"unicode","tables.go","_White_Space",208545,208783,"a3c3df9d348a621124c7f202c3660ae382f6516b6d78fb079946238c451b76b2","6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1"},
        {"unicode","tables.go","White_Space",214154,214302,"0eb218dc57f178707ddad0b9e477357c7d1cb85b1bb77ed94552ffb5732526ce","6a88d48746c4b2c471cc04ae40559694b734770212e6f5ea5f1962adb0c0bdb1"},
        {"unicode/utf8","utf8.go","RuneError",616,696,"a1aa569c3eaa95838c9a44ee260294df6176bf09389cad5294b0e2f0dbf62356","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","RuneSelf",697,799,"a6a68764f2633ba57007487dd61b88955d1be5884afbee39e2c89ded6fa8f3b0","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","UTFMax",863,953,"6da695f8c1f02c258eee469cd3683e3ed2507b1df8988b19fed3952d2a74a5f1","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","xx",1691,1720,"3453ef4b5d7284bc2636477330ff0d23adeb3cd4fb3edd85a80c5818bf79121f","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","as",1721,1748,"1c68880410daf7a2aca3cb9d93d0cd46659af29d3eff210d25544e1b77726aca","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s1",1749,1779,"558916b1fb3d76f42b7cce99742b45265e83eafb06c16a9466f96e8e28076b3a","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s2",1780,1810,"be5811f413c3eecb7f101e1a365808613ebf1fd9bbb36685e6b823314d3d7159","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s3",1811,1841,"a3699e23ff483cd5f3cd8bf65761b962bbbd189b3bfe2d352eab5e252709f42e","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s4",1842,1872,"924c516ab2872495c606c7314b4eb37094a6f3683d7d1dff0b172621088d2a36","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s5",1873,1903,"734b3147500c11b35728899e6944f69000acd119bd0a8ed2f91b3f401a2f5eb5","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s6",1904,1934,"fefa2fabcca7e77cdd68177148e035fb3700861a17207eb16517a9ef313d70fe","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","s7",1935,1965,"93f70d312756f6c32df75e988aaabfcf3538eb533508168cdd5ddc1ded930c24","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","first",2170,3571,"4e800edd8de979df84ef7ccdd5c5fa6d99a1f01f2c899523f92267b33bec7150","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","acceptRanges",3857,3984,"ff1800bc881c4af209db1cae0f90669dafb65ae90c3be1ed89dc80c8edc5f97a","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","DecodeRuneInString",7246,7571,"680832d629728653fc12c1f8d1f323486f1af4088cb4c71e56a2cfab072d54d1","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"unicode/utf8","utf8.go","DecodeLastRuneInString",10078,10637,"95d9f897607272c2e77b18aa8c14be60fc4fcea8f923143eacfc76326421847b","3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"},
        {"internal/bytealg","indexbyte_native.go","IndexByte",343,379,"da89b3f217f6a05812f21551608a6acc9983cf4a6b7aa626f2efcb01d4962458","3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331"},
        {"internal/bytealg","indexbyte_native.go","IndexByteString",395,437,"4bd6a101f17f97c7f1d19e0dac457fed6261bdfa841d5f1cdc4424f17d0553b3","3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331"},
    }
}

// Resolve an actual original source declaration, not a spelling-only
// object or a copied AST. For grouped data declarations use the actual
// ValueSpec, except when the known source region begins at its GenDecl.
func typedIRByteLexicalSourceMember(source *typedIRCheckedStockStartupSource,name string,start int)(ast.Node,types.Object,error){
    if source==nil||source.checked==nil||source.info==nil||source.fs==nil{
        return nil,nil,fmt.Errorf("missing actual byte lexical source member")
    }
    obj:=source.checked.Scope().Lookup(name)
    if obj==nil||obj.Pkg()!=source.checked||obj.Parent()!=source.checked.Scope(){
        return nil,nil,fmt.Errorf("missing actual checked byte lexical source member: %s.%s",source.checked.Path(),name)
    }
    var found ast.Node
    add:=func(node ast.Node)bool{if found!=nil{return false};found=node;return true}
    for _,file:=range source.files{for _,declaration:=range file.Decls{
        switch d:=declaration.(type){
        case *ast.FuncDecl:
            if source.info.Defs[d.Name]==obj&&!add(d){return nil,nil,fmt.Errorf("duplicate actual byte lexical function")}
        case *ast.GenDecl:
            for _,raw:=range d.Specs{
                var match bool
                switch v:=raw.(type){
                case *ast.ValueSpec:
                    for _,id:=range v.Names{if source.info.Defs[id]==obj{match=true}}
                case *ast.TypeSpec:match=source.info.Defs[v.Name]==obj
                }
                if !match{continue}
                var node ast.Node=raw
                if len(d.Specs)==1&&source.fs.PositionFor(d.Pos(),false).Offset==start{
                    node=d
                }
                if !add(node){return nil,nil,fmt.Errorf("duplicate actual byte lexical declaration")}
            }
        }
    }}
    if found==nil{return nil,nil,fmt.Errorf("missing actual physical byte lexical source declaration")}
    return found,obj,nil
}

func typedIRByteLexicalFunc(source *typedIRCheckedStockStartupSource,name string,params,results []types.Type)(*ast.FuncDecl,*types.Func,error){
    fail:=func()(*ast.FuncDecl,*types.Func,error){return nil,nil,fmt.Errorf("different actual typed byte lexical function: %s",name)}
    if source==nil||source.checked==nil||source.info==nil{return fail()}
    fn,_:=source.checked.Scope().Lookup(name).(*types.Func)
    if fn==nil||fn.Pkg()!=source.checked||fn.Parent()!=source.checked.Scope()||fn.Origin()!=fn{return fail()}
    sig,_:=fn.Type().(*types.Signature)
    if sig==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        !irStdSignature(sig,false,params,results){return fail()}
    d:=source.declaration(fn)
    if d==nil||d.Body==nil||source.info.Defs[d.Name]!=fn{return fail()}
    return d,fn,nil
}

func typedIRByteLexicalForward(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,target *types.Func)bool{
    if source==nil||source.info==nil||d==nil||target==nil{return false}
    fn,_:=source.info.Defs[d.Name].(*types.Func);if fn==nil{return false}
    sig,_:=fn.Type().(*types.Signature)
    targetSig,_:=target.Type().(*types.Signature)
    call,_:=ast.Unparen(typedIRStockErrorReturn(d)).(*ast.CallExpr)
    if sig==nil||targetSig==nil||!types.Identical(sig,targetSig)||call==nil||call.Ellipsis.IsValid()||
        len(call.Args)!=sig.Params().Len()||typedIRStockRootExprObject(call.Fun,source.info)!=target{return false}
    for j,arg:=range call.Args{if typedIRStockRootExprObject(arg,source.info)!=sig.Params().At(j){return false}}
    return true
}

func typedIRByteLexicalUses(source *typedIRCheckedStockStartupSource,node ast.Node,objects ...types.Object)bool{
    if source==nil||source.info==nil||node==nil{return false}
    needed:=map[types.Object]bool{}
    for _,obj:=range objects{if obj==nil{return false};needed[obj]=true}
    ast.Inspect(node,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok{delete(needed,source.info.Uses[id])};return true})
    return len(needed)==0
}

func typedIRByteLexicalNoRootWrites(source *typedIRCheckedStockStartupSource,objects ...types.Object)bool{
    if source==nil||source.info==nil{return false}
    roots:=map[types.Object]bool{}
    for _,obj:=range objects{if obj==nil{return false};roots[obj]=true}
    contains:=func(n ast.Node)bool{
        found:=false
        ast.Inspect(n,func(x ast.Node)bool{if id,ok:=x.(*ast.Ident);ok&&roots[source.info.Uses[id]]{found=true};return !found})
        return found
    }
    for _,file:=range source.files{
        bad:=false
        ast.Inspect(file,func(n ast.Node)bool{
            if bad{return false}
            switch x:=n.(type){
            case *ast.AssignStmt:
                for _,lhs:=range x.Lhs{if contains(lhs){bad=true;break}}
            case *ast.IncDecStmt:bad=contains(x.X)
            case *ast.RangeStmt:
                if x.Tok==token.ASSIGN&&(x.Key!=nil&&contains(x.Key)||x.Value!=nil&&contains(x.Value)){bad=true}
            case *ast.UnaryExpr:
                if x.Op==token.AND&&contains(x.X){bad=true}
            }
            return !bad
        })
        if bad{return false}
    }
    return true
}

func typedIRByteLexicalUint(source *typedIRCheckedStockStartupSource,expr ast.Expr,want uint64)bool{
    if source==nil||source.info==nil||expr==nil{return false}
    v:=source.info.Types[expr].Value
    if v==nil{return false}
    got,ok:=constant.Uint64Val(v);return ok&&got==want
}

func typedIRByteLexicalValueSpec(node ast.Node)*ast.ValueSpec{
    switch x:=node.(type){
    case *ast.ValueSpec:return x
    case *ast.GenDecl:
        if len(x.Specs)==1{v,_:=x.Specs[0].(*ast.ValueSpec);return v}
    }
    return nil
}

func typedIRByteLexicalConst(source *typedIRCheckedStockStartupSource,name string,want uint64)bool{
    if source==nil||source.checked==nil{return false}
    obj,_:=source.checked.Scope().Lookup(name).(*types.Const)
    if obj==nil||obj.Pkg()!=source.checked{return false}
    value,ok:=constant.Uint64Val(obj.Val());return ok&&value==want
}

// The retained historical source did not include these private helper
// regions. Never invent their byte spans or claim a prior body audit.
// Authenticate the complete actual selected pinned file, then require
// the actual typed declaration geometry and bounded source checks below.
// Retain the newly observed exact physical node digest for the final
// same-source revalidation/independent source-effect review.
func typedIRByteLexicalActualPrivatePin(source *typedIRCheckedStockStartupSource,node ast.Node,
    name,file,fileSHA string)(typedIRByteLexicalSourcePin,error){
    if source==nil||source.node==nil||source.node.inventory==nil||source.owner==nil||
        source.fs==nil||node==nil||source.node.spec.sources[file]!=fileSHA{
        return typedIRByteLexicalSourcePin{},fmt.Errorf("missing actual pinned byte lexical private source: %s",name)
    }
    a,b:=source.fs.PositionFor(node.Pos(),false),source.fs.PositionFor(node.End(),false)
    if !a.IsValid()||!b.IsValid()||a.Filename!=b.Filename||a.Filename!=filepath.Join(source.node.inventory.dir,file)||
        a.Offset<0||b.Offset<=a.Offset{return typedIRByteLexicalSourcePin{},fmt.Errorf("different actual byte lexical private source span")}
    raw,err:=typedIRPrivateInitReadPinned(source.node.inventory.dir,file,fileSHA);if err!=nil{return typedIRByteLexicalSourcePin{},err}
    if b.Offset>len(raw){return typedIRByteLexicalSourcePin{},fmt.Errorf("different actual byte lexical private source bytes")}
    return typedIRByteLexicalSourcePin{source.owner.Path(),file,name,a.Offset,b.Offset,
        fmt.Sprintf("%x",sha256.Sum256(raw[a.Offset:b.Offset])),fileSHA},nil
}

// Actual selected Go 1.26.3 VolumeName forwards its exact prefix
// through FromSlash. On the selected Linux source, the first guard
// in that same canonical helper is a checked compile-time true slash
// identity and returns the original input, not a rewritten path.
// The unentered other-separator return is pinned source only.
func typedIRByteLexicalVolumeName(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,fn,volumeLen,fromSlash *types.Func)bool{
    if source==nil||source.info==nil||source.checked==nil||d==nil||fn==nil||volumeLen==nil||fromSlash==nil||
        source.info.Defs[d.Name]!=fn||source.checked.Scope().Lookup("VolumeName")!=fn||
        source.checked.Scope().Lookup("volumeNameLen")!=volumeLen||
        source.checked.Scope().Lookup("FromSlash")!=fromSlash{return false}
    sig,_:=fn.Type().(*types.Signature)
    if sig==nil||!irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.String]})||
        !types.Identical(fn.Type(),fromSlash.Type()){return false}
    conversion,_:=ast.Unparen(typedIRStockErrorReturn(d)).(*ast.CallExpr)
    if conversion==nil||conversion.Ellipsis.IsValid()||len(conversion.Args)!=1||
        typedIRStockRootExprObject(conversion.Fun,source.info)!=fromSlash||
        !typedIRMethodSiteIdentical(source.info.TypeOf(conversion),types.Typ[types.String]){return false}
    slice,_:=ast.Unparen(conversion.Args[0]).(*ast.SliceExpr)
    if slice==nil||slice.Slice3||slice.Low!=nil||slice.High==nil||slice.Max!=nil||
        !typedIRMethodSiteIdentical(source.info.TypeOf(slice),types.Typ[types.String])||
        typedIRStockRootExprObject(slice.X,source.info)!=sig.Params().At(0){return false}
    call,_:=ast.Unparen(slice.High).(*ast.CallExpr)
    return call!=nil&&!call.Ellipsis.IsValid()&&len(call.Args)==1&&
        typedIRStockRootExprObject(call.Fun,source.info)==volumeLen&&
        typedIRMethodSiteIdentical(source.info.TypeOf(call),types.Typ[types.Int])&&
        typedIRStockRootExprObject(call.Args[0],source.info)==sig.Params().At(0)
}

func typedIRByteLexicalFromSlashLinux(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,fn *types.Func)bool{
    if source==nil||source.info==nil||source.checked==nil||d==nil||d.Body==nil||fn==nil||
        source.info.Defs[d.Name]!=fn||source.checked.Scope().Lookup("FromSlash")!=fn||
        len(d.Body.List)!=2{return false}
    sig,_:=fn.Type().(*types.Signature)
    if sig==nil||!irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.String]}){return false}
    parameter:=sig.Params().At(0)
    separator,_:=source.checked.Scope().Lookup("Separator").(*types.Const)
    if separator==nil||separator.Pkg()!=source.checked||!typedIRByteLexicalConst(source,"Separator",47){return false}
    guard,_:=d.Body.List[0].(*ast.IfStmt)
    if guard==nil||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return false}
    condition,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if condition==nil||condition.Op!=token.EQL||typedIRStockRootExprObject(condition.X,source.info)!=separator||
        !typedIRByteLexicalUint(source,condition.Y,47){return false}
    checked:=source.info.Types[condition].Value
    if checked==nil||checked.Kind()!=constant.Bool||!constant.BoolVal(checked){return false}
    identity,_:=guard.Body.List[0].(*ast.ReturnStmt)
    if identity==nil||len(identity.Results)!=1||
        typedIRStockRootExprObject(identity.Results[0],source.info)!=parameter{return false}
    // Pinned but unreachable in this exact Linux checked constant
    // branch. Verify the actual canonical source reference/arguments
    // without authorizing or interpreting the replacement helper.
    other,_:=d.Body.List[1].(*ast.ReturnStmt)
    if other==nil||len(other.Results)!=1{return false}
    call,_:=ast.Unparen(other.Results[0]).(*ast.CallExpr)
    replacement,_:=source.checked.Scope().Lookup("replaceStringByte").(*types.Func)
    return replacement!=nil&&replacement.Pkg()==source.checked&&replacement.Parent()==source.checked.Scope()&&
        replacement.Origin()==replacement&&call!=nil&&!call.Ellipsis.IsValid()&&len(call.Args)==3&&
        typedIRStockRootExprObject(call.Fun,source.info)==replacement&&
        typedIRStockRootExprObject(call.Args[0],source.info)==parameter&&
        typedIRByteLexicalUint(source,call.Args[1],47)&&
        typedIRStockRootExprObject(call.Args[2],source.info)==separator
}

func typedIRByteLexicalRuneStart(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,fn *types.Func)bool{
    if source==nil||fn==nil||d==nil{return false}
    sig,_:=fn.Type().(*types.Signature);if sig==nil||sig.Params().Len()!=1{return false}
    ne,_:=ast.Unparen(typedIRStockErrorReturn(d)).(*ast.BinaryExpr)
    if ne==nil||ne.Op!=token.NEQ||!typedIRByteLexicalUint(source,ne.Y,0x80){return false}
    mask,_:=ast.Unparen(ne.X).(*ast.BinaryExpr)
    return mask!=nil&&mask.Op==token.AND&&typedIRStockRootExprObject(mask.X,source.info)==sig.Params().At(0)&&
        typedIRByteLexicalUint(source,mask.Y,0xc0)
}

// Canonical pinned UTF-8 decoder source may only read its actual two
// tables and constants, sample local scalar/string values, and use
// ordinary bounded typed expressions/control and builtin len. The
// same exact utf8.go SHA is already the original native raw-rune
// provider pin. This is an additional actual source check for the
// unretained slow helper, not a proof of arbitrary decoder algorithms.
func typedIRByteLexicalSlowDecoder(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,fn *types.Func)bool{
    if source==nil||source.info==nil||source.checked==nil||d==nil||d.Body==nil||fn==nil{return false}
    first,_:=source.checked.Scope().Lookup("first").(*types.Var)
    accept,_:=source.checked.Scope().Lookup("acceptRanges").(*types.Var)
    runeError,_:=source.checked.Scope().Lookup("RuneError").(*types.Const)
    if first==nil||accept==nil||runeError==nil||!typedIRByteLexicalUses(source,d.Body,first,accept,runeError){return false}
    a,_:=first.Type().Underlying().(*types.Array);b,_:=accept.Type().Underlying().(*types.Array)
    if a==nil||a.Len()!=256||!types.Identical(a.Elem(),types.Typ[types.Uint8])||b==nil||b.Len()!=16{return false}
    bad:=false
    widths:=map[uint64]bool{}
    localWrite:=func(expr ast.Expr)bool{
        id,_:=ast.Unparen(expr).(*ast.Ident);if id==nil{return false}
        if id.Name=="_"{return true}
        obj:=source.info.Defs[id];if obj==nil{obj=source.info.Uses[id]}
        v,_:=obj.(*types.Var);return v!=nil&&v.Pkg()==source.checked&&v.Parent()!=source.checked.Scope()
    }
    ast.Inspect(d.Body,func(n ast.Node)bool{
        if bad{return false}
        switch x:=n.(type){
        case *ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.FuncLit,*ast.RangeStmt,*ast.ForStmt,*ast.SelectStmt,*ast.BranchStmt:
            bad=true
        case *ast.AssignStmt:
            for _,lhs:=range x.Lhs{if !localWrite(lhs){bad=true;break}}
        case *ast.IncDecStmt:bad=!localWrite(x.X)
        case *ast.UnaryExpr:
            if x.Op==token.AND||x.Op==token.ARROW{bad=true}
        case *ast.CallExpr:
            if x.Ellipsis.IsValid(){bad=true;break}
            tv:=source.info.Types[x.Fun]
            if tv.IsType(){
                if len(x.Args)!=1{bad=true;break}
                _,ok:=tv.Type.Underlying().(*types.Basic);bad=!ok
            }else{bad=typedIRStockRootExprObject(x.Fun,source.info)!=types.Universe.Lookup("len")}
        case *ast.ReturnStmt:
            if len(x.Results)!=2{bad=true;break}
            v:=source.info.Types[x.Results[1]].Value
            if v==nil{bad=true;break}
            w,ok:=constant.Uint64Val(v)
            if !ok||w>4{bad=true;break};widths[w]=true
        case *ast.Ident:
            obj:=source.info.Uses[x];if obj==nil{break}
            if pkg:=obj.Pkg();pkg!=nil&&pkg!=source.checked{bad=true;break}
            if obj.Pkg()==source.checked&&obj.Parent()==source.checked.Scope(){
                switch obj.(type){
                case *types.Const:
                case *types.Var:bad=obj!=first&&obj!=accept
                default:
                    // Package-local named table element fields occur
                    // through their checked selection, not as a global.
                    bad=true
                }
            }
        }
        return !bad
    })
    if bad||len(widths)!=5{return false}
    for width:=uint64(0);width<=4;width++{if !widths[width]{return false}}
    return true
}

// The exact source-pinned Go IsSpace implementation has an explicit
// Latin-1 switch and the selected generated White_Space RangeTable.
// Decode its actual typed constant values and stride rows; do not
// call an ambient host Unicode implementation or infer a newer table.
func typedIRByteLexicalWhitespace(unicodeSource,stringsSource *typedIRCheckedStockStartupSource,
    isSpace *ast.FuncDecl,tableNode,aliasNode,asciiNode ast.Node)([][2]uint32,error){
    ranges,err:=typedIRUnicodeWhitespace(unicodeSource,isSpace,tableNode,aliasNode)
    if err!=nil{return nil,err}
    fail:=func()([][2]uint32,error){return nil,fmt.Errorf("different actual selected Go whitespace property source")}
    asciiSpec:=typedIRByteLexicalValueSpec(asciiNode)
    if stringsSource==nil||asciiSpec==nil||len(asciiSpec.Names)!=1||len(asciiSpec.Values)!=1{return fail()}
    asciiObj,_:=stringsSource.info.Defs[asciiSpec.Names[0]].(*types.Var)
    if asciiObj==nil||stringsSource.checked.Scope().Lookup("asciiSpace")!=asciiObj||
        !typedIRByteLexicalNoRootWrites(stringsSource,asciiObj){return fail()}
    good:=map[uint32]bool{}
    for _,r:=range ranges{for n:=r[0];n<=r[1]&&n<128;n++{good[n]=true}}
    // Confirm ASCII fast-path table keys are exactly the ASCII subset
    // of the same Latin-1 switch, with actual one-byte membership.
    arr,_:=asciiObj.Type().Underlying().(*types.Array)
    asc,_:=ast.Unparen(asciiSpec.Values[0]).(*ast.CompositeLit)
    if arr==nil||arr.Len()!=256||!types.Identical(arr.Elem(),types.Typ[types.Uint8])||asc==nil||
        !types.Identical(stringsSource.info.TypeOf(asc),asciiObj.Type()){return fail()}
    ascii:=map[uint32]bool{}
    for _,elm:=range asc.Elts{
        kv,_:=elm.(*ast.KeyValueExpr);if kv==nil||!typedIRByteLexicalUint(stringsSource,kv.Value,1){return fail()}
        v:=stringsSource.info.Types[kv.Key].Value;if v==nil{return fail()}
        n,ok:=constant.Uint64Val(v);if !ok||n>=128||ascii[uint32(n)]||!good[uint32(n)]{return fail()}
        ascii[uint32(n)]=true
    }
    for n:=range good{if n<128&&!ascii[n]{return fail()}}
    return ranges,nil
}

// Direct unicode.IsSpace and the Unicode portion of strings.TrimSpace
// share one checked table decoder. Only TrimSpace needs strings.asciiSpace.
func typedIRUnicodeWhitespace(unicodeSource *typedIRCheckedStockStartupSource,
    isSpace *ast.FuncDecl,tableNode,aliasNode ast.Node)([][2]uint32,error){
    fail:=func()([][2]uint32,error){return nil,fmt.Errorf("different actual selected Go whitespace property source")}
    if unicodeSource==nil||isSpace==nil||isSpace.Body==nil||
        !typedIRByteLexicalConst(unicodeSource,"MaxLatin1",255){return fail()}
    tableSpec,aliasSpec:=typedIRByteLexicalValueSpec(tableNode),
        typedIRByteLexicalValueSpec(aliasNode)
    if tableSpec==nil||aliasSpec==nil||
        len(tableSpec.Names)!=1||len(tableSpec.Values)!=1||len(aliasSpec.Names)!=1||len(aliasSpec.Values)!=1{return fail()}
    tableObj,_:=unicodeSource.info.Defs[tableSpec.Names[0]].(*types.Var)
    aliasObj,_:=unicodeSource.info.Defs[aliasSpec.Names[0]].(*types.Var)
    if tableObj==nil||aliasObj==nil||
        unicodeSource.checked.Scope().Lookup("_White_Space")!=tableObj||
        unicodeSource.checked.Scope().Lookup("White_Space")!=aliasObj||
        typedIRStockRootExprObject(aliasSpec.Values[0],unicodeSource.info)!=tableObj||
        !types.Identical(tableObj.Type(),aliasObj.Type())||
        !typedIRByteLexicalUses(unicodeSource,isSpace.Body,aliasObj)||
        !typedIRByteLexicalNoRootWrites(unicodeSource,tableObj,aliasObj){return fail()}
    pointer,_:=tableObj.Type().Underlying().(*types.Pointer)
    if pointer==nil{return fail()}
    named,_:=types.Unalias(pointer.Elem()).(*types.Named)
    if named==nil||named.Obj()!=unicodeSource.checked.Scope().Lookup("RangeTable"){return fail()}
    layout,_:=named.Underlying().(*types.Struct)
    if layout==nil||layout.NumFields()!=3{return fail()}
    wantFields:=[]string{"R16","R32","LatinOffset"}
    for j,name:=range wantFields{if layout.Field(j).Name()!=name{return fail()}}
    if !types.Identical(layout.Field(2).Type(),types.Typ[types.Int]){return fail()}
    r16,_:=layout.Field(0).Type().Underlying().(*types.Slice)
    r32,_:=layout.Field(1).Type().Underlying().(*types.Slice)
    if r16==nil||r32==nil{return fail()}
    for j,t:=range []types.Type{r16.Elem(),r32.Elem()}{
        n,_:=types.Unalias(t).(*types.Named)
        if n==nil||n.Obj()!=unicodeSource.checked.Scope().Lookup([]string{"Range16","Range32"}[j]){return fail()}
        st,_:=n.Underlying().(*types.Struct);if st==nil||st.NumFields()!=3{return fail()}
        scalar:=types.Typ[types.Uint16];if j==1{scalar=types.Typ[types.Uint32]}
        for k,name:=range []string{"Lo","Hi","Stride"}{
            if st.Field(k).Name()!=name||!types.Identical(st.Field(k).Type(),scalar){return fail()}
        }
    }
    address,_:=ast.Unparen(tableSpec.Values[0]).(*ast.UnaryExpr)
    if address==nil||address.Op!=token.AND{return fail()}
    literal,_:=ast.Unparen(address.X).(*ast.CompositeLit)
    if literal==nil||!types.Identical(unicodeSource.info.TypeOf(literal),named)||len(literal.Elts)!=2{return fail()}
    var rows *ast.CompositeLit
    offset:=-1
    for _,elm:=range literal.Elts{
        key,_:=elm.(*ast.KeyValueExpr);if key==nil{return fail()}
        id,_:=key.Key.(*ast.Ident);if id==nil{return fail()}
        switch unicodeSource.info.Uses[id]{
        case layout.Field(0):
            if rows!=nil{return fail()};rows,_=ast.Unparen(key.Value).(*ast.CompositeLit)
        case layout.Field(2):
            v:=unicodeSource.info.Types[key.Value].Value
            if v==nil||offset!=-1{return fail()}
            n,ok:=constant.Int64Val(v);if !ok||n<0||n>100{return fail()};offset=int(n)
        default:return fail()
        }
    }
    if rows==nil||!types.Identical(unicodeSource.info.TypeOf(rows),layout.Field(0).Type())||
        offset<0||offset>=len(rows.Elts)||len(rows.Elts)>100{return fail()}
    // Latin-1 selection is the actual pinned switch on the checked
    // function's rune parameter, followed by explicit false and the
    // checked isExcludingLatin source. Read exact checked case values.
    declaration,_:=unicodeSource.info.Defs[isSpace.Name].(*types.Func)
    if declaration==nil{return fail()}
    sig,_:=declaration.Type().(*types.Signature)
    if sig==nil||sig.Params().Len()!=1||len(isSpace.Body.List)!=2{return fail()}
    gate,_:=isSpace.Body.List[0].(*ast.IfStmt)
    if gate==nil||gate.Init!=nil||gate.Else!=nil||gate.Body==nil||len(gate.Body.List)!=2{return fail()}
    sw,_:=gate.Body.List[0].(*ast.SwitchStmt)
    if sw==nil||sw.Init!=nil||sw.Body==nil||len(sw.Body.List)!=1||
        typedIRStockRootExprObject(sw.Tag,unicodeSource.info)!=sig.Params().At(0){return fail()}
    cc,_:=sw.Body.List[0].(*ast.CaseClause)
    if cc==nil||len(cc.List)==0||len(cc.Body)!=1{return fail()}
    good:=map[uint32]bool{}
    for _,expr:=range cc.List{
        v:=unicodeSource.info.Types[expr].Value;if v==nil{return fail()}
        n,ok:=constant.Uint64Val(v);if !ok||n>255||good[uint32(n)]{return fail()}
        good[uint32(n)]=true
    }
    var previous uint64
    for j,raw:=range rows.Elts{
        row,_:=raw.(*ast.CompositeLit)
        if row==nil||len(row.Elts)!=3||!types.Identical(unicodeSource.info.TypeOf(row),r16.Elem()){return fail()}
        var v [3]uint64
        for k,expr:=range row.Elts{
            c:=unicodeSource.info.Types[expr].Value;if c==nil{return fail()}
            n,ok:=constant.Uint64Val(c);if !ok||n>0xffff{return fail()};v[k]=n
        }
        lo,hi,stride:=v[0],v[1],v[2]
        if lo>hi||stride==0||(hi-lo)%stride!=0||j!=0&&lo<=previous{return fail()}
        previous=hi
        if j<offset{
            if hi>255{return fail()}
            continue
        }
        for n:=lo;n<=hi;n+=stride{
            if n>255{if good[uint32(n)]{return fail()};good[uint32(n)]=true}
        }
    }
    if good[0xfffd]||len(good)!=25{return fail()}
    var out [][2]uint32
    for n:=uint32(0);n<=0xffff;n++{if good[n]{
        if len(out)!=0&&out[len(out)-1][1]+1==n{out[len(out)-1][1]=n}else{out=append(out,[2]uint32{n,n})}
    }}
    // Independently audited exact actual H95baae71 source values;
    // compare the derived actual typed source property, not generate
    // from this expectation or an ambient Unicode version.
    want:=[][2]uint32{{9,13},{0x20,0x20},{0x85,0x85},{0xa0,0xa0},{0x1680,0x1680},
        {0x2000,0x200a},{0x2028,0x2029},{0x202f,0x202f},{0x205f,0x205f},{0x3000,0x3000}}
    if !reflect.DeepEqual(out,want){return fail()}
    return out,nil
}

// internal/bytealg includes selected assembly and cannot be smuggled
// into the pure-Go stock startup inventory checker. Bind the exact
// current source-only canonical capsule owner, actual Go and assembly
// selected physical files and bodyless Go declaration separately. The
// kernel implements only the total public first-byte search operation;
// the foreign/source effect disposition remains the final capsule's.
func typedIRByteLexicalBytealg(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    targetOwner *types.Package,pins map[string]typedIRByteLexicalSourcePin)(*types.Func,[]typedIRByteLexicalSourcePin,error){
    fail:=func()(*types.Func,[]typedIRByteLexicalSourcePin,error){return nil,nil,fmt.Errorf("different actual selected native byte search source")}
    if s==nil||s.program==nil||s.profile==nil||s.program.dependencyCapsuleInput==nil||
        s.program.dependencyCapsuleInput.plan==nil||g==nil||targetOwner==nil||
        targetOwner.Path()!="internal/bytealg"||!targetOwner.Complete(){return fail()}
    plan:=s.program.dependencyCapsuleInput.plan
    owner:=plan.owners["internal/bytealg"]
    if owner==nil||owner.spec==nil||owner.plan!=plan||
        owner.spec.Role!="stock_inventory"||owner.spec.Provider!="implementation_private"||
        len(owner.spec.Supported)!=0||len(owner.supported)!=0||owner.Package==nil||
        owner.Package.Type!=targetOwner||owner.Export!=targetOwner{return fail()}
    if err:=typedIRByteLexicalOwnerInventory(plan,targetOwner,"internal/bytealg");err!=nil{return nil,nil,err}
    pkg,ok:=s.profile.packages["internal/bytealg"]
    if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!="internal/bytealg"||
        !typedIRBytesContainsOnce(pkg.GoFiles,"indexbyte_native.go")||
        !typedIRBytesContainsOnce(pkg.SFiles,"indexbyte_amd64.s"){return fail()}
    compiled,err:=typedIRStockInventoryNames(pkg.Dir,s.profile.compiledGoFiles["internal/bytealg"],true)
    if err!=nil{return nil,nil,err}
    if !typedIRBytesContainsOnce(compiled,"indexbyte_native.go"){return fail()}
    var goFile,assembly *typedIRDependencyCapsuleFile
    for _,file:=range owner.files{
        if file==nil{return fail()}
        switch file.name{
        case "indexbyte_native.go":if goFile!=nil{return fail()};goFile=file
        case "indexbyte_amd64.s":if assembly!=nil{return fail()};assembly=file
        }
    }
    if goFile==nil||assembly==nil||goFile.role!="go"||assembly.role!="assembly"||
        goFile.path!=filepath.Join(pkg.Dir,"indexbyte_native.go")||
        assembly.path!=filepath.Join(pkg.Dir,"indexbyte_amd64.s")||
        goFile.sha256!="3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331"||
        assembly.sha256!="362335dc6a582b92f6def9f118dbdbb492194862b322b94dcedde6d90717549f"||
        len(goFile.raw)!=438||len(assembly.raw)!=3213||
        fmt.Sprintf("%x",sha256.Sum256(goFile.raw))!=goFile.sha256||
        fmt.Sprintf("%x",sha256.Sum256(assembly.raw))!=assembly.sha256{return fail()}
    fs:=token.NewFileSet()
    parsed,err:=parser.ParseFile(fs,goFile.path,goFile.raw,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{return nil,nil,err}
    if parsed.Name==nil||parsed.Name.Name!="bytealg"{return fail()}
    importer:=typedIRStartupSourceImporter{}
    for _,dep:=range owner.imports{
        if dep==nil||!dep.Complete(){return fail()}
        importer[dep.Path()]=dep
    }
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{}}
    config:=types.Config{Importer:importer,Sizes:s.program.GoSizes,GoVersion:s.profile.GoVersion}
    checked,err:=config.Check(targetOwner.Path(),fs,[]*ast.File{parsed},info)
    if err!=nil{return nil,nil,err}
    if checked==nil||checked==targetOwner||checked.Path()!=targetOwner.Path()||!checked.Complete(){return fail()}
    var out []typedIRByteLexicalSourcePin
    var actual *types.Func
    for _,name:=range []string{"IndexByte","IndexByteString"}{
        a,_:=targetOwner.Scope().Lookup(name).(*types.Func)
        b,_:=checked.Scope().Lookup(name).(*types.Func)
        if a==nil||b==nil||a.Pkg()!=targetOwner||b.Pkg()!=checked||a.Origin()!=a||b.Origin()!=b||
            a.Parent()!=targetOwner.Scope()||b.Parent()!=checked.Scope(){return fail()}
        sig,_:=a.Type().(*types.Signature);sourceSig,_:=b.Type().(*types.Signature)
        first:=types.Type(types.Typ[types.String]);if name=="IndexByte"{first=types.NewSlice(types.Typ[types.Uint8])}
        if !irStdSignature(sig,false,[]types.Type{first,types.Typ[types.Uint8]},[]types.Type{types.Typ[types.Int]})||
            !types.Identical(sig,sourceSig){return fail()}
        var d *ast.FuncDecl
        for _,raw:=range parsed.Decls{
            if x,ok:=raw.(*ast.FuncDecl);ok&&info.Defs[x.Name]==b{
                if d!=nil{return fail()};d=x
            }
        }
        pin,ok:=pins["internal/bytealg\x00"+name]
        if !ok||d==nil||d.Body!=nil||pin.file!=goFile.name||pin.fileSHA!=goFile.sha256{return fail()}
        lo,hi:=fs.PositionFor(d.Pos(),false),fs.PositionFor(d.End(),false)
        if lo.Filename!=goFile.path||hi.Filename!=goFile.path||lo.Offset!=pin.start||hi.Offset!=pin.end||
            pin.start<0||pin.end>len(goFile.raw)||pin.end<=pin.start||
            fmt.Sprintf("%x",sha256.Sum256(goFile.raw[pin.start:pin.end]))!=pin.sha{return fail()}
        out=append(out,pin)
        if name=="IndexByteString"{actual=a}
    }
    if actual==nil{return fail()}
    return actual,out,nil
}

func proveTypedIRSelectedByteLexicalSource(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    operations map[*types.Func]typedIRByteLexicalOperation,extendedPath bool)(typedIRByteLexicalSourceProof,error){
    var proof typedIRByteLexicalSourceProof
    fail:=func(name string)(typedIRByteLexicalSourceProof,error){
        return typedIRByteLexicalSourceProof{},fmt.Errorf("unproved actual selected byte lexical source: %s",name)
    }
    if s==nil||g==nil||len(operations)==0{return fail("transaction")}
    known:=map[string]typedIRByteLexicalSourcePin{}
    for _,pin:=range typedIRByteLexicalKnownPins(){
        key:=pin.pkg+"\x00"+pin.name
        if known[key].name!=""{return fail("duplicate known source pin")}
        known[key]=pin
    }
    retained:=map[string]typedIRByteLexicalSourcePin{}
    keep:=func(pin typedIRByteLexicalSourcePin)error{
        key:=pin.pkg+"\x00"+pin.name
        if old:=retained[key];old.name!=""&&old!=pin{return fmt.Errorf("different actual byte lexical source receipt")}
        retained[key]=pin;return nil
    }
    sources:=map[string]*typedIRCheckedStockStartupSource{}
    get:=func(path string)(*typedIRCheckedStockStartupSource,error){
        if old:=sources[path];old!=nil{return old,nil}
        if err:=typedIRByteLexicalOwnerInventory(s.program.dependencyCapsuleInput.plan,g.owners[path],path);err!=nil{return nil,err}
        var source *typedIRCheckedStockStartupSource
        var err error
        if path=="strings"||path=="path/filepath"{source,err=typedIRSelectedStockOperationSource(s,g,path)
        }else{source,err=typedIRByteLexicalCheckedDependency(g,path)}
        if err!=nil{return nil,err}
        sources[path]=source;return source,nil
    }
    pinned:=func(source *typedIRCheckedStockStartupSource,name string)(ast.Node,types.Object,error){
        if source==nil||source.owner==nil{return nil,nil,fmt.Errorf("missing actual source member owner")}
        pin,ok:=known[source.owner.Path()+"\x00"+name]
        if !ok{return nil,nil,fmt.Errorf("missing independently observed actual lexical region: %s",name)}
        node,obj,err:=typedIRByteLexicalSourceMember(source,name,pin.start);if err!=nil{return nil,nil,err}
        if err=typedIRByteLexicalCheckRegion(source,node,pin);err!=nil{return nil,nil,err}
        if err=keep(pin);err!=nil{return nil,nil,err}
        return node,obj,nil
    }
    pinSet:=func(source *typedIRCheckedStockStartupSource,names ...string)(map[string]ast.Node,error){
        out:=map[string]ast.Node{}
        for _,name:=range names{n,_,err:=pinned(source,name);if err!=nil{return nil,err};out[name]=n}
        return out,nil
    }
    private:=func(source *typedIRCheckedStockStartupSource,node ast.Node,name string,files map[string]string)error{
        if source==nil||source.fs==nil||node==nil{return fmt.Errorf("missing actual private byte lexical source")}
        file:=filepath.Base(source.fs.PositionFor(node.Pos(),false).Filename)
        digest:=files[file]
        if digest==""{return fmt.Errorf("different actual pinned file for private byte lexical source: %s",name)}
        pin,err:=typedIRByteLexicalActualPrivatePin(source,node,name,file,digest);if err!=nil{return err}
        return keep(pin)
    }
    str,truth,integer,byteType,runeType:=types.Typ[types.String],types.Typ[types.Bool],types.Typ[types.Int],types.Typ[types.Uint8],types.Typ[types.Int32]
    // Iterate the static operation ordering rather than source manifest
    // order or Go map iteration; selected actual member identity is exact.
    // Independent operation source checks share only already checked
    // source handles and exact verified physical pins. A failed operation
    // never grants anything: batch actionable source-only diagnostics and
    // return an empty proof if any selected operation refuses.
    var operationFailures []string
    for _,op:=range typedIRByteLexicalOperationsForScope(extendedPath){
        var origin *types.Func
        for fn,selected:=range operations{if selected.role==op.role{
            if origin!=nil||!reflect.DeepEqual(selected,op){return fail("member selection")}
            origin=fn
        }}
        if origin==nil{continue}
        _,operationErr:=func()(typedIRByteLexicalSourceProof,error){
        source,err:=get(op.path);if err!=nil{return proof,err}
        var params []types.Type
        for _,kind:=range op.inputs{params=append(params,types.Typ[kind])}
        results:=[]types.Type{types.Typ[op.output]}
        actual,decl,err:=typedIRSelectedCapsuleFunction(source,origin.Pkg(),op.name,false,params,results);if err!=nil{return proof,err}
        node,_,err:=pinned(source,op.name);if err!=nil{return proof,err}
        if actual!=origin||node!=decl{return fail("canonical public declaration")}
        if op.path=="path/filepath"{
            lite,err:=get("internal/filepathlite");if err!=nil{return proof,err}
            if op.name!="Base"{
                if !extendedPath{return fail("unowned extended Linux path operation")}
                err:=proveTypedIRByteLexicalExtendedPathSource(source,lite,decl,op,pinned,keep,known)
                return proof,err
            }
            base,baseFn,err:=typedIRByteLexicalFunc(lite,"Base",[]types.Type{str},[]types.Type{str});if err!=nil{return proof,err}
            sep,sepFn,err:=typedIRByteLexicalFunc(lite,"IsPathSeparator",[]types.Type{byteType},[]types.Type{truth});if err!=nil{return proof,err}
            vl,vlFn,err:=typedIRByteLexicalFunc(lite,"volumeNameLen",[]types.Type{str},[]types.Type{integer});if err!=nil{return proof,err}
            volume,volumeFn,err:=typedIRByteLexicalFunc(lite,"VolumeName",[]types.Type{str},[]types.Type{str});if err!=nil{return proof,err}
            fromSlash,fromSlashFn,err:=typedIRByteLexicalFunc(lite,"FromSlash",[]types.Type{str},[]types.Type{str});if err!=nil{return proof,err}
            nodes,err:=pinSet(lite,"Base","IsPathSeparator","volumeNameLen","Separator","VolumeName","FromSlash");if err!=nil{return proof,err}
            canonical,_:=lite.owner.Scope().Lookup("Base").(*types.Func)
            failed:=[]string{}
            check:=func(name string,ok bool){if !ok{failed=append(failed,name)}}
            check("canonical-export",canonical!=nil)
            check("public-forward",canonical!=nil&&typedIRByteLexicalForward(source,decl,canonical))
            check("base-source-region",nodes["Base"]==base)
            check("separator-source-region",nodes["IsPathSeparator"]==sep)
            check("volume-length-source-region",nodes["volumeNameLen"]==vl)
            check("volume-name-source-region",nodes["VolumeName"]==volume)
            check("from-slash-source-region",nodes["FromSlash"]==fromSlash)
            check("canonical-base-abi",canonical!=nil&&types.Identical(canonical.Type(),baseFn.Type()))
            check("linux-separator",typedIRByteLexicalConst(lite,"Separator",47))
            check("base-source-observers",typedIRByteLexicalUses(lite,base.Body,sepFn,volumeFn,lite.checked.Scope().Lookup("Separator")))
            check("separator-source-observer",typedIRByteLexicalUses(lite,sep.Body,lite.checked.Scope().Lookup("Separator")))
            check("linux-volume-length-zero",typedIRByteLexicalUint(lite,typedIRStockErrorReturn(vl),0))
            check("volume-name-canonical-from-slash",typedIRByteLexicalVolumeName(lite,volume,volumeFn,vlFn,fromSlashFn))
            check("from-slash-linux-checked-identity",typedIRByteLexicalFromSlashLinux(lite,fromSlash,fromSlashFn))
            if len(failed)!=0{return fail("Linux basename/volume: "+strings.Join(failed,","))}
            return proof,nil
        }
        if op.name!="TrimSpace"{
            lite,err:=get("internal/stringslite");if err!=nil{return proof,err}
            implementation,fn,err:=typedIRByteLexicalFunc(lite,op.name,params,results);if err!=nil{return proof,err}
            n,_,err:=pinned(lite,op.name);if err!=nil{return proof,err}
            canonical,_:=lite.owner.Scope().Lookup(op.name).(*types.Func)
            if canonical==nil||!types.Identical(canonical.Type(),fn.Type())||n!=implementation||
                !typedIRByteLexicalForward(source,decl,canonical){return fail("stringslite delegate")}
            switch op.name{
            case "TrimPrefix","TrimSuffix":
                check:="HasPrefix";if op.name=="TrimSuffix"{check="HasSuffix"}
                d,dep,err:=typedIRByteLexicalFunc(lite,check,[]types.Type{str,str},[]types.Type{truth});if err!=nil{return proof,err}
                p,_,err:=pinned(lite,check);if err!=nil{return proof,err}
                if p!=d||!typedIRByteLexicalUses(lite,implementation.Body,dep){return fail("trim membership delegate")}
            case "IndexByte":
                target:=g.owners["internal/bytealg"]
                actual,pins,err:=typedIRByteLexicalBytealg(s,g,target,known);if err!=nil{return proof,err}
                if !typedIRByteLexicalForward(lite,implementation,actual){return fail("native first-byte delegate")}
                for _,pin:=range pins{if err=keep(pin);err!=nil{return proof,err}}
            }
            return proof,nil
        }
        // Actual source-pinned ASCII and Unicode trim paths, including
        // both forward and backward malformed UTF-8 decoder edges.
        sn,err:=pinSet(source,"asciiSpace","TrimFunc","TrimLeftFunc","TrimRightFunc","indexFunc","lastIndexFunc");if err!=nil{return proof,err}
        u,err:=get("unicode");if err!=nil{return proof,err}
        utf,err:=get("unicode/utf8");if err!=nil{return proof,err}
        un,err:=pinSet(u,"IsSpace","MaxLatin1","linearMax","is16","is32","isExcludingLatin","_White_Space","White_Space");if err!=nil{return proof,err}
        fn,_,err:=typedIRByteLexicalFunc(u,"IsSpace",[]types.Type{runeType},[]types.Type{truth});if err!=nil{return proof,err}
        if un["IsSpace"]!=fn{return fail("Unicode IsSpace declaration")}
        tn,err:=pinSet(utf,"RuneError","RuneSelf","UTFMax","xx","as","s1","s2","s3","s4","s5","s6","s7","first","acceptRanges","DecodeRuneInString","DecodeLastRuneInString");if err!=nil{return proof,err}
        decode,decodeFn,err:=typedIRByteLexicalFunc(utf,"DecodeRuneInString",[]types.Type{str},[]types.Type{runeType,integer});if err!=nil{return proof,err}
        last,lastFn,err:=typedIRByteLexicalFunc(utf,"DecodeLastRuneInString",[]types.Type{str},[]types.Type{runeType,integer});if err!=nil{return proof,err}
        slow,slowFn,err:=typedIRByteLexicalFunc(utf,"decodeRuneInStringSlow",[]types.Type{str},[]types.Type{runeType,integer});if err!=nil{return proof,err}
        start,startFn,err:=typedIRByteLexicalFunc(utf,"RuneStart",[]types.Type{byteType},[]types.Type{truth});if err!=nil{return proof,err}
        acceptNode,acceptObj,err:=typedIRByteLexicalSourceMember(utf,"acceptRange",-1);if err!=nil{return proof,err}
        acceptType,_:=acceptObj.(*types.TypeName)
        if acceptType==nil||acceptType.IsAlias(){return fail("UTF-8 accept range type")}
        shape,_:=acceptType.Type().Underlying().(*types.Struct)
        if shape==nil||shape.NumFields()!=2{return fail("UTF-8 accept range shape")}
        for j,name:=range []string{"lo","hi"}{
            if shape.Field(j).Name()!=name||!types.Identical(shape.Field(j).Type(),byteType){return fail("UTF-8 accept range field")}
        }
        acceptVar,_:=utf.checked.Scope().Lookup("acceptRanges").(*types.Var)
        if acceptVar==nil{return fail("UTF-8 accept range table")}
        acceptArray,_:=acceptVar.Type().Underlying().(*types.Array)
        if acceptArray==nil||!types.Identical(acceptArray.Elem(),acceptType.Type())||acceptArray.Len()!=16{return fail("UTF-8 accept range table type")}
        canonicalSpace,_:=u.owner.Scope().Lookup("IsSpace").(*types.Func)
        canonicalDecode,_:=utf.owner.Scope().Lookup("DecodeRuneInString").(*types.Func)
        canonicalLast,_:=utf.owner.Scope().Lookup("DecodeLastRuneInString").(*types.Func)
        failed:=[]string{}
        check:=func(name string,ok bool){if !ok{failed=append(failed,name)}}
        check("decode-source-regions",tn["DecodeRuneInString"]==decode&&tn["DecodeLastRuneInString"]==last)
        check("unicode-is-space-abi",canonicalSpace!=nil&&types.Identical(canonicalSpace.Type(),u.checked.Scope().Lookup("IsSpace").Type()))
        check("utf8-forward-abi",canonicalDecode!=nil&&types.Identical(canonicalDecode.Type(),decodeFn.Type()))
        check("utf8-backward-abi",canonicalLast!=nil&&types.Identical(canonicalLast.Type(),lastFn.Type()))
        check("utf8-rune-error",typedIRByteLexicalConst(utf,"RuneError",0xfffd))
        check("utf8-rune-self",typedIRByteLexicalConst(utf,"RuneSelf",128))
        check("utf8-max",typedIRByteLexicalConst(utf,"UTFMax",4))
        check("trim-space-source-observers",typedIRByteLexicalUses(source,decl.Body,canonicalSpace,utf.owner.Scope().Lookup("RuneSelf"),
                source.checked.Scope().Lookup("asciiSpace"),source.checked.Scope().Lookup("TrimFunc"),source.checked.Scope().Lookup("TrimRightFunc")))
        check("trim-func-delegates",typedIRByteLexicalUses(source,sn["TrimFunc"],source.checked.Scope().Lookup("TrimLeftFunc"),source.checked.Scope().Lookup("TrimRightFunc")))
        check("trim-left-delegate",typedIRByteLexicalUses(source,sn["TrimLeftFunc"],source.checked.Scope().Lookup("indexFunc")))
        check("trim-right-delegates",typedIRByteLexicalUses(source,sn["TrimRightFunc"],source.checked.Scope().Lookup("lastIndexFunc"),canonicalDecode))
        check("last-index-delegate",typedIRByteLexicalUses(source,sn["lastIndexFunc"],canonicalLast))
        check("unicode-space-delegate",typedIRByteLexicalUses(u,un["IsSpace"],u.checked.Scope().Lookup("isExcludingLatin")))
        check("unicode-range-delegates",typedIRByteLexicalUses(u,un["isExcludingLatin"],u.checked.Scope().Lookup("is16"),u.checked.Scope().Lookup("is32")))
        check("utf8-forward-slow-delegate",typedIRByteLexicalUses(utf,decode.Body,slowFn))
        check("utf8-backward-delegates",typedIRByteLexicalUses(utf,last.Body,startFn,decodeFn))
        check("utf8-private-table-no-writes",typedIRByteLexicalNoRootWrites(utf,utf.checked.Scope().Lookup("first"),acceptVar))
        check("utf8-rune-start-source",typedIRByteLexicalRuneStart(utf,start,startFn))
        check("utf8-slow-decoder-source",typedIRByteLexicalSlowDecoder(utf,slow,slowFn))
        if len(failed)!=0{return fail("actual typed private Unicode/UTF-8 delegate: "+strings.Join(failed,","))}
        for _,row:=range []struct{name string;node ast.Node}{
            {"decodeRuneInStringSlow",slow},{"RuneStart",start},{"acceptRange",acceptNode},
        }{
            if err=private(utf,row.node,row.name,map[string]string{
                "utf8.go":"3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
            });err!=nil{return proof,err}
        }
        proof.spaces,err=typedIRByteLexicalWhitespace(u,source,fn,un["_White_Space"],un["White_Space"],sn["asciiSpace"]);if err!=nil{return proof,err}
        return proof,nil
        }()
        if operationErr!=nil{operationFailures=append(operationFailures,op.role+": "+operationErr.Error())}
    }
    if len(operationFailures)!=0{return fail(strings.Join(operationFailures,"; "))}
    for _,pin:=range retained{proof.pins=append(proof.pins,pin)}
    sort.Slice(proof.pins,func(i,j int)bool{
        a,b:=proof.pins[i],proof.pins[j]
        if a.pkg!=b.pkg{return a.pkg<b.pkg}
        if a.file!=b.file{return a.file<b.file}
        if a.start!=b.start{return a.start<b.start}
        return a.name<b.name
    })
    if len(proof.pins)==0{return fail("empty physical source receipt")}
    return proof,nil
}

func prepareTypedIRSelectedByteLexicalCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    filepathOwner,stringsOwner *types.Package)(*typedIRSelectedByteLexicalCalls,error){
    if s==nil||s.program==nil||s.owner==nil||!s.matches(s.program,s.owner)||s.owner.inventoryPending||
        s.program.dependencyCapsuleInput==nil||s.program.dependencyCapsuleInput.plan==nil||
        s.profile==nil||s.profile.GoVersion!="go1.26.3"||s.profile.GoOS!="linux"||s.profile.GoArch!="amd64"||
        g==nil||g.program!=s.program||g.planner!=s.owner||g.profile!=s.profile||
        filepathOwner==nil&&stringsOwner==nil{
        return nil,fmt.Errorf("missing actual selected byte lexical transaction")
    }
    plan:=s.program.dependencyCapsuleInput.plan
    extendedPath:=plan.selectedLexicalExtendedPath()
    extendedRuntime:=plan.selectedLexicalExtendedPathRuntime()
    pathRole:="stock_filepath_base_checked"
    if extendedPath{
        if !plan.localV5()||extendedRuntime!=(len(plan.manifest.ProviderObservers)!=0)||filepathOwner==nil||stringsOwner==nil{
            return nil,fmt.Errorf("different explicit extended Linux filepath source/runtime scope")
        }
        pathRole=typedIRByteLexicalExtendedPathRole
        if extendedRuntime{
            pathRole=typedIRByteLexicalExtendedPathRuntimeRole
            if typedIRManualDigest(typedIRByteLexicalRust)!=typedIRByteLexicalExtendedPathRuntimeKernelSHA{
                return nil,fmt.Errorf("different independently qualified extended Linux filepath runtime kernel")
            }
        }
    }
    ops:=typedIRByteLexicalOperationsForScope(extendedPath)
    pathOps,err:=typedIRByteLexicalOwnerMembers(plan,filepathOwner,"path/filepath",pathRole,ops);if err!=nil{return nil,err}
    stringOps,err:=typedIRByteLexicalOwnerMembers(plan,stringsOwner,"strings","stock_strings_byte_lexical",ops);if err!=nil{return nil,err}
    r:=&typedIRSelectedByteLexicalCalls{stock:s,graph:g,filepathOwner:filepathOwner,stringsOwner:stringsOwner,extendedPath:extendedPath,extendedRuntime:extendedRuntime,
        operations:map[*types.Func]typedIRByteLexicalOperation{}}
    selected:=map[string]typedIRByteLexicalOperation{}
    for _,group:=range []map[*types.Func]typedIRByteLexicalOperation{pathOps,stringOps}{for fn,op:=range group{
        if r.operations[fn].name!=""||selected[op.role].name!=""{return nil,fmt.Errorf("duplicate actual selected byte lexical operation")}
        r.operations[fn]=op;selected[op.role]=op
    }}
    if len(selected)==0||extendedPath&&(len(pathOps)!=3||len(stringOps)!=6||len(selected)!=9){
        return nil,fmt.Errorf("different exact selected byte lexical operation set")
    }
    // Direct selected owners, their physical source declarations, and
    // every needed private delegate/property source are checked by the
    // original source proof before retaining any operation site.
    r.source,err=proveTypedIRSelectedByteLexicalSource(s,g,r.operations,r.extendedPath);if err!=nil{return nil,err}
    counts:=map[*types.Func]int{}
    // Collect actual rejected canonical lexical package crossings
    // with their exact lowered source coordinates, without admitting
    // an operation, ignoring a metadata use, or synthesizing a grant.
    var unrepresented []string
    var firstUnrepresented IRSpan
    for _,fn:=range s.program.Functions{
        if fn==nil{return nil,fmt.Errorf("missing actual selected byte lexical caller")}
        for _,block:=range fn.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(s.program.Symbols){continue}
            obj:=s.program.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()==nil||obj.Pkg()!=filepathOwner&&obj.Pkg()!=stringsOwner{continue}
            origin,_:=obj.(*types.Func)
            op,ok:=r.operations[origin]
            if !ok||origin==nil{
                if len(unrepresented)==0{firstUnrepresented=i.Span}
                symbol:=s.program.Symbols[i.Symbol]
                direct:="not_direct_function_call"
                if origin!=nil&&i.Op==IRCall{
                    witness,sourceErr:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,fn,block.ID,index,origin)
                    if sourceErr==nil&&witness!=nil&&witness.origin==origin&&witness.caller==fn{
                        direct="checked_canonical_direct_source_call"
                    }else{direct="unproved_direct_source_call"}
                }
                file:=""
                if i.Span.File!=0&&int(i.Span.File)<len(s.program.Files){file=s.program.Files[i.Span.File].Path}
                unrepresented=append(unrepresented,fmt.Sprintf("%s.%s object=%T symbol_kind=%d ir_op=%d symbol=%d function=%d instance=%d block=%d index=%d source=%s:%d:%d %s",
                    obj.Pkg().Path(),obj.Name(),obj,symbol.Kind,i.Op,i.Symbol,fn.Symbol,fn.Instance,block.ID,index,file,i.Span.Start,i.Span.End,direct))
                continue
            }
            call,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,fn,block.ID,index,origin);if err!=nil{return nil,err}
            edge,err:=typedIRSelectedStockPhysicalImport(g,call.source,i.Span.File,origin.Pkg(),call.expression.Fun);if err!=nil{return nil,err}
            if err=s.checkExternalInstance(i);err!=nil{return nil,err}
            r.sites=append(r.sites,typedIRByteLexicalSite{call,edge,op});counts[origin]++
        }}
    }
    if len(unrepresented)!=0{return nil,irUnsupported(firstUnrepresented,"unrepresented actual selected byte lexical dependency operation: "+strings.Join(unrepresented,"; "))}
    for fn:=range r.operations{
        if counts[fn]==0{return nil,fmt.Errorf("selected byte lexical member has no actual retained physical call: %s",fn.FullName())}
    }
    return r,nil
}

func(r *typedIRSelectedByteLexicalCalls) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||r.stock!=s||!s.matches(s.program,s.owner){
        return fmt.Errorf("different final selected byte lexical transaction")
    }
    fresh,err:=prepareTypedIRSelectedByteLexicalCalls(s,r.graph,r.filepathOwner,r.stringsOwner);if err!=nil{return err}
    fail:=func()error{return fmt.Errorf("different final actual selected byte lexical receipt")}
    if fresh.extendedPath!=r.extendedPath||fresh.extendedRuntime!=r.extendedRuntime||!reflect.DeepEqual(fresh.operations,r.operations)||!reflect.DeepEqual(fresh.source,r.source)||
        len(fresh.sites)!=len(r.sites){return fail()}
    for j,a:=range r.sites{
        b:=fresh.sites[j]
        if !a.site.same(b.site)||a.importSite!=b.importSite||!reflect.DeepEqual(a.operation,b.operation){return fail()}
    }
    return nil
}

func(r *typedIRSelectedByteLexicalCalls) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||add==nil{return fmt.Errorf("missing actual selected byte lexical site writer")}
    if err:=r.revalidate(r.stock);err!=nil{return err}
    for _,row:=range r.sites{
        a:=row.site
        if err:=add(a.caller,a.block,a.index,a.expression,row.operation.role);err!=nil{return err}
    }
    return nil
}

func typedIRByteLexicalRustType(kind types.BasicKind)string{
    switch kind{
    case types.String:return "Vec<u8>"
    case types.Uint8:return "u8"
    case types.Int:return "i64"
    case types.Bool:return "bool"
    }
    return ""
}

// The final source/observer/effect binder and linked startup projection
// must already have completed on this exact transaction. A nonempty
// manifest alone is not authority, and the older measured source-only
// role can never use the independently qualified kernel to emit Rust.
func(r *typedIRSelectedByteLexicalCalls) extendedRuntimeReady()bool{
    if r==nil||!r.extendedPath||!r.extendedRuntime||r.stock==nil||r.stock.program==nil||
        typedIRManualDigest(typedIRByteLexicalRust)!=typedIRByteLexicalExtendedPathRuntimeKernelSHA{return false}
    p:=r.stock.program
    prepared:=p.dependencyCapsuleProgram
    if prepared==nil||prepared.program!=p||prepared.lexical!=r||prepared.input==nil||
        prepared.input!=p.dependencyCapsuleInput||prepared.input.plan==nil||
        prepared.planner!=r.stock.owner||prepared.stockGraph!=r.graph||
        prepared.final==nil||prepared.projection==nil{return false}
    plan,final:=prepared.input.plan,prepared.final
    if !plan.selectedLexicalExtendedPathRuntime()||final.plan!=plan||final.prepared!=prepared||
        final.graph==nil||prepared.projection.graphSHA!=final.graph.receiptSHA||
        final.lexicalScope==nil||!final.lexicalScope.matches(plan,prepared)||
        final.lexicalSource==nil||final.parseUintSource==nil||
        len(final.observers)==0||len(final.observers)!=len(plan.manifest.ProviderObservers)||
        !typedIRManualCanonicalDigest(final.observerSHA)||!typedIRManualCanonicalDigest(final.scopeSHA)||
        !typedIRManualCanonicalDigest(final.lexicalSourceSHA)||!typedIRManualCanonicalDigest(final.parseUintSourceSHA)||
        !typedIRManualCanonicalDigest(final.guardedResourceWrapSHA)||!typedIRManualCanonicalDigest(final.localOwnedTypesSHA)||
        !typedIRManualCanonicalDigest(final.boundedSpreadAppendSHA)||!typedIRManualCanonicalDigest(final.copyOutSHA){return false}
    return true
}

func(r *typedIRSelectedByteLexicalCalls) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if r==nil||e.p==nil||e.fn==nil||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
    obj:=e.p.Symbols[i.Symbol].Object
    if obj==nil||obj.Pkg()==nil||obj.Pkg()!=r.filepathOwner&&obj.Pkg()!=r.stringsOwner{return "",false,nil}
    fail:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"unproved actual selected byte lexical operation")}
    if r.extendedPath&&!r.extendedRuntime{return "",true,irUnsupported(i.Span,"explicit extended Linux filepath source-only preflight cannot emit Rust")}
    if r.extendedRuntime&&!r.extendedRuntimeReady(){return fail()}
    if e.p!=r.stock.program||e.interfaces!=r.stock.owner||i.Op!=IRCall{return fail()}
    // The enclosing final transaction revalidates the complete source
    // receipt and assets. Rebind this exact physical call rather than
    // repeatedly rebuilding all unrelated source checkers per call.
    var found *typedIRByteLexicalSite
    for j:=range r.sites{
        row:=&r.sites[j]
        if row.site.caller==e.fn&&reflect.DeepEqual(row.site.instruction,i){
            if found!=nil{return fail()};found=row
        }
    }
    if found==nil||found.site.origin!=obj||len(i.Inputs)!=len(found.operation.inputs)||
        len(found.site.params)!=len(i.Inputs)||len(found.site.results)!=1{return fail()}
    current,err:=typedIRCheckedDirectDependencyFunctionCall(r.stock.bindings,e.fn,found.site.block,found.site.index,found.site.origin);if err!=nil{return "",true,err}
    if !current.same(found.site){return fail()}
    edge,err:=typedIRSelectedStockPhysicalImport(r.graph,current.source,i.Span.File,current.origin.Pkg(),current.expression.Fun);if err!=nil{return "",true,err}
    if edge!=found.importSite{return fail()}
    if err=r.stock.checkExternalInstance(i);err!=nil{return "",true,err}
    var args []string
    for j,kind:=range found.operation.inputs{
        ty,err:=e.rustType(found.site.params[j]);if err!=nil{return "",true,err}
        if ty!=typedIRByteLexicalRustType(kind){return fail()}
        value:=e.value(i.Inputs[j])
        if kind==types.String{value="&("+value+")"}
        args=append(args,value)
    }
    out,err:=e.rustType(found.site.results[0]);if err!=nil{return "",true,err}
    if out!=typedIRByteLexicalRustType(found.operation.output){return fail()}
    if found.operation.kernel=="trim_space"{
        if len(r.source.spaces)==0{return fail()}
        args=append(args,"crate::go_native_byte_lexical::GO_SPACE_RANGES")
    }
    expr:="crate::go_native_byte_lexical::"+found.operation.kernel+"("+strings.Join(args,", ")+")"
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    if len(i.Results)!=1{return fail()}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}

func(r *typedIRSelectedByteLexicalCalls) assets()(map[string][]byte,error){
    if r==nil||len(typedIRByteLexicalRust)==0{return nil,fmt.Errorf("missing actual selected byte lexical kernel")}
    if r.extendedPath&&!r.extendedRuntime{return nil,fmt.Errorf("explicit extended Linux filepath source-only preflight has no Rust asset authority")}
    if r.extendedRuntime&&!r.extendedRuntimeReady(){return nil,fmt.Errorf("extended Linux filepath runtime lacks complete final source/effect/observer authority")}
    if err:=r.revalidate(r.stock);err!=nil{return nil,err}
    raw:=append([]byte(nil),typedIRByteLexicalRust...)
    if len(r.source.spaces)!=0{
        var table strings.Builder
        table.WriteString("\n// Exact selected Go Unicode whitespace property.\n")
        table.WriteString("pub(crate) const GO_SPACE_RANGES: &[(u32, u32)] = &[\n")
        for _,pair:=range r.source.spaces{fmt.Fprintf(&table,"    (0x%x, 0x%x),\n",pair[0],pair[1])}
        table.WriteString("];\n")
        raw=append(raw,[]byte(table.String())...)
    }
    return map[string][]byte{"go_native_byte_lexical.rs":raw},nil
}

// Exact source receipt is independent of source effect/observer grants.
// Dynamic private regions below were not in H's earlier bounded excerpt;
// the normal actual checked source transaction obtains them from the
// pinned complete physical file. The final independent review can
// distinguish those actual rows from prior known region pins.
type typedIRByteLexicalSourceRegionReceipt struct {
    Package string `json:"package"`
    File string `json:"file"`
    Name string `json:"name"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
    FileSHA256 string `json:"file_sha256"`
    PriorObserved bool `json:"prior_observed"`
}

type typedIRByteLexicalSiteRegionReceipt struct {
    Package string `json:"package"`
    File string `json:"file"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
    FileSHA256 string `json:"file_sha256"`
}
type typedIRByteLexicalSiteReceipt struct {
    Role string `json:"role"`
    CallerPackage string `json:"caller_package"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Region typedIRByteLexicalSiteRegionReceipt `json:"region"`
}
type typedIRByteLexicalSourceReceipt struct {
    Schema string `json:"schema"`
    Operations []string `json:"operations"`
    Regions []typedIRByteLexicalSourceRegionReceipt `json:"regions"`
    SpaceRanges [][2]uint32 `json:"space_ranges,omitempty"`
    Sites []typedIRByteLexicalSiteReceipt `json:"sites,omitempty"` // expanded source-only profile, old receipt unchanged
}

func(r *typedIRSelectedByteLexicalCalls) sourceReceipt()(typedIRByteLexicalSourceReceipt,error){
    if r==nil{return typedIRByteLexicalSourceReceipt{},fmt.Errorf("missing actual selected byte lexical source receipt")}
    if err:=r.revalidate(r.stock);err!=nil{return typedIRByteLexicalSourceReceipt{},err}
    out:=typedIRByteLexicalSourceReceipt{Schema:"go2rust-selected-byte-lexical-source/v1",
        SpaceRanges:append([][2]uint32(nil),r.source.spaces...)}
    for _,op:=range r.operations{out.Operations=append(out.Operations,op.role)}
    sort.Strings(out.Operations)
    known:=map[typedIRByteLexicalSourcePin]bool{}
    for _,pin:=range typedIRByteLexicalKnownPins(){known[pin]=true}
    for _,pin:=range r.source.pins{
        out.Regions=append(out.Regions,typedIRByteLexicalSourceRegionReceipt{
            Package:pin.pkg,File:pin.file,Name:pin.name,Start:pin.start,End:pin.end,
            SHA256:pin.sha,FileSHA256:pin.fileSHA,PriorObserved:known[pin],
        })
    }
    if r.extendedPath{
        // Every actual selected direct operation is already independently
        // revalidated above. Retain each original source/IR call, including
        // the sampled nested FromSlash and Dir, rather than granting a
        // provider from declared operation names or only the outer Base.
        for _,row:=range r.sites{
            a:=row.site
            if a==nil||a.caller==nil||a.source==nil||a.source.Type==nil||a.expression==nil{
                return typedIRByteLexicalSourceReceipt{},fmt.Errorf("missing actual extended lexical site source")
            }
            file,span,sha,err:=typedIRSelectedSourceUseRegion(r.stock.program,a.source,a.expression)
            if err!=nil{return typedIRByteLexicalSourceReceipt{},err}
            out.Sites=append(out.Sites,typedIRByteLexicalSiteReceipt{
                Role:row.operation.role,CallerPackage:a.source.Type.Path(),Function:a.caller.Symbol,
                Instance:a.caller.Instance,Block:a.block,Index:a.index,
                Region:typedIRByteLexicalSiteRegionReceipt{
                    Package:a.source.Type.Path(),File:file.Path,Start:span.Start,End:span.End,SHA256:sha,FileSHA256:typedIRManualDigest(file.Source),
                },
            })
        }
        if len(out.Sites)==0{return typedIRByteLexicalSourceReceipt{},fmt.Errorf("missing actual extended lexical source site census")}
    }
    return out,nil
}
