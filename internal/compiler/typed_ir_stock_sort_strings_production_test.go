package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRSortStringsNeutralSource=`package main

import "sort"

type Labels []string

func sample(s []string) {
 for _, x := range s {
  if len(x) == 0 {
   println(0, -1, -1)
   continue
  }
  println(len(x), int(x[0]), int(x[len(x)-1]))
 }
}

func main() {
 base := []string{"left", "\xff", "\x00z", "", "a", "a\x00", "\x80", "right"}
 view := base[1:7]
 alias := base[1:7]
 sort.Strings(view)
 println(base[0], base[7], len(alias))
 sample(alias)

 labels := Labels{"b", "\xff", "\x00", "b"}
 other := labels
 sort.Strings(labels)
 sample(other)

 var absent []string
 empty := []string{}
 sort.Strings(absent)
 sort.Strings(nil)
 sort.Strings(empty)
 println(absent == nil, empty == nil, len(absent), len(empty))
}
`
const typedIRSortStringsMixedSource=`package main

import "sort"

func main() {
 ints := []int{77, 5, -2, 5, 88}
 strings := []string{"outside", "\xff", "aa", "a", "outside"}
 iv := ints[1:4]
 sv := strings[1:4]
 ia := ints
 sa := strings
 sort.Ints(iv)
 sort.Strings(sv)
 println(ia[0], ia[1], ia[2], ia[3], ia[4])
 println(sa[0], sa[1], sa[2], len(sa[3]), int(sa[3][0]), sa[4])
}
`

