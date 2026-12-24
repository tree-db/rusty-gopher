package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
)

func typedIRRustSourceMapModes(a,b []typedIRManualArgMode)bool{
	if len(a)!=len(b){return false}
	for i,v:=range a{if b[i]!=v{return false}}
	return true
}

// Only the historical emitted asset receipt has an untagged IRSpan
// with capitalized JSON field names. Do not use or relax the separate
// lower-case manual input manifest grammar for that emitted receipt.
// Check exact members and duplicate keys before typed decoding (the
// ordinary Go JSON struct decoder otherwise matches fields by case).
func typedIRLegacyManualAssetObject(raw []byte,required,optional []string)(map[string]json.RawMessage,error){
	d:=json.NewDecoder(bytes.NewReader(raw))
	token,err:=d.Token()
	if err!=nil||token!=json.Delim('{'){return nil,fmt.Errorf("invalid legacy manual asset receipt object")}
	allowed:=map[string]bool{}
	for _,key:=range required{allowed[key]=true}
	for _,key:=range optional{allowed[key]=true}
	fields:=map[string]json.RawMessage{}
	for d.More(){
		t,err:=d.Token()
		key,ok:=t.(string)
		if err!=nil||!ok||!allowed[key]||fields[key]!=nil{return nil,fmt.Errorf("duplicate or invalid legacy manual asset receipt key")}
		var value json.RawMessage
		if err:=d.Decode(&value);err!=nil{return nil,err}
		fields[key]=value
	}
	token,err=d.Token()
	if err!=nil||token!=json.Delim('}'){return nil,fmt.Errorf("invalid legacy manual asset receipt object end")}
	if _,err=d.Token();err!=io.EOF{return nil,fmt.Errorf("trailing legacy manual asset receipt object")}
	for _,key:=range required{if fields[key]==nil{return nil,fmt.Errorf("missing legacy manual asset receipt key: %s",key)}}
	return fields,nil
}

func typedIRLegacyManualAssetReceiptKeys(raw []byte)error{
	top,err:=typedIRLegacyManualAssetObject(raw,[]string{
		"schema","manifest_path","manifest_sha256","manual_bodies","generated_concrete_instances","generated_closure_bodies",
		"generated_package_initializers","generated_operations","manual_wrapper_operations","adapters",
	},[]string{"readonly_runtime_path","readonly_runtime_sha256"})
	if err!=nil{return err}
	for _,value:=range top{if bytes.Equal(value,[]byte("null")){return fmt.Errorf("invalid null legacy manual asset receipt value")}}
	var adapters []json.RawMessage
	if err:=json.Unmarshal(top["adapters"],&adapters);err!=nil||adapters==nil{return fmt.Errorf("invalid legacy manual asset receipt adapters")}
	for _,raw:=range adapters{
		adapter,err:=typedIRLegacyManualAssetObject(raw,[]string{
			"module","go_package","go_file","go_sha256","function","go_signature","instance","symbol","span",
			"original_rust","wrapper_path","source_path","input_rust_file","rust_sha256","wrapper_sha256",
			"argument_modes","role","readonly_bytes",
		},nil)
		if err!=nil{return err}
		for key,value:=range adapter{
			// A historical zero-argument adapter may emit a nil Modes
			// slice. The actual typed decoder and contract join still
			// authenticate its argument roster.
			if key!="argument_modes"&&bytes.Equal(value,[]byte("null")){return fmt.Errorf("invalid null legacy manual asset adapter value")}
		}
		span,err:=typedIRLegacyManualAssetObject(adapter["span"],[]string{"File","Start","End"},nil)
		if err!=nil{return err}
		for _,value:=range span{if bytes.Equal(value,[]byte("null")){return fmt.Errorf("invalid null legacy original source span")}}
	}
	return nil
}

