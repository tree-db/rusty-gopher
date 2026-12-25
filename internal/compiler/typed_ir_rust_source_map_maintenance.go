package compiler

// A v1 maintenance source map has two acyclic ownership receipts. The
// inner emitted source map owns every other generated member including
// the maintenance report, but not itself or the outer ownership marker.
// The outer marker owns the map and exactly the same other members. Its
// canonical bytes can therefore be reconstructed from the pinned map,
// without a cycle or an independent editable second authority.
import (
	"bytes"
	"fmt"
	"sort"
)

func typedIRRustSourceMapHasMaintenance(m typedIRRustSourceMap) bool {
	for _,row:=range m.Ownership.Files{
		if row.Path==typedIRManualMaintenancePath{return true}
	}
	return false
}

func typedIRRustSourceMapMaintenanceOwnership(m typedIRRustSourceMap,raw []byte)([]byte,error){
	if m.Schema!=typedIRRustSourceMapMaintenanceSchema||m.Scope!="emitted"||!typedIRRustSourceMapHasMaintenance(m){
		return nil,fmt.Errorf("missing actual emitted maintenance source-map receipt")
	}
	if err:=typedIRRustSourceMapValidate(m);err!=nil{return nil,err}
	canonical,err:=typedIRRustSourceMapEncode(m)
	if err!=nil||!bytes.Equal(canonical,raw){
		return nil,fmt.Errorf("different exact maintenance source-map bytes")
	}
	outer:=typedIRProjectOwnership{Schema:m.Ownership.Schema,
		Files:append([]typedIRProjectOwnedFile(nil),m.Ownership.Files...)}
	outer.Files=append(outer.Files,typedIRProjectOwnedFile{Path:typedIRRustSourceMapPath,
		Role:typedIRProjectGeneratedRole,Owner:"compiler",Bytes:int64(len(raw)),SHA256:typedIRManualDigest(raw)})
	sort.Slice(outer.Files,func(i,j int)bool{return outer.Files[i].Path<outer.Files[j].Path})
	if err=typedIRProjectCheckOwnership(outer);err!=nil{return nil,err}
	return typedIRProjectEncodeOwnership(outer)
}

// The candidate retains its original explicit v1 plan and checked source
// contract even when the generated candidate has no active hand bodies.
// Reject later maintenance schemas and source/effect modes instead of
// silently mapping an expanded ABI or pretending candidate promotion.
func(t *typedIRManualMaintenanceTxn) attachRustSourceMap(c *typedIRRustSourceMapCapture)error{
	if t==nil||!t.opts.Enabled||t.p==nil||c==nil||c.p!=t.p||c.b==nil||c.b.Program!=t.p||
		c.maintenance!=nil||c.finished||len(c.seen)!=0||
		t.prior!=nil&&t.prior.Schema!="go2rust-manual-maintenance/v1"{
		return fmt.Errorf("Rust source mapping requires the actual ordinary v1 maintenance transaction")
	}
	if t.original==nil&&(t.p.manualPlan!=nil||t.candidate!=nil||t.manualSHA!=""){
		return fmt.Errorf("maintenance source map lacks the original manual selection transaction")
	}
	if t.original!=nil{
		if t.original.program!=t.p||t.manualSHA!=typedIRManualDigest(t.original.manifest){
			return fmt.Errorf("different original manual source-map maintenance selection")
		}
		spec,err:=typedIRManualDecode(t.original.manifest)
		if err!=nil{return err}
		if spec.Schema!="go2rust-manual-adapters/v1"||len(spec.Initializers)!=0||len(spec.Omissions)!=0{
			return fmt.Errorf("Rust source mapping requires the original explicit ordinary v1 manual selection")
		}
	}
	c.maintenance=t
	return nil
}
