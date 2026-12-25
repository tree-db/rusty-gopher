package compiler

// The ordinary resource physical receipt is a late transaction. Immutable
// hand/runtime/wrapper assets are staged before rendering; every exact
// actual projected instruction, body and root range is verified afterwards.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "reflect"
    "sort"
    "strings"
)

type typedIRManualOrdinarySiteKey struct{ function *IRFunction; block IRBlockID; index int }
type typedIRManualOrdinarySiteRole struct{ Owner string `json:"owner"`; Role string `json:"role"` }
type typedIRManualOrdinaryPhysicalRange struct{
    RustFile string `json:"rust_file"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
}
type typedIRManualOrdinaryPhysicalSite struct{
    Roles []typedIRManualOrdinarySiteRole `json:"roles"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    GoSpan IRSpan `json:"go_span"`
    typedIRManualOrdinaryPhysicalRange
}
type typedIRManualOrdinaryBodyRange struct{
    Kind string `json:"kind"`
    Owner string `json:"owner"`
    Role string `json:"role"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    RustSymbol string `json:"rust_symbol"`
    typedIRManualOrdinaryPhysicalRange
}
type typedIRManualOrdinaryRootRange struct{
    Owner string `json:"owner"`
    Role string `json:"role"`
    Symbol IRSymbolID `json:"symbol"`
    RustSymbol string `json:"rust_symbol"`
    typedIRManualOrdinaryPhysicalRange
}
type typedIRManualOrdinaryAssetRow struct{
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
    Role string `json:"role"`
}
type typedIRManualOrdinaryResourceEmission struct{
    p *IRProgram
    q *typedIRInterfacePlanner
    input *typedIRManualOrdinaryResourceInput
    expected map[typedIRManualOrdinarySiteKey][]typedIRManualOrdinarySiteRole
    instructions map[typedIRManualOrdinarySiteKey]IRInstr
    expectedBodies map[*IRFunction]typedIRManualOrdinaryBodyRange
    expectedRoots map[IRSymbolID]typedIRManualOrdinaryRootRange
    sites map[typedIRManualOrdinarySiteKey]typedIRManualOrdinaryPhysicalSite
    bodies map[*IRFunction]typedIRManualOrdinaryBodyRange
    roots map[IRSymbolID]typedIRManualOrdinaryRootRange
    main typedIRManualOrdinaryPhysicalRange
    assets map[string][]byte
    assetRows []typedIRManualOrdinaryAssetRow
    operations []typedIRManualLocalResourceOperationAsset
    rawReceipt []byte
    finished bool
}
func(r *typedIRManualOrdinaryResourceEmission) ownerID(pkg *Package)string{
    if row:=r.input.rows[pkg];row!=nil{return row.ID};return ""
}
func(r *typedIRManualOrdinaryResourceEmission) expect(f *IRFunction,block IRBlockID,index int,owner,role string)error{
    if f==nil||r.p.Function(f.Symbol)!=f||block==0||int(block)>=len(f.Blocks)||
        index<0||index>=len(f.Blocks[block].Instrs)||role==""{return fmt.Errorf("missing actual ordinary resource physical instruction")}
    k:=typedIRManualOrdinarySiteKey{f,block,index};i:=f.Blocks[block].Instrs[index]
    if i.Span.File==0||i.Span.File!=f.File||i.Span.Start<0||i.Span.End<=i.Span.Start||
        int(i.Span.File)>=len(r.p.Files)||i.Span.End>len(r.p.Files[i.Span.File].Source){return fmt.Errorf("missing actual resource instruction source interval")}
    row:=typedIRManualOrdinarySiteRole{owner,role}
    for _,old:=range r.expected[k]{if old==row{return fmt.Errorf("duplicate actual ordinary resource physical role")}}
    if old,ok:=r.instructions[k];ok&&!typedIRSameManualInstruction(old,i){return fmt.Errorf("different actual shared resource instruction")}
    r.expected[k]=append(r.expected[k],row);r.instructions[k]=typedIRMethodSiteCloneInstruction(i);return nil
}
func(r *typedIRManualOrdinaryResourceEmission) expectBody(e irRustEmitter,f *IRFunction,kind,owner,role string)error{
    if f==nil||f.Symbol==0||r.p.Function(f.Symbol)!=f||f.Instance==0||f.File==0||int(f.File)>=len(r.p.Files)||kind==""{
        return fmt.Errorf("missing actual ordinary resource body range")
    }
    if _,exists:=r.expectedBodies[f];exists{return fmt.Errorf("duplicate actual ordinary resource body")}
    r.expectedBodies[f]=typedIRManualOrdinaryBodyRange{Kind:kind,Owner:owner,Role:role,Function:f.Symbol,Instance:f.Instance,RustSymbol:e.symbol(f.Symbol)}
    return nil
}
func newTypedIRManualOrdinaryResourceEmission(e irRustEmitter)(*typedIRManualOrdinaryResourceEmission,error){
    p,q:=e.p,e.interfaces
    if p==nil||p.manualOrdinaryResources==nil{return nil,nil}
    input:=p.manualOrdinaryResources
    if q==nil||q.program!=p||input.program!=p||input.use==nil||input.host==nil||input.emission!=nil||p.Entry==0{
        return nil,fmt.Errorf("missing final ordinary resource emission scope")
    }
    if err:=input.use.revalidate();err!=nil{return nil,err}
    if err:=input.host.revalidate();err!=nil{return nil,err}
    r:=&typedIRManualOrdinaryResourceEmission{p:p,q:q,input:input,
        expected:map[typedIRManualOrdinarySiteKey][]typedIRManualOrdinarySiteRole{},instructions:map[typedIRManualOrdinarySiteKey]IRInstr{},
        expectedBodies:map[*IRFunction]typedIRManualOrdinaryBodyRange{},expectedRoots:map[IRSymbolID]typedIRManualOrdinaryRootRange{},
        sites:map[typedIRManualOrdinarySiteKey]typedIRManualOrdinaryPhysicalSite{},bodies:map[*IRFunction]typedIRManualOrdinaryBodyRange{},
        roots:map[IRSymbolID]typedIRManualOrdinaryRootRange{}}
    for _,source:=range input.sources{
        plan,part:=input.plans[source],input.use.resources[source]
        if plan==nil||part==nil||part.base==nil||plan.use!=part.base{return nil,fmt.Errorf("different actual ordinary resource emission owner")}
        owner,base:=plan.id,part.base
        add:=func(f *IRFunction,block IRBlockID,index int,role string)error{return r.expect(f,block,index,owner,role)}
        for _,site:=range base.sites{
            if err:=add(site.function,site.block,site.index,"operation:"+site.member.Role);err!=nil{return nil,err}
            if !typedIRManualLocalResourceConstructMode(site.member.Mode){
                if err:=add(site.function,site.block,site.receiverIndex,"receiver:"+site.member.Role);err!=nil{return nil,err}
            }
        }
        for _,op:=range source.spec.Operations{
            member:=source.byRole[op.Role];var f *IRFunction
            for actual,m:=range base.shells{if m==member{if f!=nil{return nil,fmt.Errorf("duplicate operation shell")};f=actual}}
            if f==nil||plan.shells[f.Symbol]==nil{return nil,fmt.Errorf("missing actual operation shell")}
            if err:=r.expectBody(e,f,"operation",owner,member.Role);err!=nil{return nil,err}
            if err:=add(f,f.Entry,len(plan.shells[f.Symbol].formals),"shell:"+member.Role);err!=nil{return nil,err}
        }
        if g:=part.guarded;g!=nil{
            for _,v:=range []struct{index int;role string}{{g.store,"construct-store"},{g.errorStore,"guard-error-store"},{g.guardLoad,"guard-load"},{g.guardTest,"guard-test"}}{
                if err:=add(g.construct.function,g.construct.block,v.index,v.role);err!=nil{return nil,err}
            }
            if err:=add(g.retire.function,g.retire.block,g.retireStore,"retire-store");err!=nil{return nil,err}
        }else{
            g:=base.root;if g==nil{return nil,fmt.Errorf("missing actual ordinary resource root")}
            if err:=add(g.construct.function,g.construct.block,g.store,"construct-store");err!=nil{return nil,err}
            if err:=add(g.retire.function,g.retire.block,g.retireStore,"retire-store");err!=nil{return nil,err}
        }
        for _,view:=range part.views{
            s:=view.site
            if err:=add(s.function,s.block,view.store,"view-store");err!=nil{return nil,err}
            if err:=add(s.function,s.block,view.errorStore,"view-error-store");err!=nil{return nil,err}
            for _,u:=range view.uses{
                if err:=add(u.load.function,u.load.block,u.load.index,"view-load:"+u.kind);err!=nil{return nil,err}
                if err:=add(u.location.function,u.location.block,u.location.index,"view-use:"+u.kind);err!=nil{return nil,err}
            }
        }
        for _,edge:=range base.forwards{
            if err:=add(edge.location.function,edge.location.block,edge.loadIndex,"forward-receiver");err!=nil{return nil,err}
            if err:=add(edge.location.function,edge.location.block,edge.location.index,"forward-invoke");err!=nil{return nil,err}
        }
        for _,spec:=range source.spec.Callbacks{
            m:=source.byRole[spec.Role]
            if m==nil||base.callbackRoots[m]==nil{return nil,fmt.Errorf("missing actual callback body")}
            if err:=r.expectBody(e,base.callbackRoots[m],"callback",owner,m.Role);err!=nil{return nil,err}
        }
        for _,site:=range base.callbackSites{
            if site.external||site.function==nil||site.target==nil||site.expression==nil{return nil,fmt.Errorf("different ordinary callback site")}
            count:=0
            for _,block:=range site.function.Blocks[1:]{for j,i:=range block.Instrs{
                if i.Op==IRCall&&i.Instance==site.target.ID&&i.Span==p.SpanNode(site.expression){
                    if err:=add(site.function,block.ID,j,"callback-invoke");err!=nil{return nil,err};count++
                }
            }}
            if count!=1{return nil,fmt.Errorf("missing unique ordinary callback invoke")}
        }
    }
    for _,init:=range input.host.startup{
        id:=init.init.symbol;owner:=r.ownerID(init.site.source);role:="ordinary:"+init.init.variable.Name()
        for _,root:=range input.host.roots{
            if root.root.variable==init.init.variable{owner=input.rows[root.owner.owner].ID;role=root.spec.Role}
        }
        if id==0||int(id)>=len(p.Symbols){return nil,fmt.Errorf("missing actual original root symbol")}
        if _,exists:=r.expectedRoots[id];exists{return nil,fmt.Errorf("duplicate actual original root declaration")}
        r.expectedRoots[id]=typedIRManualOrdinaryRootRange{Owner:owner,Role:role,Symbol:id,RustSymbol:e.symbol(id)}
        if err:=r.expect(init.site.caller,init.site.block,init.site.index,owner,"initializer-ctor");err!=nil{return nil,err}
        if err:=r.expect(init.site.caller,init.init.block,init.init.storeIndex,owner,"initializer-store");err!=nil{return nil,err}
    }
    for _,id:=range p.InitPackages{
        pkg:=&p.Packages[id];if pkg.InitFunction==0{continue}
        if err:=r.expectBody(e,p.Function(pkg.InitFunction),"initializer",r.ownerID(pkg.Source),"");err!=nil{return nil,err}
    }
    if err:=r.expectBody(e,p.Function(p.Entry),"entry","","");err!=nil{return nil,err}
    input.emission=r;return r,nil
}
func typedIRManualOrdinaryRange(path string,start int,raw string)(typedIRManualOrdinaryPhysicalRange,error){
    if start<0||!strings.HasPrefix(path,"src/")||!strings.HasSuffix(path,".rs")||len(raw)==0{return typedIRManualOrdinaryPhysicalRange{},fmt.Errorf("different ordinary physical byte range")}
    return typedIRManualOrdinaryPhysicalRange{path,start,start+len(raw),typedIRManualDigest([]byte(raw))},nil
}
func(r *typedIRManualOrdinaryResourceEmission) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,offset int,raw string)error{
    k:=typedIRManualOrdinarySiteKey{e.fn,block,index};roles:=r.expected[k]
    if len(roles)==0{return nil}
    if _,exists:=r.sites[k];exists||r.p!=e.p||r.q!=e.interfaces||r.finished||!typedIRSameManualInstruction(r.instructions[k],i){
        return fmt.Errorf("different ordinary resource physical instruction emission")
    }
    v,err:=typedIRManualOrdinaryRange(e.ordinaryResourceFile,e.ordinaryResourceStart+offset,raw);if err!=nil{return err}
    r.sites[k]=typedIRManualOrdinaryPhysicalSite{append([]typedIRManualOrdinarySiteRole(nil),roles...),e.fn.Symbol,e.fn.Instance,block,index,i.Span,v};return nil
}
func(r *typedIRManualOrdinaryResourceEmission) recordBody(f *IRFunction,path string,start int,raw string)error{
    row,expected:=r.expectedBodies[f];if !expected{return nil}
    if _,exists:=r.bodies[f];exists||r.finished{return fmt.Errorf("duplicate actual ordinary resource body emission")}
    v,err:=typedIRManualOrdinaryRange(path,start,raw);if err!=nil{return err}
    row.typedIRManualOrdinaryPhysicalRange=v;r.bodies[f]=row;return nil
}
func(r *typedIRManualOrdinaryResourceEmission) recordRoot(id IRSymbolID,path string,start int,raw string)error{
    row,expected:=r.expectedRoots[id];if !expected{return nil}
    if _,exists:=r.roots[id];exists||r.finished{return fmt.Errorf("duplicate actual ordinary resource root emission")}
    v,err:=typedIRManualOrdinaryRange(path,start,raw);if err!=nil{return err}
    row.typedIRManualOrdinaryPhysicalRange=v;r.roots[id]=row;return nil
}
func(r *typedIRManualOrdinaryResourceEmission) recordMain(path string,start int,raw string)error{
    if r.finished||r.main.RustFile!=""||path!="src/main.rs"{return fmt.Errorf("different ordinary resource command root")}
    v,err:=typedIRManualOrdinaryRange(path,start,raw);if err!=nil{return err};r.main=v;return nil
}
func(r *typedIRManualOrdinaryResourceEmission) buildAssets(e irRustEmitter)(map[string][]byte,[]typedIRManualOrdinaryAssetRow,[]typedIRManualLocalResourceOperationAsset,error){
    if r==nil||r.p!=e.p||r.q!=e.interfaces||r.input==nil||r.input.emission!=r{return nil,nil,nil,fmt.Errorf("different actual ordinary resource asset owner")}
    if err:=r.input.use.revalidate();err!=nil{return nil,nil,nil,err}
    if err:=r.input.host.revalidate();err!=nil{return nil,nil,nil,err}
    out:=map[string][]byte{};assets:=[]typedIRManualOrdinaryAssetRow{};rows:=[]typedIRManualLocalResourceOperationAsset{}
    add:=func(path,role string,raw []byte)error{
        if out[path]!=nil||len(raw)==0{return fmt.Errorf("duplicate or missing actual ordinary resource asset")}
        out[path]=append([]byte(nil),raw...);assets=append(assets,typedIRManualOrdinaryAssetRow{path,typedIRManualDigest(raw),len(raw),role});return nil
    }
    if err:=add("src/go_native_local_resource.rs","state_runtime",typedIRManualLocalResourceRuntime);err!=nil{return nil,nil,nil,err}
    for _,source:=range r.input.sources{
        if source.readonly!=nil{
            if err:=add("src/go_native_readonly_snapshot.rs","readonly_runtime",typedIRManualReadonlySnapshotRuntime);err!=nil{return nil,nil,nil,err}
        }else{
            if err:=add("src/go_native_local_inventory.rs","inventory_runtime",typedIRManualLocalInventoryRuntime);err!=nil{return nil,nil,nil,err}
            if err:=add("src/go_manual_local_resource_abi.rs","fault_abi",[]byte(typedIRManualLocalResourceABIAsset));err!=nil{return nil,nil,nil,err}
        }
        plan:=r.input.plans[source]
        if err:=plan.revalidateInputs();err!=nil{return nil,nil,nil,err}
        for _,spec:=range source.spec.Operations{
            m:=source.byRole[spec.Role];hand:=plan.hand[m]
            if m==nil||hand==nil||hand.member!=m||hand.spec!=spec||typedIRManualDigest(hand.raw)!=spec.RustSHA256{return nil,nil,nil,fmt.Errorf("different ordinary hand source")}
            var f *IRFunction
            for fn,member:=range plan.use.shells{if member==m{if f!=nil{return nil,nil,nil,fmt.Errorf("duplicate ordinary operation shell")};f=fn}}
            if f==nil||plan.shells[f.Symbol]==nil{return nil,nil,nil,fmt.Errorf("missing actual ordinary operation shell")}
            raw,callbacks,contract,roots,err:=plan.wrapper(e,plan.shells[f.Symbol]);if err!=nil{return nil,nil,nil,err}
            module:="src/"+typedIRManualLocalResourceModule(plan,m);w,h:=module+".rs",module+"_source.rs"
            if err:=add(w,"wrapper",raw);err!=nil{return nil,nil,nil,err}
            if err:=add(h,"hand_snapshot",hand.raw);err!=nil{return nil,nil,nil,err}
            rows=append(rows,typedIRManualLocalResourceOperationAsset{Owner:plan.id,Role:m.Role,Mode:m.Mode,ID:m.ID,
                ABISHA256:m.ABI,GoFile:m.GoFile,GoSHA256:spec.GoSHA256,DeclSHA256:spec.DeclarationSHA256,BodySHA256:spec.BodySHA256,
                DeclarationStart:m.DeclarationStart,DeclarationEnd:m.DeclarationEnd,BodyStart:m.BodyStart,BodyEnd:m.BodyEnd,
                FunctionSymbol:f.Symbol,FunctionRust:e.symbol(f.Symbol),Instance:f.Instance,Wrapper:w,WrapperSHA256:typedIRManualDigest(raw),
                HandInput:spec.RustFile,HandSnapshot:h,HandSHA256:typedIRManualDigest(hand.raw),ResultContract:contract,
                SourceRootRoles:roots,Callbacks:callbacks})
        }
    }
    return out,assets,rows,nil
}
func(r *typedIRManualOrdinaryResourceEmission) appendEarly(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if r.assets!=nil||r.finished{return fmt.Errorf("duplicate actual ordinary resource early assets")}
    assets,rows,operations,err:=r.buildAssets(e);if err!=nil{return err}
    for _,row:=range rows{
        if out[row.Path]!=nil{return fmt.Errorf("different ordinary resource output asset owner")}
        out[row.Path]=append([]byte(nil),assets[row.Path]...)
        if row.Role!="hand_snapshot"{fmt.Fprintf(root,"mod %s;\n",strings.TrimSuffix(strings.TrimPrefix(row.Path,"src/"),".rs"))}
    }
    r.assets,r.assetRows,r.operations=assets,rows,operations;return nil
}
func typedIRManualOrdinaryVerifyRange(out map[string][]byte,v typedIRManualOrdinaryPhysicalRange)error{
    raw:=out[v.RustFile]
    if raw==nil||v.RustStart<0||v.RustEnd<=v.RustStart||v.RustEnd>len(raw)||typedIRManualDigest(raw[v.RustStart:v.RustEnd])!=v.RustSHA256{
        return fmt.Errorf("different actual ordinary resource emitted byte interval")
    }
    return nil
}
// Join the one existing, typed, source-pinned stock startup action to
// the exact normal initializer order and its physical generated assets.
// No stock operation or additional initializer is granted by this proof.
func(r *typedIRManualOrdinaryResourceEmission) stockStartupRanges(e irRustEmitter,out map[string][]byte)([]any,error){
    rows:=[]any{}
    if r.input==nil||r.input.host==nil||r.p==nil||e.p!=r.p||r.q==nil||e.interfaces!=r.q||
        r.p.externalValueStartup!=nil||r.main.RustFile!="src/main.rs"||r.p.Entry==0{
        return nil,fmt.Errorf("different actual ordinary stock startup physical context")
    }
    proof:=r.input.host.stockStartup
    var expected strings.Builder
    expected.WriteString("fn main() {\n")
    var actionRange typedIRManualOrdinaryPhysicalRange
    count:=0
    emitted:=false
    for _,id:=range r.p.InitPackages{
        if id==0||int(id)>=len(r.p.Packages)||r.p.Packages[id].ID!=id{return nil,fmt.Errorf("different actual ordinary stock startup owner")}
        pkg:=r.p.Packages[id]
        if proof!=nil&&!emitted&&proof.action.dueFor(id){
            if count!=proof.beforeInitializerCount{return nil,fmt.Errorf("different actual ordinary stock startup order")}
            code,err:=proof.action.startupCode(e);if err!=nil{return nil,err}
            if code!="    crate::go_iter_startup::initialize();\n"{return nil,fmt.Errorf("different actual ordinary iter startup statement")}
            actionRange,err=typedIRManualOrdinaryRange(r.main.RustFile,r.main.RustStart+expected.Len(),code);if err!=nil{return nil,err}
            expected.WriteString(code);emitted=true
        }
        if len(pkg.InitFuncs)!=0{return nil,fmt.Errorf("different actual ordinary explicit init")}
        if pkg.InitFunction!=0{fmt.Fprintf(&expected,"    %s();\n",e.symbol(pkg.InitFunction));count++}
    }
    fmt.Fprintf(&expected,"    %s();\n}\n",e.symbol(r.p.Entry))
    main:=out[r.main.RustFile]
    if (proof!=nil)!=emitted||r.main.RustStart<0||r.main.RustEnd>len(main)||r.main.RustEnd<r.main.RustStart||
        !bytes.Equal(main[r.main.RustStart:r.main.RustEnd],[]byte(expected.String())){
        return nil,fmt.Errorf("different actual ordinary complete main initialization order")
    }
    const module="src/go_iter_startup.rs"
    const sourceReceipt="go2rust-stock-iter-init.json"
    if proof==nil{
        if out[module]!=nil||out[sourceReceipt]!=nil||bytes.Contains(main,[]byte("mod go_iter_startup;")){return nil,fmt.Errorf("unowned ordinary iter startup asset")}
        return rows,nil
    }
    if err:=typedIRManualOrdinaryVerifyRange(out,actionRange);err!=nil{return nil,err}
    regenerated:=map[string][]byte{}
    var declarations strings.Builder
    if err:=proof.action.appendAssets(e,&declarations,regenerated);err!=nil{return nil,err}
    if len(regenerated)!=2||declarations.String()!="mod go_iter_startup;\n"||
        bytes.Count(main,[]byte(declarations.String()))!=1{return nil,fmt.Errorf("different actual ordinary stock startup asset roster")}
    asset:=func(path string)(map[string]any,error){
        raw:=regenerated[path]
        if len(raw)==0||!bytes.Equal(raw,out[path]){return nil,fmt.Errorf("different actual ordinary stock startup asset: %s",path)}
        return map[string]any{"path":path,"bytes":len(raw),"sha256":typedIRManualDigest(raw)},nil
    }
    mod,err:=asset(module);if err!=nil{return nil,err}
    source,err:=asset(sourceReceipt);if err!=nil{return nil,err}
    rows=append(rows,map[string]any{"owner":"iter","action":"private_init","main":actionRange,"module":mod,"source_receipt":source})
    return rows,nil
}
func(r *typedIRManualOrdinaryResourceEmission) receipt(e irRustEmitter,out map[string][]byte)([]byte,error){
    if len(r.sites)!=len(r.expected)||len(r.bodies)!=len(r.expectedBodies)||len(r.roots)!=len(r.expectedRoots)||r.main.RustFile==""{
        return nil,fmt.Errorf("incomplete actual ordinary local resource physical receipt")
    }
    assets,assetRows,ops,err:=r.buildAssets(e);if err!=nil{return nil,err}
    if !reflect.DeepEqual(assetRows,r.assetRows)||!reflect.DeepEqual(ops,r.operations)||len(assets)!=len(r.assets){return nil,fmt.Errorf("different ordinary resource asset closure")}
    for path,raw:=range assets{if !bytes.Equal(raw,r.assets[path])||!bytes.Equal(raw,out[path]){return nil,fmt.Errorf("changed ordinary resource asset: %s",path)}}
    for path:=range out{
        if strings.HasPrefix(path,"src/manual_local_resource_")||path=="src/go_native_local_resource.rs"||
            path=="src/go_native_local_inventory.rs"||path=="src/go_manual_local_resource_abi.rs"||path=="src/go_native_readonly_snapshot.rs"{
            if assets[path]==nil{return nil,fmt.Errorf("unowned ordinary resource output asset")}
        }
    }
    sites:=[]typedIRManualOrdinaryPhysicalSite{}
    for k,row:=range r.sites{
        if k.function==nil||row.Function!=k.function.Symbol||row.Instance!=k.function.Instance||row.Block!=k.block||
            row.Index!=k.index||!reflect.DeepEqual(row.Roles,r.expected[k])||!typedIRSameManualInstruction(r.instructions[k],k.function.Blocks[k.block].Instrs[k.index]){
            return nil,fmt.Errorf("different retained ordinary physical site")
        }
        if err:=typedIRManualOrdinaryVerifyRange(out,row.typedIRManualOrdinaryPhysicalRange);err!=nil{return nil,err};sites=append(sites,row)
    }
    sort.Slice(sites,func(i,j int)bool{a,b:=sites[i],sites[j];if a.Function!=b.Function{return a.Function<b.Function};if a.Block!=b.Block{return a.Block<b.Block};return a.Index<b.Index})
    bodies:=[]typedIRManualOrdinaryBodyRange{}
    for f,row:=range r.bodies{
        want:=r.expectedBodies[f];want.typedIRManualOrdinaryPhysicalRange=row.typedIRManualOrdinaryPhysicalRange
        if row!=want||f.Symbol!=row.Function||f.Instance!=row.Instance{return nil,fmt.Errorf("different ordinary resource body range")}
        if err:=typedIRManualOrdinaryVerifyRange(out,row.typedIRManualOrdinaryPhysicalRange);err!=nil{return nil,err};bodies=append(bodies,row)
    }
    sort.Slice(bodies,func(i,j int)bool{return bodies[i].Function<bodies[j].Function})
    roots:=[]typedIRManualOrdinaryRootRange{}
    for symbol,row:=range r.roots{
        want:=r.expectedRoots[symbol];want.typedIRManualOrdinaryPhysicalRange=row.typedIRManualOrdinaryPhysicalRange
        if row!=want{return nil,fmt.Errorf("different actual ordinary resource original root range")}
        if err:=typedIRManualOrdinaryVerifyRange(out,row.typedIRManualOrdinaryPhysicalRange);err!=nil{return nil,err};roots=append(roots,row)
    }
    sort.Slice(roots,func(i,j int)bool{return roots[i].Symbol<roots[j].Symbol})
    if err:=typedIRManualOrdinaryVerifyRange(out,r.main);err!=nil{return nil,err}
    stockStartupRanges,err:=r.stockStartupRanges(e,out);if err!=nil{return nil,err}
    use,err:=r.input.use.receipt();if err!=nil{return nil,err}
    privateTypes:=[]any{}
    for _,source:=range r.input.sources{
        proof:=r.input.ownedTypes[source]
        if proof==nil{return nil,fmt.Errorf("missing final ordinary owned type source and no-live proof")}
        rows,err:=proof.receipt();if err!=nil{return nil,err}
        privateTypes=append(privateTypes,map[string]any{"owner":r.input.rows[source.owner].ID,"types":rows})
    }
    raw,err:=json.MarshalIndent(map[string]any{"schema":"go2rust-manual-local-resources/ordinary-receipt-v1","owned_types":privateTypes,
        "input_sha256":typedIRManualDigest(r.input.raw),"operations":ops,"actual_use":use,"host":r.input.host.receipt(),
        "assets":assetRows,"physical_sites":sites,"body_ranges":bodies,"root_ranges":roots,"main_range":r.main,
        "stock_startup_ranges":stockStartupRanges},"","  ")
    if err!=nil{return nil,err};return append(raw,'\n'),nil
}
func(r *typedIRManualOrdinaryResourceEmission) finish(e irRustEmitter,out map[string][]byte)error{
    if r.finished||out["go2rust-manual-local-resources.json"]!=nil{return fmt.Errorf("duplicate ordinary resource physical receipt")}
    raw,err:=r.receipt(e,out);if err!=nil{return err}
    r.rawReceipt=append([]byte(nil),raw...);out["go2rust-manual-local-resources.json"]=append([]byte(nil),raw...);r.finished=true;return nil
}
func(p *IRProgram) verifyManualOrdinaryResourceOutput()error{
    if p==nil||p.manualOrdinaryResources==nil{return nil}
    r:=p.manualOrdinaryResources.emission
    if r==nil||r.p!=p||!r.finished||r.rawReceipt==nil||p.Compiler==nil{return fmt.Errorf("missing final ordinary resource physical output")}
    out:=p.Compiler.files
    raw,err:=r.receipt(irRustEmitter{p:p,interfaces:r.q},out);if err!=nil{return err}
    if !bytes.Equal(raw,r.rawReceipt)||!bytes.Equal(raw,out["go2rust-manual-local-resources.json"]){return fmt.Errorf("changed actual ordinary local resource output receipt")}
    return nil
}
