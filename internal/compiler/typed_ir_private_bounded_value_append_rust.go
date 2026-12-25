package compiler

// Explicit ordinary checked private value append: capacity and growth
// backing identity are unobserved by the complete original source/IR
// proof. Reuse the existing ordinary Slice copy/alias kernel and choose
// only an adequate bounded allocation. There is deliberately no Go
// heap-capacity prediction or general nonempty append permission.

import (
    "encoding/json"
    "fmt"
    "go/types"
    "reflect"
    "sort"
    "strings"
)

const typedIRPrivateBoundedValueAppendProfile = "private-bounded-value-append-v1"

type typedIRPrivateBoundedValueAppendPhysicalRow struct {
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    GoSpan IRSpan `json:"go_span"`
    RustFile string `json:"rust_file"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
    MaximumLength int64 `json:"maximum_length"`
}
type typedIRPrivateBoundedValueAppendPhysical struct{
    program *IRProgram
    planner *typedIRInterfacePlanner
    proof *typedIRPrivateBoundedValueAppendProof
    emitted map[typedIRPrivateAppendKey]typedIRPrivateBoundedValueAppendPhysicalRow
}

func newTypedIRPrivateBoundedValueAppendPhysical(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRPrivateBoundedValueAppendPhysical,error){
    if p==nil||p.privateBoundedValueAppend==nil{return nil,nil}
    proof:=p.privateBoundedValueAppend
    if p.Compiler==nil||p.Compiler.heapClasses!=""||p.IntBits!=64||p.Entry==0||p.StockProfile==nil||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        p.manualPlan!=nil||p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||
        q==nil||q.program!=p||proof.program!=p||proof.planner!=q||len(proof.sites)==0{
        return nil,fmt.Errorf("different actual explicit private bounded value append emission owner")
    }
    if err:=proof.revalidate();err!=nil{return nil,err}
    return &typedIRPrivateBoundedValueAppendPhysical{p,q,proof,map[typedIRPrivateAppendKey]typedIRPrivateBoundedValueAppendPhysicalRow{}},nil
}

func typedIRPrivateBoundedValueAppendMaximum(site *typedIRPrivateBoundedValueAppendSite)(int64,bool){
    if site==nil||site.source==nil||site.source.bound<=site.source.start||site.elementBytes<=0{return 0,false}
    // The already checked source theorem proves a representable
    // counted loop and positive-sized nonreference element. Rejoin the
    // same finite allocation extent before selecting a growth closure.
    max:=site.source.bound-site.source.start
    return max,max>0&&max<=4096&&site.elementBytes<=int64(64<<20)/max
}

func(e irRustEmitter) renderPrivateBoundedValueAppend(i IRInstr,slice IRType,base string)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("typed memory: unproved actual private bounded value append site")}
    if e.p==nil||e.p.privateBoundedValueAppend==nil||e.privateAppend==nil||e.privateAppend.program!=e.p||
        e.privateAppend.proof!=e.p.privateBoundedValueAppend||e.privateAppend.planner!=e.interfaces||
        e.p.Compiler==nil||e.p.Compiler.heapClasses!=""||e.p.IntBits!=64||e.fn==nil||
        i.Op!=IRAppend||i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||slice.Kind!=IRTypeSlice||
        slice.Elem==0||int(slice.Elem)>=len(e.p.Types){return fail()}
    site,ok:=e.privateAppend.proof.site(e.fn,e.block,e.instructionIndex)
    if !ok||site==nil||site.actual==nil||!reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(i),site.instruction)||
        site.destination!=i.Inputs[0]||site.element!=i.Inputs[1]||site.result!=i.Results[0]{return fail()}
    max,ok:=typedIRPrivateBoundedValueAppendMaximum(site)
    if !ok{return fail()}
    elem,ok:=e.memoryValueType(site.element)
    if !ok||elem!=slice.Elem||e.p.Types[elem].Go==nil||
        !types.Identical(e.p.Types[elem].Go,site.source.elem){return fail()}
    layout,ok:=concreteGoMemoryLayout(e.p.Types[elem].Go,types.SizesFor("gc","amd64"))
    if !ok||layout.Scan||layout.Width!=site.elementBytes{return fail()}
    // Existing Slice::append_values preserves the sampled old header
    // and value-copy behavior. Capacity is deliberately chosen only
    // large enough, not claimed equal to Go. The exact source/IR proof
    // precludes observing it or retaining a growth backing alias.
    grow:=fmt.Sprintf("|old, new_len| crate::go_memory::private_bounded_value_capacity(old, new_len, %d)",max)
    return base+".append_values(vec![("+e.value(site.element)+").clone()], "+grow+")",nil
}

func(s *typedIRPrivateBoundedValueAppendPhysical) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,relative int,rendered string)error{
    if s==nil||s.program!=e.p||s.planner!=e.interfaces||e.privateAppend!=s||e.fn==nil||
        s.proof!=e.p.privateBoundedValueAppend||e.block!=block||e.instructionIndex!=index{
        return fmt.Errorf("different actual private bounded append physical capture owner")
    }
    key:=typedIRPrivateAppendKey{e.fn.Symbol,block,index}
    if s.proof.sites[key]==nil{return nil}
    site,ok:=s.proof.site(e.fn,block,index)
    if !ok||site==nil||!reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(i),site.instruction)||
        e.fn.File==0||int(e.fn.File)>=len(e.p.Files)||e.p.Files[e.fn.File].ID!=e.fn.File||
        !strings.HasSuffix(e.p.Files[e.fn.File].Path,".go")||
        e.privateAppendFile!="src/go/"+strings.TrimSuffix(e.p.Files[e.fn.File].Path,".go")+".rs"||
        e.privateAppendStart<0||relative<0||rendered==""{
        return fmt.Errorf("different actual private bounded append instruction emission")
    }
    if _,exists:=s.emitted[key];exists{return fmt.Errorf("duplicate actual private bounded append physical site")}
    max,ok:=typedIRPrivateBoundedValueAppendMaximum(site)
    if !ok{return fmt.Errorf("different actual private bounded append physical bound")}
    start:=e.privateAppendStart+relative
    s.emitted[key]=typedIRPrivateBoundedValueAppendPhysicalRow{e.fn.Symbol,e.fn.Instance,block,index,i.Span,
        e.privateAppendFile,start,start+len(rendered),typedIRManualDigest([]byte(rendered)),max}
    return nil
}

func(s *typedIRPrivateBoundedValueAppendPhysical) finish(out map[string][]byte)error{
    if s==nil||s.program==nil||s.proof==nil||s.program.privateBoundedValueAppend!=s.proof||
        s.proof.program!=s.program||s.proof.planner!=s.planner||len(s.emitted)!=len(s.proof.sites)||len(s.emitted)==0{
        return fmt.Errorf("incomplete actual private bounded append physical receipt")
    }
    proof,err:=s.proof.receipt()
    if err!=nil{return err}
    rows:=[]typedIRPrivateBoundedValueAppendPhysicalRow{}
    for key,want:=range s.proof.sites{
        row,ok:=s.emitted[key]
        max,bound:=typedIRPrivateBoundedValueAppendMaximum(want)
        if !ok||!bound||want.function==nil||row.Function!=want.function.Symbol||row.Instance!=want.function.Instance||
            row.Block!=want.block||row.Index!=want.index||row.GoSpan!=want.instruction.Span||row.MaximumLength!=max||
            row.RustFile==""||row.RustStart<0||row.RustEnd<=row.RustStart||!typedIRManualCanonicalDigest(row.RustSHA256){
            return fmt.Errorf("different actual complete private bounded append rendered site")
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
            return fmt.Errorf("different actual private bounded append Rust byte range")
        }
        ends[row.RustFile]=row.RustEnd
    }
    raw,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        Proof any `json:"proof"`
        PhysicalSites []typedIRPrivateBoundedValueAppendPhysicalRow `json:"physical_sites"`
    }{"go2rust-private-bounded-value-append-physical/v1",proof,rows},"","  ")
    if err!=nil{return err}
    path:="go2rust-private-bounded-value-append.json"
    if _,exists:=out[path];exists{return fmt.Errorf("duplicate actual private bounded append physical receipt")}
    out[path]=append(raw,'\n')
    return nil
}