func typedIRSortStringsRequiredProfile(t *testing.T){
    t.Helper()
    t.Setenv("CGO_ENABLED","0")
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
    typedIRMathPureTestProfile(t)
}
// The fast Go-only workflow must not make Rust an implicit prerequisite.
// The pinned Core profile requires the actual toolchain and both layouts.
func typedIRSortStringsLinkedProfile(t *testing.T){
    t.Helper()
    required:=os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"
    unsupported:=func(detail string){
        if required{t.Fatalf("required ordered sort linked profile: %s",detail)}
        t.Skipf("optional ordered sort linked profile: %s",detail)
    }
    rustup,err:=exec.LookPath("rustup")
    if err!=nil{unsupported("rustup unavailable");return}
    t.Setenv("RUSTUP_AUTO_INSTALL","0")
    raw,err:=exec.Command(rustup,"toolchain","list").CombinedOutput()
    if err!=nil{unsupported("installed Rust toolchain list unavailable");return}
    pinned:=false
    for _,line:=range strings.Split(string(raw),"\n"){
        words:=strings.Fields(line)
        if len(words)>0&&words[0]=="1.93.1-x86_64-unknown-linux-gnu"{pinned=true}
    }
    if !pinned{unsupported("pinned Rust 1.93.1 Linux/amd64 unavailable");return}
}
func TestTypedIRStockSortStringsOrdinaryProductionParity(t *testing.T){
    for _,c:=range []struct{name,source,stderr string; sites int}{
        {"strings-only",typedIRSortStringsNeutralSource,"left right 6\n0 -1 -1\n2 0 122\n1 97 97\n2 97 0\n1 128 128\n1 255 255\n1 0 0\n1 98 98\n1 98 98\n1 255 255\ntrue false 0 0\n",5},
        {"mixed",typedIRSortStringsMixedSource,"77 -2 5 5 88\noutside a aa 1 255 outside\n",2},
    }{t.Run(c.name,func(t *testing.T){
        typedIRSortStringsRequiredProfile(t)
        typedIRSortStringsLinkedProfile(t)
        for _,readable:=range []bool{false,true}{
            layout:="default"
            wrapper:="src/ir_pkg_1_g_main.rs"
            if readable{layout="readable";wrapper="src/stock_sort_strings.rs"}
            t.Run(layout,func(t *testing.T){
                module:="example.test/stock-sort-strings"
                factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
                    root,err:=filepath.EvalSymlinks(t.TempDir())
                    if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordered sort fixture",root,err)}
                    inputs:=map[string][]byte{
                        filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n"),
                        filepath.Join(root,"main.go"):[]byte(c.source),
                    }
                    for path,raw:=range inputs{if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
                    linked:=[]string{"src/go/main.rs","src/go_callable.rs","src/go_exit.rs","src/go_fmt_scalar.rs",
                        "src/go_interface.rs","src/go_interface_std.rs","src/go_iter_startup.rs","src/go_map.rs",
                        "src/go_memory.rs","src/go_memory_types.rs","src/go_string_range.rs","src/main.rs",
                        "src/typed_ir_runtime.rs",wrapper}
                    return typedIRNumericParityArchiveFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:linked,
                        verifyEmission:func(t *testing.T,generated string){
                            raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
                            var m struct{Schema,Backend string;Files []Entry}
                            if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1{t.Fatal("different actual ordered sort source manifest",err)}
                            row:=m.Files[0]
                            if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!=module||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(c.source)){t.Fatal("different actual ordered sort source counterpart",row)}
                            code,err:=os.ReadFile(filepath.Join(generated,row.Rust))
                            if err!=nil||strings.Count(string(code),"_g_scalar_sort_values.sort_unstable()")!=c.sites||
                                strings.Count(string(code),"_g_scalar_sort_view.set(_g_scalar_sort_i, _g_scalar_sort_value)")!=c.sites{t.Fatal("different actual ordered sort sampled writeback count",err)}
                            expected:=map[string]bool{}
                            for _,name:=range linked{expected[name]=true}
                            seen:=map[string]bool{}
                            err=filepath.WalkDir(filepath.Join(generated,"src"),func(path string,entry os.DirEntry,err error)error{
                                if err!=nil{return err}
                                if entry.IsDir(){return nil}
                                if !entry.Type().IsRegular(){t.Fatalf("nonregular generated ordered sort source %s",path)}
                                rel,e:=filepath.Rel(generated,path);if e!=nil{return e}
                                rel=filepath.ToSlash(rel)
                                if strings.HasSuffix(rel,".rs"){
                                    if !expected[rel]||seen[rel]{t.Fatalf("different actual ordered sort Rust source %s",rel)}
                                    seen[rel]=true
                                }
                                return nil
                            })
                            if err!=nil||len(seen)!=len(expected){t.Fatal("incomplete actual ordered sort Rust source roster",err,seen)}
                        }}
                }
                if readable{typedIRNumericProductionParityCheckedReadableFixtureMode(t,strings.Count(c.stderr,"\n"),"",&c.stderr,factory)}else{
                    typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(c.stderr,"\n"),"",&c.stderr,true,factory)
                }
            })
        }
    })}
}

