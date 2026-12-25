package compiler

// A v1 maintenance source map has two acyclic ownership receipts. The
// inner emitted source map owns every other generated member including
// the maintenance report, but not itself or the outer ownership marker.
// The outer marker owns the map and exactly the same other members. Its
// canonical bytes can therefore be reconstructed from the pinned map,
// without a cycle or an independent editable second authority.
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/version"
	"io"
	"sort"
	"strings"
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
		c.maintenance!=nil||c.finished||len(c.seen)!=0{
		return fmt.Errorf("Rust source mapping requires the actual ordinary v1 maintenance transaction")
	}
	wantSchema:="go2rust-manual-maintenance/v1"
	if archive:=t.p.archiveSource;archive!=nil{
		if archive.compatibility!=nil||archive.graph==nil||archive.graph.checker==nil||archive.graph.checker.c!=t.p.Compiler||archive.root!=t.p.Compiler.root{return fmt.Errorf("different actual archived v1 maintenance source-map transaction")}
		wantSchema=typedIRArchivedMaintenanceSchema
	}
	if t.prior!=nil&&t.prior.Schema!=wantSchema{return fmt.Errorf("different actual prior v1 maintenance source-map profile")}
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

// The v2 envelope algorithm is unchanged. Older diagnostic readers
// reject archive-v1 at their report schema check; the new reader also
// requires the archive marker and exact original counterpart census.
// This is local physical custody, not online module reauthentication.
func typedIRRustSourceMapMaintenanceProfile(m typedIRRustSourceMap,files map[string][]byte)error{
	var header struct{Schema string}
	if err:=json.Unmarshal(files[typedIRManualMaintenancePath],&header);err!=nil{return fmt.Errorf("different actual v1 maintenance source-map receipt")}
	raw,hasArchive:=files["go2rust-ordinary-archive-source.json"]
	if header.Schema=="go2rust-manual-maintenance/v1"&&!hasArchive{
		for _,owner:=range m.Ownership.Files{
			if owner.Role==typedIRProjectCounterpartRole&&strings.HasPrefix(owner.Input,"@modules/"){return fmt.Errorf("ordinary v1 maintenance source map contains archived counterpart without receipt")}
		}
		return nil
	}
	if header.Schema!=typedIRArchivedMaintenanceSchema||!hasArchive{return fmt.Errorf("different actual archived v1 maintenance source-map receipt profile")}
	if _,ok:=files["go2rust-ordinary-archive-compatibility.json"];ok{return fmt.Errorf("archived v1 maintenance source map requires current runtime defaults")}
	var receipt struct{
		Schema,GoModSHA,GoSumSHA string
		Modules []typedIRArchivedModulePin
		Sources []struct{Go,Package,SHA256 string}
	}
	// Archive receipt field spellings are the original exported Go
	// names, not manual-app manifest lowercase keys. Closed decoding,
	// EOF and exact canonical equality reject duplicates, alternate
	// spellings or other noncanonical bytes without a different schema.
	d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
	if err:=d.Decode(&receipt);err!=nil{return err}
	if _,err:=d.Token();err!=io.EOF{return fmt.Errorf("trailing archived maintenance source-map receipt")}
	canonical,err:=json.MarshalIndent(receipt,"","  ")
	if err!=nil||!bytes.Equal(append(canonical,'\n'),raw)||receipt.Schema!="go2rust-ordinary-archive-source/v1"||!typedIRManualCanonicalDigest(receipt.GoModSHA)||!typedIRManualCanonicalDigest(receipt.GoSumSHA)||len(receipt.Modules)==0||len(receipt.Sources)==0{return fmt.Errorf("different canonical archived maintenance source-map receipt")}
	if len(receipt.Modules)>8{return fmt.Errorf("different archived maintenance source-map module census")}
	packages:=map[string]typedIRArchivedModulePin{}
	matched:=map[string]bool{}
	for i,mod:=range receipt.Modules{
		if i>0&&receipt.Modules[i-1].Path>=mod.Path||!wholeExternalPath.MatchString(mod.Path)||!wholeExternalVersion.MatchString(mod.Version)||
			mod.Language!=""&&(!wholeExternalLanguage.MatchString(mod.Language)||!version.IsValid("go"+mod.Language)||version.Compare("go"+mod.Language,"go1.26.3")>0)||
			!typedIRExternalSum(mod.Sum)||!typedIRExternalSum(mod.GoModSum)||len(mod.Packages)==0||len(mod.Packages)>16{return fmt.Errorf("different archived maintenance source-map module identity")}
		for j,pkg:=range mod.Packages{
			if j>0&&mod.Packages[j-1]>=pkg||pkg==""||pkg!=mod.Path&&!strings.HasPrefix(pkg,mod.Path+"/"){return fmt.Errorf("different archived maintenance source-map package census")}
			if _,exists:=packages[pkg];exists{return fmt.Errorf("duplicate archived maintenance source-map package owner")}
			packages[pkg]=mod
		}
	}
	origins:=map[string]typedIRProjectOwnedFile{}
	for _,owner:=range m.Ownership.Files{
		if owner.Role==typedIRProjectCounterpartRole&&strings.HasPrefix(owner.Input,"@modules/"){
			if _,exists:=origins[owner.Input];exists{return fmt.Errorf("duplicate archived maintenance source-map counterpart")}
			origins[owner.Input]=owner
		}
	}
	for _,source:=range receipt.Sources{
		owner,ok:=origins[source.Go]
		if !ok||owner.Owner!=source.Package||owner.InputSHA256!=source.SHA256||!typedIRManualCanonicalDigest(owner.InputSHA256){return fmt.Errorf("different archived maintenance source-map original counterpart")}
		mod,ok:=packages[source.Package]
		if !ok||!strings.HasPrefix(source.Go,"@modules/"+mod.Path+"@"+mod.Version+"/"){return fmt.Errorf("different archived maintenance source-map package owner")}
		matched[source.Package]=true
		delete(origins,source.Go)
	}
	if len(origins)!=0||len(matched)!=len(packages){return fmt.Errorf("incomplete archived maintenance source-map original counterpart census")}
	return nil
}