// Older active v1 maintained outputs already contain exact hand asset
// ownership, checked original declaration intervals in the emitted
// adapter receipt, and the stable original contract in the maintenance
// report. They do not contain any original generated Rust intervals.
// Recover only the exact, single-owner wrapper and hand snapshot.
func typedIRReadLegacyManualRustSourceMap(dir string)(*typedIRRustSourceMap,map[string][]byte,error){
	files,err:=typedIRProjectReadPrevious(dir)
	if err!=nil{return nil,nil,err}
	if _,exists:=files[typedIRRustSourceMapPath];exists{return nil,nil,fmt.Errorf("legacy diagnostic profile cannot replace an existing source map")}
	if !typedIRRustSourceMapCargoPair(files){return nil,nil,fmt.Errorf("different legacy ordinary dependency-free Cargo project")}
	ownership,err:=typedIRProjectDecodeOwnership(files[typedIRProjectOwnershipPath]);if err!=nil{return nil,nil,err}
	maintenance,err:=typedIRMaintenanceDecode(files[typedIRManualMaintenancePath]);if err!=nil{return nil,nil,err}
	if maintenance.Schema!="go2rust-manual-maintenance/v1"||maintenance.ManualBodies<=0||
		maintenance.ManualManifestSHA256==""{
		return nil,nil,fmt.Errorf("legacy source map requires an active v1 manual maintenance receipt")
	}
	raw:=files["go2rust-manual-adapters.json"]
	if err:=typedIRLegacyManualAssetReceiptKeys(raw);err!=nil{return nil,nil,err}
	d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
	var receipt typedIRManualAssetReceipt
	if err:=d.Decode(&receipt);err!=nil{return nil,nil,err}
	if receipt.Schema!="go2rust-manual-adapters/receipt-v1"||
		receipt.ManifestSHA256!=maintenance.ManualManifestSHA256||
		receipt.ManualBodies!=maintenance.ManualBodies||len(receipt.Adapters)!=maintenance.ManualBodies||
		!typedIRProjectRelative(receipt.ManifestPath){
		return nil,nil,fmt.Errorf("different actual legacy manual adapter receipt")
	}
	m:=typedIRRustSourceMap{Schema:typedIRRustSourceMapSchema,Scope:"legacy_manual_only",Ownership:ownership,
		Files:[]typedIRRustDiagnosticFile{},Unmapped:[]typedIRRustSourceMapUnmapped{}}
	owners:=map[string]typedIRProjectOwnedFile{}
	contracts:=map[string]typedIRManualMaintenanceRow{}
	counterparts:=0
	for _,owner:=range ownership.Files{
		owners[owner.Path]=owner
		if owner.Role==typedIRProjectCounterpartRole{
			counterparts++
			// No original function interval is known from this older
			// generated counterpart. Leave the entire file unmapped.
			m.Files=append(m.Files,typedIRRustDiagnosticFile{Path:owner.Path,SHA256:owner.SHA256,
				Ranges:[]typedIRRustDiagnosticRange{}})
		}
	}
	for _,row:=range maintenance.Declarations{
		if row.Ownership=="manual"{
			if _,exists:=contracts[row.ID];exists{return nil,nil,fmt.Errorf("duplicate legacy manual stable owner")}
			contracts[row.ID]=row
		}
	}
	if len(contracts)!=maintenance.ManualBodies{return nil,nil,fmt.Errorf("different legacy stable manual owner roster")}
	seen:=map[string]bool{}
	symbols:=map[IRSymbolID]bool{}
	instances:=map[IRInstanceID]bool{}
	physicalFiles:=map[string]IRFileID{}
	fileIDs:=map[IRFileID]string{}
	readonly:=false
	for _,actual:=range receipt.Adapters{
		if actual==nil{return nil,nil,fmt.Errorf("missing legacy manual adapter owner")}
		id:="go.func/v1:"+actual.GoPackage+"#"+actual.Function
		row,ok:=contracts[id]
		original,originalOK:=owners[actual.OriginalRust]
		wrapper,wrapperOK:=owners[actual.WrapperPath]
		snapshot,snapshotOK:=owners[actual.SourcePath]
		if !ok||seen[id]||!originalOK||!wrapperOK||!snapshotOK||
			actual.Symbol==0||symbols[actual.Symbol]||actual.Instance==0||instances[actual.Instance]||
			actual.Span.File==0||int(actual.Span.File)>counterparts||actual.Span.Start<0||actual.Span.End<=actual.Span.Start||
			actual.Role!="manual"||actual.GoPackage!=row.Package||actual.Function!=row.Function||
			actual.GoFile!=row.GoFile||actual.GoSHA256!=row.GoSHA256||actual.GoSignature!=row.GoSignature||
			!typedIRRustSourceMapModes(actual.Modes,row.Modes)||
			actual.OriginalRust!=row.Counterpart||actual.WrapperPath!=row.WrapperPath||
			actual.SourcePath!=row.SnapshotPath||actual.RustSHA256!=row.RustSHA256||
			!typedIRProjectRelative(actual.InputRustFile)||
			filepath.ToSlash(filepath.Join(filepath.Dir(receipt.ManifestPath),filepath.FromSlash(actual.InputRustFile)))!=row.RustInput||
			original.Role!=typedIRProjectCounterpartRole||original.Owner!=row.Package||
			original.Input!=row.GoFile||original.InputSHA256!=row.GoSHA256||
			wrapper.Role!=typedIRProjectManualWrapperRole||wrapper.Owner!=id||wrapper.Input!=row.RustInput||
			wrapper.SHA256!=actual.WrapperSHA256||wrapper.InputSHA256!=actual.RustSHA256||
			snapshot.Role!=typedIRProjectManualSnapshotRole||snapshot.Owner!=id||snapshot.Input!=row.RustInput||
			snapshot.SHA256!=actual.RustSHA256||snapshot.InputSHA256!=actual.RustSHA256{
			return nil,nil,fmt.Errorf("different actual legacy checked manual owner and physical assets")
		}
		hasReadonly:=false
		for _,mode:=range row.Modes{if mode==typedIRManualVisibleBytesArg{hasReadonly=true}}
		if actual.NeedsReadOnlyBytes!=hasReadonly{return nil,nil,fmt.Errorf("different legacy manual readonly ABI")}
		readonly=readonly||hasReadonly
		if prior,ok:=physicalFiles[row.GoFile];ok&&prior!=actual.Span.File{return nil,nil,fmt.Errorf("different actual legacy original physical file")}
		if prior,ok:=fileIDs[actual.Span.File];ok&&prior!=row.GoFile{return nil,nil,fmt.Errorf("different actual legacy original file identity")}
		physicalFiles[row.GoFile]=actual.Span.File;fileIDs[actual.Span.File]=row.GoFile
		seen[id]=true;symbols[actual.Symbol]=true;instances[actual.Instance]=true
		originalRange:=typedIRRustDiagnosticRange{DeclarationID:id,GoFile:row.GoFile,
			GoStart:actual.Span.Start,GoEnd:actual.Span.End,GoSHA256:row.GoSHA256}
		for _,asset:=range []struct{path,role string}{
			{actual.WrapperPath,typedIRRustDiagnosticGeneratedABIBridge},
			{actual.SourcePath,typedIRRustDiagnosticHandwrittenAdapter},
		}{
			body,ok:=files[asset.path]
			if !ok||typedIRManualDigest(body)!=owners[asset.path].SHA256{
				return nil,nil,fmt.Errorf("different actual legacy source-map physical bytes")
			}
			file,missing,err:=typedIRRustSourceMapHandFile(asset.path,asset.role,body,originalRange)
			if err!=nil{return nil,nil,err}
			file.Bytes=body
			m.Files=append(m.Files,file)
			if missing!=nil{m.Unmapped=append(m.Unmapped,*missing)}
		}
	}
	if len(seen)!=len(contracts){return nil,nil,fmt.Errorf("incomplete actual legacy manual adapter owner roster")}
	if readonly{
		owner,ok:=owners[receipt.ReadOnlyRuntimePath]
		if !ok||owner.Role!=typedIRProjectGeneratedRole||owner.SHA256!=receipt.ReadOnlyRuntimeSHA256||
			typedIRManualDigest(files[receipt.ReadOnlyRuntimePath])!=receipt.ReadOnlyRuntimeSHA256{
			return nil,nil,fmt.Errorf("different actual legacy manual readonly runtime")
		}
	}else if receipt.ReadOnlyRuntimePath!=""||receipt.ReadOnlyRuntimeSHA256!=""{
		return nil,nil,fmt.Errorf("unexpected legacy manual readonly runtime")
	}
	sort.Slice(m.Files,func(i,j int)bool{return m.Files[i].Path<m.Files[j].Path})
	sort.Slice(m.Unmapped,func(i,j int)bool{
		a,b:=m.Unmapped[i],m.Unmapped[j]
		if a.Path!=b.Path{return a.Path<b.Path}
		return a.Start<b.Start
	})
	if err:=typedIRRustSourceMapValidate(m);err!=nil{return nil,nil,err}
	for i:=range m.Files{
		file:=&m.Files[i]
		body,ok:=files[file.Path]
		if !ok||typedIRManualDigest(body)!=file.SHA256{return nil,nil,fmt.Errorf("different legacy Rust source-map snapshot")}
		file.Bytes=body
	}
	return &m,files,nil
}