// Current physical and checked source identity must be the same
// occurrence, not merely the same final []string argument descriptor.
func TestTypedIRStockSortStringsActualSourceAndPhysicalReceipt(t *testing.T){
    for _,c:=range []struct{name,source string;ints,strs int}{
        {"strings-only",strings.ReplaceAll(typedIRSortStringsNeutralSource,"alias","peer"),0,5},
        {"mixed",typedIRSortStringsMixedSource,1,1},
    }{t.Run(c.name,func(t *testing.T){
        typedIRSortStringsRequiredProfile(t)
        dir:=typedIRScalarBinarySearchFixture(t,c.source)
        p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
        b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
        if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
        inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
        planner,err:=inventory.finishWithDiagnostics(nil);if err!=nil{t.Fatal(err)}
        stock,err:=prepareTypedIRStock(planner,b);if err!=nil{t.Fatal(err)}
        q:=stock.sortInts
        if q==nil||q.origin==nil||q.origin.Pkg().Path()!="sort"||len(q.owners)!=1||len(q.receipts)!=6||
            stock.iterStartup==nil||stock.sorts==nil||stock.sorts.used(){t.Fatal("different exact shared ordered sort startup/source owner")}
        dep:=q.origin.Pkg();stringsOrigin,ok:=dep.Scope().Lookup("Strings").(*types.Func)
        if !ok||stringsOrigin==nil||stringsOrigin==q.origin{t.Fatal("missing independently canonical Strings")}
        if source:=p.SourcePackage(1);source==nil||source.Type==nil||!planner.standardUses[source.Type][dep]{
            t.Fatal("missing actual shared standard dependency use receipt")
        }
        counts:=map[types.BasicKind]int{}
        var view,empty,nilSite *typedIRCheckedExternalFunctionSite
        for f,sites:=range q.sites{for _,site:=range sites{
            current,err:=q.checkSite(f,site.block,site.index)
            if err!=nil||!site.same(current){t.Fatal("different actual ordered sort site",err)}
            origin,kind:=q.operation(site.origin)
            if origin==nil||kind!=types.Int&&kind!=types.String||
                kind==types.Int&&origin!=q.origin||kind==types.String&&origin!=stringsOrigin{
                t.Fatal("different exact actual sort callable")
            }
            counts[kind]++
            if id,ok:=ast.Unparen(site.expression.Args[0]).(*ast.Ident);ok{
                switch id.Name{case "view":view=site;case "empty":empty=site;case "nil":nilSite=site}
            }
        }}
        kinds:=1
        if c.ints>0{kinds++}
        if counts[types.Int]!=c.ints||counts[types.String]!=c.strs||len(counts)!=kinds{
            t.Fatal("different actual ordered site census",counts)}
        if err=q.revalidate(stock);err!=nil{t.Fatal("different final ordered sort source/physical receipt",err)}
        if c.name!="strings-only"{return}
        if view==nil||empty==nil||nilSite==nil||view.caller!=empty.caller||view.caller!=nilSite.caller{t.Fatal("missing actual distinct source samples and contextual nil")}
        check:=func(site *typedIRCheckedExternalFunctionSite)error{
            _,err:=q.checkSite(site.caller,site.block,site.index);return err
        }
        restore:=func(refusal error){
            t.Helper()
            if refusal==nil{t.Fatal("copied sort.Strings source or physical sample admitted")}
            if err=q.revalidate(stock);err!=nil{t.Fatal("restored ordered sort proof refused",err)}
        }
        f:=view.caller
        id,_:=ast.Unparen(view.expression.Args[0]).(*ast.Ident)
        originalVar,_:=view.source.Info.Uses[id].(*types.Var)
        if id==nil||originalVar==nil{t.Fatal("missing actual view lexical variable")}
        var aliasVar *types.Var
        for ident,obj:=range view.source.Info.Uses{
            if ident.Name=="peer"{if v,ok:=obj.(*types.Var);ok&&v!=nil{if aliasVar!=nil&&aliasVar!=v{t.Fatal("duplicate alias source owner")};aliasVar=v}}
        }
        if aliasVar==nil||aliasVar==originalVar||!types.Identical(aliasVar.Type(),originalVar.Type()){t.Fatal("missing actual alternate same-type variable")}
        var placeID IRPlaceID
        n:=0
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==view.instruction.Inputs[0]&&len(op.Places)==1{placeID=op.Places[0];n++}
        }}
        if n!=1||placeID==0||int(placeID)>=len(f.Places){t.Fatal("missing exact sampled view load")}
        place:=f.Places[placeID];aliasSlot:=b.locals[f.Instance][aliasVar]
        if aliasSlot==0||int(aliasSlot)>=len(p.Symbols)||aliasSlot==place.Symbol||p.Symbols[aliasSlot].Type!=place.Type{t.Fatal("missing actual alternate same-type physical symbol")}
        copied:=place;copied.Symbol=aliasSlot;f.Places[placeID]=copied;view.source.Info.Uses[id]=aliasVar
        // Both copied semantic ledgers agree, but neither is the live lexical view.
        refusal:=check(view);view.source.Info.Uses[id]=originalVar;f.Places[placeID]=place;restore(refusal)
        // Same-width lexical rename, checked use and physical slot all drift
        // together, preserving the original call pointer and instruction.
        // The newly checked site itself is valid, but not the prepared one.
        oldName:=id.Name
        if len(oldName)!=len(aliasVar.Name()){t.Fatal("different coordinated copied operand width")}
        id.Name=aliasVar.Name();view.source.Info.Uses[id]=aliasVar;f.Places[placeID]=copied
        fresh,freshErr:=q.checkSite(f,view.block,view.index)
        if freshErr!=nil||!view.same(fresh){t.Fatal("coordinated copied operand did not reach the original receipt boundary",freshErr)}
        refusal=q.revalidate(stock)
        id.Name=oldName;view.source.Info.Uses[id]=originalVar;f.Places[placeID]=place
        if refusal==nil||!strings.Contains(refusal.Error(),"original ordered sort operand binding"){t.Fatal("coordinated copied sort operand escaped original binding seal",refusal)}
        restore(refusal)
        t.Log("EXACT_STOCK_SORT_COORDINATED_OPERAND_ORIGINAL_BINDING_RESTORED")
        tv,known:=view.source.Info.Types[view.expression.Args[0]]
        if !known{t.Fatal("missing actual current checked view descriptor")}
        var nilSlice *types.Slice
        changed:=tv;changed.Type=nilSlice;view.source.Info.Types[view.expression.Args[0]]=changed
        refusal=check(view);view.source.Info.Types[view.expression.Args[0]]=tv;restore(refusal)
        physicalID:=f.Values[view.instruction.Inputs[0]].Type
        if physicalID==0||int(physicalID)>=len(p.Types){t.Fatal("missing actual physical slice type")}
        physical:=p.Types[physicalID].Go;p.Types[physicalID].Go=nilSlice
        refusal=check(view);p.Types[physicalID].Go=physical;restore(refusal)
        sel,_:=ast.Unparen(view.expression.Fun).(*ast.SelectorExpr)
        if sel==nil||sel.Sel.Name!="Strings"{t.Fatal("missing actual lexical selected function")}
        originalName:=sel.Sel.Name;sel.Sel.Name="StringX"
        refusal=check(view);sel.Sel.Name=originalName;restore(refusal)
        old:=f.Blocks[empty.block].Instrs[empty.index]
        changedOp:=typedIRMethodSiteCloneInstruction(old);changedOp.Inputs[0]=view.instruction.Inputs[0]
        f.Blocks[empty.block].Instrs[empty.index]=changedOp
        if err=verifyTypedIR(p);err!=nil{t.Fatal("invalid actual dominating copied descriptor control",err)}
        refusal=check(empty);f.Blocks[empty.block].Instrs[empty.index]=old;restore(refusal)
        nilID,_:=ast.Unparen(nilSite.expression.Args[0]).(*ast.Ident)
        if nilID==nil||nilSite.source.Info.Uses[nilID]!=types.Universe.Lookup("nil"){t.Fatal("missing actual contextual nil source")}
        nilSite.source.Info.Uses[nilID]=aliasVar
        refusal=check(nilSite);nilSite.source.Info.Uses[nilID]=types.Universe.Lookup("nil");restore(refusal)
        t.Log("EXACT_STOCK_SORT_STRINGS_COPIES_6_RESTORED")
    })}
}

func TestTypedIRStockSortStringsAdjacentSourceRefusals(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    for _,source:=range []string{
        "package main\nimport \"sort\"\nfunc main(){ f:=sort.Strings; f([]string{\"z\",\"a\"}) }\n",
        "package main\nimport \"sort\"\nfunc main(){ sort.Float64s([]float64{1,0}) }\n",
        "package main\nimport \"sort\"\nfunc main(){ println(sort.StringsAreSorted([]string{\"a\"})) }\n",
        "package main\nimport \"sort\"\nfunc main(){ sort.Strings([]string{\"z\",\"a\"}) }\n",
    }{
        dir:=typedIRScalarBinarySearchFixture(t,source)
        out:=filepath.Join(t.TempDir(),"generated")
        var recovered any
        func(){defer func(){recovered=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
        reject,ok:=recovered.(Reject)
        if !ok||reject.Code!="typed-ir-unsupported"||!strings.Contains(reject.Detail,"sort"){
            t.Fatalf("adjacent stock sort case not independently refused: %#v",recovered)}
        if _,err:=os.Stat(out);!os.IsNotExist(err){t.Fatal("adjacent refused sort generated output",err)}
    }
}
