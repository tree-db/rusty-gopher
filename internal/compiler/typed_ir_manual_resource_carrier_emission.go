package compiler

// Physical emitted Rust ranges for the actual checked readonly record
// carrier. These are captured from existing ordinary instruction and
// terminator emission, not a second renderer or inferred source pattern.
// The old scalar-only route has no additional capture or receipt.
import (
    "fmt"
    "reflect"
    "sort"
)

type typedIRManualResourceCarrierPhysicalSite struct{
    typedIRManualResourceCarrierSite
    CallerRustSymbol string `json:"caller_rust_symbol"`
    RustFile string `json:"rust_file"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
    Terminator bool `json:"terminator,omitempty"`
}

type typedIRManualResourceCarrierPhysicalState struct{
    program *preparedTypedIRDependencyCapsules
    carrier *typedIRManualResourceCarriers
    expected map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierSite
    emitted map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierPhysicalSite
}

func newTypedIRManualResourceCarrierPhysical(r *preparedTypedIRDependencyCapsules)(*typedIRManualResourceCarrierPhysicalState,error){
    if r==nil||r.program==nil{return nil,fmt.Errorf("missing actual resource carrier output owner")}
    if r.resource==nil{return nil,nil}
    if r.resource.spec.ViewCarrierMode==""{
        if r.resource.use!=nil&&r.resource.use.views!=nil&&r.resource.use.views.carriers!=nil{
            return nil,fmt.Errorf("unowned actual local record resource carrier")
        }
        return nil,nil
    }
    if r.resource.use==nil||r.resource.use.views==nil{return nil,fmt.Errorf("missing actual resource view proof")}
    carrier:=r.resource.use.views.carriers
    if r.resource.spec.ViewCarrierMode!=typedIRManualResourceLocalRecordViewMode||carrier==nil||
        r.resource!=r.program.manualResourcePlan||len(carrier.receipt.Sites)==0{
        return nil,fmt.Errorf("different actual readonly local record resource carrier")
    }
    state:=&typedIRManualResourceCarrierPhysicalState{program:r,carrier:carrier,
        expected:map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierSite{},
        emitted:map[typedIRDependencyCapsuleSiteKey]typedIRManualResourceCarrierPhysicalSite{}}
    p:=r.program
    for _,row:=range carrier.receipt.Sites{
        fn:=p.Function(row.Function)
        if fn==nil||fn.Symbol!=row.Function||fn.Instance!=row.Instance||row.Role==""||
            row.Block==0||int(row.Block)>=len(fn.Blocks)||fn.Blocks[row.Block].ID!=row.Block||row.Index<0{
            return nil,fmt.Errorf("different actual selected carrier original function/block")
        }
        block:=fn.Blocks[row.Block]
        if row.Index>len(block.Instrs){return nil,fmt.Errorf("different actual selected resource carrier instruction")}
        span:=block.Term.Span
        if row.Index==len(block.Instrs){
            if row.Role!="return_local_record_view"||block.Term.Kind!=IRReturn{
                return nil,fmt.Errorf("different actual resource carrier terminator")
            }
        }else{
            span=block.Instrs[row.Index].Span
            if row.Role=="return_local_record_view"{return nil,fmt.Errorf("different actual resource carrier return site")}
        }
        if span!=row.GoSpan||span.File==0||int(span.File)>=len(p.Files)||
            p.Files[span.File].Source==nil||span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source)||
            p.Files[span.File].Path!=row.GoFile||typedIRManualDigest(p.Files[span.File].Source)!=row.GoSHA256{
            return nil,fmt.Errorf("different actual selected resource carrier physical original source")
        }
        key:=typedIRDependencyCapsuleSiteKey{row.Function,row.Block,row.Index}
        if _,ok:=state.expected[key];ok{return nil,fmt.Errorf("duplicate actual selected carrier instruction or terminator")}
        state.expected[key]=row
    }
    return state,nil
}

func(s *typedIRManualResourceCarrierPhysicalState) contains(f *IRFunction)bool{
    if s==nil||f==nil{return false}
    for key:=range s.expected{if key.caller==f.Symbol{return true}}
    return false
}

func(s *typedIRManualResourceCarrierPhysicalState) record(c *typedIRDependencyCapsuleCallEmission,e irRustEmitter,
    block IRBlockID,index int,span IRSpan,term bool,relative int,rendered string)error{
    if s==nil{return nil}
    if c==nil||s.program!=c.program||c.program.carrierPhysical!=s||e.p!=s.program.program||e.fn==nil||
        c.function!=e.fn||c.file!=e.fn.File||c.rustSymbol!=e.unqualified(e.fn.Symbol)||
        e.interfaces!=s.program.planner||!s.program.started||s.program.finished||
        block==0||int(block)>=len(e.fn.Blocks)||relative<0{
        return fmt.Errorf("different actual resource carrier physical emission owner")
    }
    key:=typedIRDependencyCapsuleSiteKey{e.fn.Symbol,block,index}
    want,ok:=s.expected[key]
    if !ok{return nil}
    if want.Function!=e.fn.Symbol||want.Instance!=e.fn.Instance||want.GoSpan!=span||
        term!=(index==len(e.fn.Blocks[block].Instrs))||rendered==""{
        return fmt.Errorf("different actual emitted resource carrier operation")
    }
    if _,ok:=s.emitted[key];ok{return fmt.Errorf("duplicate actual emitted resource carrier operation")}
    rustFile,err:=typedIRDependencyCapsuleRustPath(e.p,c.file);if err!=nil{return err}
    start:=c.functionStart+relative
    s.emitted[key]=typedIRManualResourceCarrierPhysicalSite{want,c.rustSymbol,rustFile,start,
        start+len(rendered),typedIRManualDigest([]byte(rendered)),term}
    return nil
}

func(s *typedIRManualResourceCarrierPhysicalState) receipt()([]typedIRManualResourceCarrierPhysicalSite,error){
    if s==nil||s.program==nil||s.carrier==nil||s.program.carrierPhysical!=s||
        len(s.expected)!=len(s.emitted)||len(s.expected)!=len(s.carrier.receipt.Sites){
        return nil,fmt.Errorf("incomplete actual resource carrier physical receipt")
    }
    rows:=[]typedIRManualResourceCarrierPhysicalSite{}
    for _,want:=range s.carrier.receipt.Sites{
        key:=typedIRDependencyCapsuleSiteKey{want.Function,want.Block,want.Index}
        a,ok:=s.emitted[key]
        if !ok||s.expected[key]!=want||a.typedIRManualResourceCarrierSite!=want||a.CallerRustSymbol==""||
            a.RustFile==""||a.RustStart<0||a.RustEnd<=a.RustStart||!typedIRManualCanonicalDigest(a.RustSHA256)||
            a.Terminator!=(want.Role=="return_local_record_view"){
            return nil,fmt.Errorf("different actual ordered carrier physical result")
        }
        rows=append(rows,a)
    }
    return rows,nil
}

func(r *preparedTypedIRDependencyCapsules) verifyCarrierPhysical(out map[string][]byte)error{
    now,err:=newTypedIRManualResourceCarrierPhysical(r);if err!=nil{return err}
    old:=r.carrierPhysical
    if now==nil{if old!=nil{return fmt.Errorf("unowned emitted resource carrier receipt")};return nil}
    if old==nil||old.program!=r||old.carrier!=now.carrier||!reflect.DeepEqual(old.expected,now.expected){
        return fmt.Errorf("different actual final carrier physical site census")
    }
    rows,err:=old.receipt();if err!=nil{return err}
    sort.Slice(rows,func(i,j int)bool{
        if rows[i].RustFile!=rows[j].RustFile{return rows[i].RustFile<rows[j].RustFile}
        return rows[i].RustStart<rows[j].RustStart
    })
    ends:=map[string]int{}
    for _,row:=range rows{
        raw,ok:=out[row.RustFile]
        if !ok||row.RustStart<ends[row.RustFile]||row.RustEnd>len(raw)||
            typedIRManualDigest(raw[row.RustStart:row.RustEnd])!=row.RustSHA256{
            return fmt.Errorf("different actual resource carrier emitted byte range")
        }
        ends[row.RustFile]=row.RustEnd
    }
    return nil
}
