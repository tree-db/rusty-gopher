package compiler

// Separate explicit grouped private value append phases emission.
// The checked source/IR theorem owns all growth and same-slot minimum
// prefix sites. Only the existing generic Slice growth kernel is
// selected under the actual per-root conservative maximum. Prefix,
// len and min retain their ordinary checked emitters. No heap profile
// or general capacity policy, resource/provider authority or fallback.

import (
    "encoding/json"
    "fmt"
    "go/types"
    "reflect"
    "sort"
    "strings"
)

const typedIRPrivateBoundedValueAppendPhasesProfile = "private-bounded-value-append-phases-v1"

type typedIRPrivateAppendPhasesPhysicalRow struct {
    Role string `json:"role"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    DestinationSymbol IRSymbolID `json:"destination_symbol"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    GoSpan IRSpan `json:"go_span"`
    RustFile string `json:"rust_file"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
    MaximumLength int64 `json:"maximum_length"`
}

type typedIRPrivateAppendPhasesPhysicalSite struct {
    role string
    root *typedIRPrivateBoundedValueAppendPhasesRoot
    appendSite *typedIRPrivateAppendPhaseIRSite
    prefixSite *typedIRPrivateAppendPrefixIRSite
    actual *IRInstr
    snapshot IRInstr
}
type typedIRPrivateBoundedValueAppendPhasesPhysical struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    proof *typedIRPrivateBoundedValueAppendPhasesProof
    expected map[typedIRPrivateAppendKey]typedIRPrivateAppendPhasesPhysicalSite
    emitted map[typedIRPrivateAppendKey]typedIRPrivateAppendPhasesPhysicalRow
}

func typedIRPrivateAppendPhasesMaximum(root *typedIRPrivateBoundedValueAppendPhasesRoot)(int64,bool){
    if root==nil||root.source==nil||root.source.base==nil||root.elementBytes<=0{return 0,false}
    max:=root.source.maximum
    base:=root.source.base
    // Both phases use the total original source upper bound, not
    // the count of dynamic calls or a different capacity estimate.
    want:=base.bound-base.start+int64(len(root.appends)-1)
    return max,max==want&&len(root.appends)>0&&len(root.appends)<=2&&
        max>0&&max<=typedIRPrivateValueAppendMaxTrips&&root.elementBytes<=typedIRPrivateValueAppendMaxBytes/max
}

func newTypedIRPrivateBoundedValueAppendPhasesPhysical(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRPrivateBoundedValueAppendPhasesPhysical,error){
    if p==nil||p.privateBoundedValueAppendPhases==nil{return nil,nil}
    proof:=p.privateBoundedValueAppendPhases
    if p.Compiler==nil||p.Compiler.heapClasses!=""||p.IntBits!=64||p.Entry==0||p.StockProfile==nil||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        p.manualPlan!=nil||p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||
        p.manualResourcePlan!=nil||p.privateBoundedValueAppend!=nil||
        q==nil||q.program!=p||proof.program!=p||proof.planner!=q||len(proof.roots)==0||len(proof.sites)==0{
        return nil,fmt.Errorf("different actual explicit grouped private bounded append emission owner")
    }
    if err:=proof.revalidate();err!=nil{return nil,err}
    s:=&typedIRPrivateBoundedValueAppendPhasesPhysical{program:p,planner:q,proof:proof,
        expected:map[typedIRPrivateAppendKey]typedIRPrivateAppendPhasesPhysicalSite{},
        emitted:map[typedIRPrivateAppendKey]typedIRPrivateAppendPhasesPhysicalRow{}}
    add:=func(root *typedIRPrivateBoundedValueAppendPhasesRoot,loc typedIRPrivateAppendLoc,want typedIRPrivateAppendPhasesPhysicalSite)error{
        if root==nil||root.function==nil||p.Function(root.function.Symbol)!=root.function||
            want.root!=root||want.actual==nil||want.role==""||loc.block==0||
            int(loc.block)>=len(root.function.Blocks)||loc.index<0||loc.index>=len(root.function.Blocks[loc.block].Instrs)||
            want.actual!=&root.function.Blocks[loc.block].Instrs[loc.index]||
            !reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(*want.actual),want.snapshot){
            return fmt.Errorf("different actual grouped private append physical expectation")
        }
        key:=typedIRPrivateAppendKey{root.function.Symbol,loc.block,loc.index}
        if _,ok:=s.expected[key];ok{return fmt.Errorf("duplicate actual grouped private append physical expectation")}
        s.expected[key]=want
        return nil
    }
    count:=len(proof.sites)
    for _,root:=range proof.roots{
        if _,ok:=typedIRPrivateAppendPhasesMaximum(root);!ok{return nil,fmt.Errorf("different actual grouped private append root bound")}
        for _,site:=range root.appends{
            if site==nil{return nil,fmt.Errorf("missing actual grouped append physical site")}
            bound,owner,ok:=proof.site(root.function,site.location.block,site.location.index)
            if !ok||bound!=site||owner!=root{return nil,fmt.Errorf("different actual checked grouped append site")}
            if err:=add(root,site.location,typedIRPrivateAppendPhasesPhysicalSite{
                role:"append",root:root,appendSite:site,actual:site.actual,snapshot:site.instruction});err!=nil{return nil,err}
        }
        if root.prefix==nil{continue}
        count+=3
        prefix:=root.prefix
        bound,owner,ok:=proof.prefixSite(root.function,prefix.location.block,prefix.location.index)
        if !ok||bound!=prefix||owner!=root{return nil,fmt.Errorf("different actual checked grouped minimum prefix site")}
        for _,item:=range []struct{role string;loc typedIRPrivateAppendLoc;actual *IRInstr;snapshot IRInstr}{
            {"prefix-length",prefix.length,prefix.actualLength,prefix.lengthInstruction},
            {"prefix-minimum",prefix.minimum,prefix.actualMinimum,prefix.minimumInstruction},
            {"prefix-view",prefix.location,prefix.actual,prefix.instruction},
        }{
            if err:=add(root,item.loc,typedIRPrivateAppendPhasesPhysicalSite{
                role:item.role,root:root,prefixSite:prefix,actual:item.actual,snapshot:item.snapshot});err!=nil{return nil,err}
        }
    }
    if len(s.expected)!=count{return nil,fmt.Errorf("incomplete actual grouped private append physical expectation census")}
    return s,nil
}

func(s *typedIRPrivateBoundedValueAppendPhasesPhysical) checkedSite(f *IRFunction,key typedIRPrivateAppendKey)(
    typedIRPrivateAppendPhasesPhysicalSite,bool){
    no:=typedIRPrivateAppendPhasesPhysicalSite{}
    if s==nil||s.proof==nil||f==nil{return no,false}
    want,ok:=s.expected[key]
    if !ok||want.root==nil||want.root.function!=f||want.actual==nil||key.symbol!=f.Symbol||
        key.block==0||int(key.block)>=len(f.Blocks)||key.index<0||key.index>=len(f.Blocks[key.block].Instrs)||
        want.actual!=&f.Blocks[key.block].Instrs[key.index]||
        !reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(*want.actual),want.snapshot){return no,false}
    switch want.role{
    case "append":
        site,root,ok:=s.proof.site(f,key.block,key.index)
        if !ok||site!=want.appendSite||root!=want.root||want.prefixSite!=nil{return no,false}
    case "prefix-length","prefix-minimum","prefix-view":
        if want.prefixSite==nil||want.appendSite!=nil{return no,false}
        prefix:=want.prefixSite
        bound,root,ok:=s.proof.prefixSite(f,prefix.location.block,prefix.location.index)
        if !ok||bound!=prefix||root!=want.root{return no,false}
        loc:=prefix.location
        if want.role=="prefix-length"{loc=prefix.length}else if want.role=="prefix-minimum"{loc=prefix.minimum}
        if loc!=(typedIRPrivateAppendLoc{key.block,key.index}){return no,false}
    default:return no,false
    }
    if _,ok:=typedIRPrivateAppendPhasesMaximum(want.root);!ok{return no,false}
    return want,true
}

func(e irRustEmitter) renderPrivateBoundedValueAppendPhases(i IRInstr,slice IRType,base string)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("typed memory: unproved actual grouped private bounded value append site")}
    if e.p==nil||e.p.privateBoundedValueAppendPhases==nil||e.privateAppendPhases==nil||
        e.privateAppendPhases.program!=e.p||e.privateAppendPhases.proof!=e.p.privateBoundedValueAppendPhases||
        e.privateAppendPhases.planner!=e.interfaces||e.p.privateBoundedValueAppend!=nil||e.privateAppend!=nil||
        e.p.Compiler==nil||e.p.Compiler.heapClasses!=""||e.p.IntBits!=64||e.fn==nil||
        i.Op!=IRAppend||i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||slice.Kind!=IRTypeSlice||
        slice.Elem==0||int(slice.Elem)>=len(e.p.Types){return fail()}
    key:=typedIRPrivateAppendKey{e.fn.Symbol,e.block,e.instructionIndex}
    want,ok:=e.privateAppendPhases.checkedSite(e.fn,key)
    if !ok||want.role!="append"||want.appendSite==nil||
        !reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(i),want.snapshot){return fail()}
    site,root:=want.appendSite,want.root
    if site.destination!=i.Inputs[0]||site.element!=i.Inputs[1]||site.result!=i.Results[0]{return fail()}
    max,ok:=typedIRPrivateAppendPhasesMaximum(root)
    if !ok{return fail()}
    elem,ok:=e.memoryValueType(site.element)
    if !ok||elem!=slice.Elem||e.p.Types[elem].Go==nil||
        !types.Identical(e.p.Types[elem].Go,root.source.base.elem){return fail()}
    layout,ok:=concreteGoMemoryLayout(e.p.Types[elem].Go,types.SizesFor("gc","amd64"))
    if !ok||layout.Scan||layout.Width!=root.elementBytes{return fail()}
    // Both append phases use the same total upper bound and existing
    // checked adequate geometric growth. Earlier synchronous callable
    // headers cannot survive as backing identity observers.
    grow:=fmt.Sprintf("|old, new_len| crate::go_memory::private_bounded_value_capacity(old, new_len, %d)",max)
    return base+".append_values(vec![("+e.value(site.element)+").clone()], "+grow+")",nil
}

func(s *typedIRPrivateBoundedValueAppendPhasesPhysical) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,relative int,rendered string)error{
    if s==nil||e.p==nil||s.program!=e.p||s.planner!=e.interfaces||e.privateAppendPhases!=s||e.fn==nil||
        s.proof!=e.p.privateBoundedValueAppendPhases||e.block!=block||e.instructionIndex!=index{
        return fmt.Errorf("different actual grouped private append physical capture owner")
    }
    key:=typedIRPrivateAppendKey{e.fn.Symbol,block,index}
    if _,ok:=s.expected[key];!ok{return nil}
    want,ok:=s.checkedSite(e.fn,key)
    if !ok||!reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(i),want.snapshot)||
        e.fn.File==0||int(e.fn.File)>=len(e.p.Files)||e.p.Files[e.fn.File].ID!=e.fn.File||
        !strings.HasSuffix(e.p.Files[e.fn.File].Path,".go")||
        e.privateAppendFile!="src/go/"+strings.TrimSuffix(e.p.Files[e.fn.File].Path,".go")+".rs"||
        e.privateAppendStart<0||relative<0||rendered==""{
        return fmt.Errorf("different actual grouped private append instruction emission")
    }
    if _,exists:=s.emitted[key];exists{return fmt.Errorf("duplicate actual grouped private append physical site")}
    max,ok:=typedIRPrivateAppendPhasesMaximum(want.root)
    if !ok{return fmt.Errorf("different actual grouped physical root bound")}
    start:=e.privateAppendStart+relative
    s.emitted[key]=typedIRPrivateAppendPhasesPhysicalRow{want.role,e.fn.Symbol,e.fn.Instance,want.root.destinationSymbol,
        block,index,i.Span,e.privateAppendFile,start,start+len(rendered),typedIRManualDigest([]byte(rendered)),max}
    return nil
}

func(s *typedIRPrivateBoundedValueAppendPhasesPhysical) finish(out map[string][]byte)error{
    if s==nil||s.program==nil||s.proof==nil||s.program.privateBoundedValueAppendPhases!=s.proof||
        s.proof.program!=s.program||s.proof.planner!=s.planner||len(s.emitted)==0||len(s.emitted)!=len(s.expected){
        return fmt.Errorf("incomplete actual grouped private append physical receipt")
    }
    proof,err:=s.proof.receipt()
    if err!=nil{return err}
    rows:=[]typedIRPrivateAppendPhasesPhysicalRow{}
    for key,expected:=range s.expected{
        if expected.root==nil||expected.root.function==nil{return fmt.Errorf("missing actual grouped physical root owner")}
        f:=expected.root.function
        want,ok:=s.checkedSite(f,key)
        row,found:=s.emitted[key]
        max,bound:=typedIRPrivateAppendPhasesMaximum(expected.root)
        if !ok||!found||!bound||want.root!=expected.root||row.Role!=want.role||row.Function!=f.Symbol||
            row.Instance!=f.Instance||row.DestinationSymbol!=want.root.destinationSymbol||row.Block!=key.block||
            row.Index!=key.index||row.GoSpan!=want.snapshot.Span||row.MaximumLength!=max||
            row.RustFile==""||row.RustStart<0||row.RustEnd<=row.RustStart||!typedIRManualCanonicalDigest(row.RustSHA256){
            return fmt.Errorf("different actual complete grouped private append emitted site")
        }
        rows=append(rows,row)
    }
    sort.Slice(rows,func(i,j int)bool{
        if rows[i].RustFile!=rows[j].RustFile{return rows[i].RustFile<rows[j].RustFile}
        return rows[i].RustStart<rows[j].RustStart
    })
    ends:=map[string]int{}
    for _,row:=range rows{
        raw,ok:=out[row.RustFile]
        if !ok||row.RustStart<ends[row.RustFile]||row.RustEnd>len(raw)||
            typedIRManualDigest(raw[row.RustStart:row.RustEnd])!=row.RustSHA256{
            return fmt.Errorf("different actual grouped private append Rust byte range")
        }
        ends[row.RustFile]=row.RustEnd
    }
    raw,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        Proof *typedIRPrivateAppendPhasesReceipt `json:"proof"`
        PhysicalSites []typedIRPrivateAppendPhasesPhysicalRow `json:"physical_sites"`
    }{"go2rust-private-bounded-value-append-phases-physical/v1",proof,rows},"","  ")
    if err!=nil{return err}
    path:="go2rust-private-bounded-value-append-phases.json"
    if _,exists:=out[path];exists{return fmt.Errorf("duplicate actual grouped private append physical receipt")}
    out[path]=append(raw,'\n')
    return nil
}
