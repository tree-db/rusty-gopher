package compiler

// The optional source map is a physical receipt for the final, unchanged
// generated ordinary Rust project. It is not a claim that Rust compiles,
// that any declaration is replaceable, or that a manual asset is generated.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const typedIRRustSourceMapPath = "go2rust-rust-source-map.json"
const typedIRRustSourceMapSchema = "go2rust-rust-source-map/v1"
// The maintenance envelope is a different on-disk reader contract:
// its canonical outer ownership marker is not an inner map member.
const typedIRRustSourceMapMaintenanceSchema = "go2rust-rust-source-map/v2"

type typedIRRustSourceMapUnmapped struct {
	Path string `json:"path"`
	Start int `json:"rust_start"`
	End int `json:"rust_end"`
	Reason string `json:"reason"`
	DeclarationID string `json:"declaration_id,omitempty"`
}

type typedIRRustSourceMap struct {
	Schema string `json:"schema"`
	Scope string `json:"scope"`
	EmittedFunctions int `json:"emitted_functions"`
	Ownership typedIRProjectOwnership `json:"ownership"`
	Files []typedIRRustDiagnosticFile `json:"files"`
	Unmapped []typedIRRustSourceMapUnmapped `json:"unmapped_intervals"`
}

type typedIRRustSourceMapInterval struct {
	fn *IRFunction
	file IRFileID
	path string
	start,end int
	digest string
	rangeRow *typedIRRustDiagnosticRange
	reason,id string
}

type typedIRRustSourceMapCapture struct {
	p *IRProgram
	b *typedIRInstanceBindings
	seen map[*IRFunction]bool
	intervals map[string][]typedIRRustSourceMapInterval
	maintenance *typedIRManualMaintenanceTxn // exact ordinary v1 deferred finalization only
	finished bool
}

func newTypedIRRustSourceMapCapture(p *IRProgram,b *typedIRInstanceBindings)(*typedIRRustSourceMapCapture,error){
	if p==nil||p.Compiler==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		p.Entry==0||len(p.Functions)==0||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
		p.externalPlan!=nil||p.externalValueStartup!=nil||p.externalManualProvider!=nil||
		p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.manualUnsafeRegions!=nil||
		p.Compiler.heapProfileName!=""{
		return nil,fmt.Errorf("Rust source mapping requires the completed ordinary command binding")
	}
	if archive:=p.archiveSource;archive!=nil{
		if archive.graph==nil||archive.graph.checker==nil||archive.graph.checker.c!=p.Compiler||
			archive.root!=p.Compiler.root||archive.cache==""{
			return nil,fmt.Errorf("archived Rust source mapping requires actual ordinary source custody")
		}
		// The fresh explicit v1 archive body profile already authenticates
		// the selected original declaration and independent local hand
		// source; the emitted map adds no new adapter eligibility.
		if p.manualPlan!=nil{
			if archive.compatibility!=nil||p.manualPlan.program!=p||p.manualManifestPath==""||
				!in(archive.root,p.manualPlan.root)||in(archive.cache,p.manualPlan.root)||in(p.manualPlan.root,archive.cache){
				return nil,fmt.Errorf("different actual archived v1 source-map manual ownership")
			}
			if err:=p.recheckManualInput();err!=nil{return nil,err}
		}
	}
	if p.manualPlan!=nil{
		spec,err:=typedIRManualDecode(p.manualPlan.manifest)
		if err!=nil{return nil,err}
		if spec.Schema!="go2rust-manual-adapters/v1"||len(spec.Initializers)!=0||len(spec.Omissions)!=0{
			return nil,fmt.Errorf("Rust source mapping supports only explicit local v1 body ownership")
		}
	}
	return &typedIRRustSourceMapCapture{p:p,b:b,seen:map[*IRFunction]bool{},
		intervals:map[string][]typedIRRustSourceMapInterval{}},nil
}

// Called only beside the actual function emission, before the returned
// bytes are appended to the original counterpart's strings.Builder.
// Keep the emitted interval hash to rejoin the final complete file.
func(c *typedIRRustSourceMapCapture) record(path string,file IRFileID,fn *IRFunction,start int,body string)error{
	if c==nil||c.finished||c.p==nil||c.b==nil||c.b.Program!=c.p||fn==nil||fn.Symbol==0||
		c.p.Function(fn.Symbol)!=fn||fn.File!=file||c.seen[fn]||file==0||int(file)>=len(c.p.Files)||
		start<0||len(body)==0||start>typedIRProjectMaxFileBytes-len(body){
		return fmt.Errorf("different actual Rust source-map function emission")
	}
	original:=c.p.Files[file]
	if original.ID!=file||original.AST==nil||original.Source==nil||
		c.p.fileIDs[original.AST]!=file||path!="src/go/"+strings.TrimSuffix(original.Path,".go")+".rs"{
		return fmt.Errorf("different actual Rust source-map physical counterpart")
	}
	row:=typedIRRustSourceMapInterval{fn:fn,file:file,path:path,start:start,end:start+len(body),
		digest:typedIRManualDigest([]byte(body))}
	actual,err:=typedIRDiagnosticInstanceForFunction(c.b,fn)
	if err==nil{row.id=actual.DeclarationID}
	switch{
	case fn.ManualAdapter!=0:
		// The original Go counterpart contains a generated call bridge,
		// not a generated implementation of this hand-owned body.
		if err!=nil||!actual.ManualOwned||row.id==""{
			return fmt.Errorf("different actual manual Rust source-map owner")
		}
		if actual.GoFile!=original.Path||actual.Span.File!=file||actual.Span.Start<0||
			actual.Span.End<=actual.Span.Start||actual.Span.End>len(original.Source){
			return fmt.Errorf("different actual manual original Rust source-map region")
		}
		row.reason="manual_original_bridge"
		row.rangeRow=&typedIRRustDiagnosticRange{Start:start,End:row.end,DeclarationID:row.id,
			GoFile:original.Path,GoStart:actual.Span.Start,GoEnd:actual.Span.End,
			GoSHA256:typedIRManualDigest(original.Source),Ownership:typedIRRustDiagnosticGeneratedABIBridge}
	case fn.InitOwner:
		row.reason="synthetic_package_initializer"
	case fn.Closure!=0:
		row.reason="synthetic_lexical_frame"
	case err!=nil||fn.Decl==nil||actual.ManualOwned||actual.GoFile!=original.Path||
		actual.Span.File!=file||actual.Span.Start<0||actual.Span.End<=actual.Span.Start||
		actual.Span.End>len(original.Source):
		row.reason="unproved_original_identity"
	default:
		row.rangeRow=&typedIRRustDiagnosticRange{Start:start,End:row.end,DeclarationID:actual.DeclarationID,
			GoFile:original.Path,GoStart:actual.Span.Start,GoEnd:actual.Span.End,
			GoSHA256:typedIRManualDigest(original.Source),Ownership:typedIRRustDiagnosticGeneratedBody}
	}
	previous:=c.intervals[path]
	if len(previous)!=0&&previous[len(previous)-1].end>row.start{
		return fmt.Errorf("overlapping actual Rust source-map function emissions")
	}
	c.seen[fn]=true
	c.intervals[path]=append(previous,row)
	return nil
}

// Bind manually copied files and wrappers only through the actual stock
// v1 manual receipt, exact checked original owner, and actual emitter
// bytes. File-name patterns alone never establish a hand asset.
func(c *typedIRRustSourceMapCapture) manualOrigins(out map[string][]byte)([]typedIRProjectArtifactOrigin,[]typedIRRustDiagnosticFile,[]typedIRRustSourceMapUnmapped,error){
	p,b:=c.p,c.b
	extras:=[]typedIRProjectArtifactOrigin{}
	mapFiles:=[]typedIRRustDiagnosticFile{}
	unmapped:=[]typedIRRustSourceMapUnmapped{}
	raw,hasReceipt:=out["go2rust-manual-adapters.json"]
	if p.manualPlan==nil{
		if hasReceipt||len(p.manualBodies)!=0{return nil,nil,nil,fmt.Errorf("different actual unowned Rust manual assets")}
		return extras,mapFiles,unmapped,nil
	}
	var receipt typedIRManualAssetReceipt
	if !hasReceipt{return nil,nil,nil,fmt.Errorf("missing actual Rust source-map manual receipt")}
	if err:=json.Unmarshal(raw,&receipt);err!=nil{return nil,nil,nil,err}
	if err:=verifyTypedIRManualProgram(p);err!=nil{return nil,nil,nil,err}
	if receipt.Schema!="go2rust-manual-adapters/receipt-v1"||
		receipt.ManifestSHA256!=typedIRManualDigest(p.manualPlan.manifest)||
		len(receipt.Adapters)!=len(p.manualPlan.decls)||len(p.manualBodies)!=len(p.manualPlan.decls){
		return nil,nil,nil,fmt.Errorf("different actual Rust source-map manual receipt roster")
	}
	for _,d:=range p.manualPlan.decls{
		contract,err:=typedIRManualMaintenanceContract(d);if err!=nil{return nil,nil,nil,err}
		var actual *typedIRManualArtifact
		for _,a:=range receipt.Adapters{
			if a!=nil&&a.GoPackage==contract.Package&&a.Function==contract.Function{
				if actual!=nil{return nil,nil,nil,fmt.Errorf("duplicate actual Rust source-map manual receipt")}
				actual=a
			}
		}
		if actual==nil||actual.GoFile!=contract.GoFile||actual.GoSHA256!=contract.GoSHA256||
			actual.GoSignature!=contract.GoSignature||!typedIRRustSourceMapModes(actual.Modes,contract.Modes)||
			actual.InputRustFile!=d.spec.RustFile||actual.RustSHA256!=d.spec.RustSHA256||actual.Role!="manual"{
			return nil,nil,nil,fmt.Errorf("different actual Rust source-map manual owner")
		}
		snapshot,foundSnapshot:=out[actual.SourcePath]
		wrapper,foundWrapper:=out[actual.WrapperPath]
		if !foundSnapshot||!foundWrapper||typedIRManualDigest(snapshot)!=actual.RustSHA256||
			typedIRManualDigest(wrapper)!=actual.WrapperSHA256{
			return nil,nil,nil,fmt.Errorf("different actual Rust source-map manual asset bytes")
		}
		bound:=p.manualBodies[actual.Symbol]
		if bound==nil||bound.decl!=d||bound.function==nil||bound.function.Instance!=actual.Instance||
			bound.bindings!=b||bound.function.ManualAdapter==0{
			return nil,nil,nil,fmt.Errorf("different actual Rust source-map manual body binding")
		}
		var bridge *typedIRRustDiagnosticRange
		for _,row:=range c.intervals[actual.OriginalRust]{
			if row.fn==bound.function&&row.reason=="manual_original_bridge"&&row.id==contract.ID{
				if bridge!=nil||row.rangeRow==nil{return nil,nil,nil,fmt.Errorf("different actual Rust source-map manual counterpart bridge")}
				bridge=row.rangeRow
			}
		}
		if bridge==nil||actual.Span.File!=bound.function.File||actual.Span.Start!=bridge.GoStart||
			actual.Span.End!=bridge.GoEnd{
			return nil,nil,nil,fmt.Errorf("missing exact actual Rust source-map manual counterpart bridge")
		}
		input,err:=filepath.Rel(p.Compiler.root,d.physicalRust)
		if err!=nil||!in(p.Compiler.root,d.physicalRust){return nil,nil,nil,fmt.Errorf("different actual hand source input path")}
		input=filepath.ToSlash(input)
		extras=append(extras,typedIRProjectArtifactOrigin{
			Path:actual.WrapperPath,Role:typedIRProjectManualWrapperRole,Owner:contract.ID,Input:input},
			typedIRProjectArtifactOrigin{Path:actual.SourcePath,Role:typedIRProjectManualSnapshotRole,Owner:contract.ID,Input:input})
		for _,asset:=range []struct{path,role string;body []byte}{
			{actual.WrapperPath,typedIRRustDiagnosticGeneratedABIBridge,wrapper},
			{actual.SourcePath,typedIRRustDiagnosticHandwrittenAdapter,snapshot},
		}{
			file,missing,err:=typedIRRustSourceMapHandFile(asset.path,asset.role,asset.body,*bridge)
			if err!=nil{return nil,nil,nil,err}
			mapFiles=append(mapFiles,file)
			if missing!=nil{unmapped=append(unmapped,*missing)}
		}
	}
	return extras,mapFiles,unmapped,nil
}

// A wrapper and the copied hand implementation are complete actual
// single-owner files in the v1 manual receipt. No source interval is
// inferred from their Rust syntax.
func typedIRRustSourceMapHandFile(path,role string,body []byte,original typedIRRustDiagnosticRange)(typedIRRustDiagnosticFile,*typedIRRustSourceMapUnmapped,error){
	file:=typedIRRustDiagnosticFile{Path:path,SHA256:typedIRManualDigest(body),Ranges:[]typedIRRustDiagnosticRange{}}
	if len(body)==0||!(role==typedIRRustDiagnosticGeneratedABIBridge||role==typedIRRustDiagnosticHandwrittenAdapter){
		return file,nil,fmt.Errorf("different actual manual Rust source-map asset")
	}
	if !typedIRRustSourceMapCoordinateBytes(body){
		return file,&typedIRRustSourceMapUnmapped{Path:path,Start:0,End:len(body),
			Reason:"unsupported_rust_coordinate_encoding",DeclarationID:original.DeclarationID},nil
	}
	original.Start,original.End,original.Ownership=0,len(body),role
	file.Ranges=append(file.Ranges,original)
	return file,nil,nil
}

func typedIRRustSourceMapCoordinateBytes(raw []byte)bool{
	return utf8.Valid(raw)&&!bytes.HasPrefix(raw,[]byte{0xef,0xbb,0xbf})&&!bytes.ContainsRune(raw,'\r')
}

func typedIRRustSourceMapEncode(m typedIRRustSourceMap)([]byte,error){
	raw,err:=json.MarshalIndent(m,"","  ");if err!=nil{return nil,err}
	return append(raw,'\n'),nil
}

func(c *typedIRRustSourceMapCapture) finish(out map[string][]byte,entries []Entry)error{
	if c==nil||c.finished||c.p==nil||len(c.seen)!=len(c.p.Functions)||len(entries)!=len(c.p.Files)-1{
		return fmt.Errorf("incomplete actual Rust source-map emission")
	}
	for _,fn:=range c.p.Functions{if !c.seen[fn]{return fmt.Errorf("missing actual Rust source-map function")}}
	if _,exists:=out[typedIRRustSourceMapPath];exists{return fmt.Errorf("duplicate actual Rust source-map receipt")}
	if c.p.archiveSource!=nil&&(c.maintenance!=nil||len(out["go2rust-ordinary-archive-source.json"])==0){
		return fmt.Errorf("missing actual final archived source receipt before Rust mapping")
	}
	if _,hasMaintenance:=out[typedIRManualMaintenancePath];hasMaintenance!=(c.maintenance!=nil){return fmt.Errorf("different actual maintenance Rust source-map receipt ordering")}
	// Keep the first Cargo diagnostic profile dependency-free. The
	// separate command must authenticate this exact generated pair.
	if !typedIRRustSourceMapCargoPair(out){return fmt.Errorf("different ordinary dependency-free Cargo project")}
	extras,manualFiles,manualUnmapped,err:=c.manualOrigins(out);if err!=nil{return err}
	ownershipRaw,err:=typedIRProjectBuildOwnership(out,entries,extras);if err!=nil{return err}
	ownership,err:=typedIRProjectDecodeOwnership(ownershipRaw);if err!=nil{return err}
	schema:=typedIRRustSourceMapSchema
	if c.maintenance!=nil{schema=typedIRRustSourceMapMaintenanceSchema}
	m:=typedIRRustSourceMap{Schema:schema,Scope:"emitted",EmittedFunctions:len(c.p.Functions),Ownership:ownership,
		Files:manualFiles,Unmapped:manualUnmapped}
	known:=map[string]bool{}
	originals:=map[string]IRFileID{}
	for i,file:=range c.p.Files[1:]{
		if file.ID!=IRFileID(i+1)||file.Source==nil||originals[file.Path]!=0{
			return fmt.Errorf("different actual selected original source-map roster")
		}
		originals[file.Path]=file.ID
	}
	for _,entry:=range entries{
		if known[entry.Rust]{return fmt.Errorf("duplicate actual Rust source-map counterpart")}
		known[entry.Rust]=true
		sourceID:=originals[entry.Go]
		if sourceID==0||
			typedIRManualDigest(c.p.Files[sourceID].Source)!=entry.SHA256{
			return fmt.Errorf("different actual source-map original file")
		}
		raw,ok:=out[entry.Rust]
		if !ok{return fmt.Errorf("missing actual Rust source-map final counterpart bytes")}
		file:=typedIRRustDiagnosticFile{Path:entry.Rust,SHA256:typedIRManualDigest(raw),
			Ranges:[]typedIRRustDiagnosticRange{}}
		exactCoordinates:=typedIRRustSourceMapCoordinateBytes(raw)
		for _,row:=range c.intervals[entry.Rust]{
			if row.file!=sourceID||row.path!=entry.Rust||row.start<0||row.end<=row.start||
				row.end>len(raw)||typedIRManualDigest(raw[row.start:row.end])!=row.digest{
				return fmt.Errorf("different actual Rust source-map final function bytes")
			}
			reason:=row.reason
			if row.rangeRow!=nil{
				if exactCoordinates{
					file.Ranges=append(file.Ranges,*row.rangeRow)
					continue
				}
				reason="unsupported_rust_coordinate_encoding"
			}
			m.Unmapped=append(m.Unmapped,typedIRRustSourceMapUnmapped{Path:entry.Rust,
				Start:row.start,End:row.end,Reason:reason,DeclarationID:row.id})
		}
		m.Files=append(m.Files,file)
	}
	for path:=range c.intervals{
		if !known[path]{return fmt.Errorf("unowned actual Rust source-map function file")}
	}
	sort.Slice(m.Files,func(i,j int)bool{return m.Files[i].Path<m.Files[j].Path})
	sort.Slice(m.Unmapped,func(i,j int)bool{
		a,b:=m.Unmapped[i],m.Unmapped[j]
		if a.Path!=b.Path{return a.Path<b.Path}
		return a.Start<b.Start
	})
	if err:=typedIRRustSourceMapValidate(m);err!=nil{return err}
	raw,err:=typedIRRustSourceMapEncode(m);if err!=nil{return err}
	if len(raw)>typedIRProjectMaxFileBytes{return fmt.Errorf("Rust source-map receipt byte bound")}
	out[typedIRRustSourceMapPath]=raw
	c.finished=true
	return nil
}

func typedIRRustSourceMapCargoPair(out map[string][]byte)bool{
	if string(out["Cargo.toml"])!="[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n"||
		string(out["Cargo.lock"])!="# Generated by go2rust.\nversion = 4\n\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\n"||
		len(out["src/main.rs"])==0{
		return false
	}
	// The fixed ordinary diagnostic crate has no extra Cargo targets,
	// build script, local Cargo config, or alternate toolchain request.
	// The exact ownership receipt alone is not execution authority.
	for name:=range out{
		switch name{
		case "build.rs",".cargo","rust-toolchain","rust-toolchain.toml","src/lib.rs":
			return false
		}
		for _,prefix:=range []string{".cargo/","src/bin/","examples/","tests/","benches/"}{
			if strings.HasPrefix(name,prefix){return false}
		}
	}
	return true
}

type typedIRRustSourceMapBounds struct{start,end int}

func typedIRRustSourceMapValidate(m typedIRRustSourceMap)error{
	if (m.Schema!=typedIRRustSourceMapSchema&&m.Schema!=typedIRRustSourceMapMaintenanceSchema)||(m.Scope!="emitted"&&m.Scope!="legacy_manual_only")||
		m.Files==nil||m.Unmapped==nil||m.Scope=="emitted"&&m.EmittedFunctions<=0||
		m.Scope=="legacy_manual_only"&&m.EmittedFunctions!=0{
		return fmt.Errorf("different Rust source-map schema")
	}
	maintenance:=typedIRRustSourceMapHasMaintenance(m)
	// The new envelope is explicit rather than inferred from a v1 map.
	// The derived legacy hand-only map remains v1 with its existing ledger.
	if m.Schema==typedIRRustSourceMapMaintenanceSchema&&(m.Scope!="emitted"||!maintenance)||
		m.Schema==typedIRRustSourceMapSchema&&m.Scope=="emitted"&&maintenance{
		return fmt.Errorf("different emitted maintenance Rust source-map schema/envelope")
	}
	if err:=typedIRProjectCheckOwnership(m.Ownership);err!=nil{return err}
	owners:=map[string]typedIRProjectOwnedFile{}
	goOwners:=map[string]typedIRProjectOwnedFile{}
	names:=[]string{typedIRRustSourceMapPath}
	expectedFiles:=0
	manualBridgeIDs:=map[string]int{}
	for _,row:=range m.Ownership.Files{
		names=append(names,row.Path);owners[row.Path]=row
		switch row.Role{
		case typedIRProjectCounterpartRole:
			goOwners[row.Input]=row
			expectedFiles++
		case typedIRProjectManualWrapperRole:
			manualBridgeIDs[row.Owner]++
			expectedFiles++
		case typedIRProjectManualSnapshotRole:
			expectedFiles++
		}
	}
	if err:=typedIRProjectPaths(names);err!=nil{return err}
	if len(m.Files)!=expectedFiles{return fmt.Errorf("incomplete Rust source-map owned source roster")}
	bounds:=map[string][]typedIRRustSourceMapBounds{}
	manualBridges:=map[string]int{}
	manualAssets:=map[string]int{}
	manualTargets:=map[string]typedIRRustDiagnosticRange{}
	originalIntervals:=0
	manualTarget:=func(row typedIRRustDiagnosticRange)bool{
		if prior,ok:=manualTargets[row.DeclarationID];ok{
			return prior.GoFile==row.GoFile&&prior.GoSHA256==row.GoSHA256&&
				prior.GoStart==row.GoStart&&prior.GoEnd==row.GoEnd
		}
		manualTargets[row.DeclarationID]=row
		return true
	}
	for i,file:=range m.Files{
		if i>0&&m.Files[i-1].Path>=file.Path{return fmt.Errorf("different Rust source-map file order")}
		owner,ok:=owners[file.Path]
		if !ok||file.SHA256!=owner.SHA256||file.Ranges==nil||
			(owner.Role!=typedIRProjectCounterpartRole&&owner.Role!=typedIRProjectManualWrapperRole&&
				owner.Role!=typedIRProjectManualSnapshotRole){
			return fmt.Errorf("different Rust source-map owned source file")
		}
		if m.Scope=="legacy_manual_only"&&owner.Role==typedIRProjectCounterpartRole&&len(file.Ranges)!=0{
			return fmt.Errorf("legacy Rust source map invented generated body intervals")
		}
		for j,row:=range file.Ranges{
			original,originalOK:=goOwners[row.GoFile]
			if row.Start<0||row.End<=row.Start||int64(row.End)>owner.Bytes||
				(j>0&&file.Ranges[j-1].End>row.Start)||!originalOK||
				row.GoSHA256!=original.InputSHA256||row.GoStart<0||row.GoEnd<=row.GoStart||
				!typedIRProjectIdentity(row.DeclarationID){
				return fmt.Errorf("different Rust source-map original declaration interval")
			}
			switch owner.Role{
			case typedIRProjectCounterpartRole:
				originalIntervals++
				if row.GoFile!=owner.Input||row.GoSHA256!=owner.InputSHA256{
					return fmt.Errorf("different Rust source-map original counterpart")
				}
				switch row.Ownership{
				case typedIRRustDiagnosticGeneratedBody:
					if manualBridgeIDs[row.DeclarationID]!=0{return fmt.Errorf("hand-owned bridge mislabeled generated body")}
				case typedIRRustDiagnosticGeneratedABIBridge:
					if manualBridgeIDs[row.DeclarationID]!=1||!manualTarget(row){return fmt.Errorf("different original Rust manual bridge")}
					manualBridges[row.DeclarationID]++
				default:return fmt.Errorf("different Rust source-map original body role")
				}
			case typedIRProjectManualWrapperRole,typedIRProjectManualSnapshotRole:
				want:=typedIRRustDiagnosticGeneratedABIBridge
				if owner.Role==typedIRProjectManualSnapshotRole{want=typedIRRustDiagnosticHandwrittenAdapter}
				if row.Ownership!=want||row.DeclarationID!=owner.Owner||
					row.Start!=0||int64(row.End)!=owner.Bytes||manualBridgeIDs[row.DeclarationID]!=1||!manualTarget(row){
					return fmt.Errorf("different exact Rust source-map hand asset role")
				}
				manualAssets[file.Path]++
			}
			bounds[file.Path]=append(bounds[file.Path],typedIRRustSourceMapBounds{row.Start,row.End})
		}
	}
	for i,row:=range m.Unmapped{
		if i>0{
			previous:=m.Unmapped[i-1]
			if previous.Path>row.Path||previous.Path==row.Path&&previous.End>row.Start{
				return fmt.Errorf("different Rust source-map unmapped interval order")
			}
		}
		owner,ok:=owners[row.Path]
		if !ok||row.Start<0||row.End<=row.Start||int64(row.End)>owner.Bytes||
			(row.DeclarationID!=""&&!typedIRProjectIdentity(row.DeclarationID)){
			return fmt.Errorf("different Rust source-map unmapped interval")
		}
		switch owner.Role{
		case typedIRProjectCounterpartRole:
			originalIntervals++
			if m.Scope!="emitted"{return fmt.Errorf("legacy Rust source map invented original frame intervals")}
			switch row.Reason{
			case "synthetic_package_initializer","synthetic_lexical_frame","unproved_original_identity":
			case "unsupported_rust_coordinate_encoding":
				if manualBridgeIDs[row.DeclarationID]!=0{manualBridges[row.DeclarationID]++}
			default:return fmt.Errorf("different Rust source-map unmapped function reason")
			}
		case typedIRProjectManualWrapperRole,typedIRProjectManualSnapshotRole:
			if row.Reason!="unsupported_rust_coordinate_encoding"||row.DeclarationID!=owner.Owner||
				row.Start!=0||int64(row.End)!=owner.Bytes{
				return fmt.Errorf("different unmapped exact Rust hand asset role")
			}
			manualAssets[row.Path]++
		default:return fmt.Errorf("different unmapped Rust source-map owner")
		}
		bounds[row.Path]=append(bounds[row.Path],typedIRRustSourceMapBounds{row.Start,row.End})
	}
	if originalIntervals!=m.EmittedFunctions{return fmt.Errorf("different actual emitted Rust function interval census")}
	for id,count:=range manualBridgeIDs{
		if count!=1||m.Scope=="emitted"&&manualBridges[id]!=1{
			return fmt.Errorf("missing exact Rust source-map manual original bridge")
		}
	}
	for _,owner:=range m.Ownership.Files{
		if (owner.Role==typedIRProjectManualWrapperRole||owner.Role==typedIRProjectManualSnapshotRole)&&
			manualAssets[owner.Path]!=1{return fmt.Errorf("missing exact Rust source-map hand asset")}
	}
	for _,rows:=range bounds{
		sort.Slice(rows,func(i,j int)bool{return rows[i].start<rows[j].start})
		for i:=1;i<len(rows);i++{if rows[i-1].end>rows[i].start{return fmt.Errorf("overlapping Rust source-map source intervals")}}
	}
	return nil
}

func typedIRRustSourceMapDecode(raw []byte)(typedIRRustSourceMap,error){
	var m typedIRRustSourceMap
	if len(raw)==0||len(raw)>typedIRProjectMaxFileBytes{return m,fmt.Errorf("missing or oversized Rust source map")}
	d:=json.NewDecoder(bytes.NewReader(raw))
	if err:=typedIRManualJSONValue(d);err!=nil{return m,err}
	if _,err:=d.Token();err!=io.EOF{return m,fmt.Errorf("trailing Rust source-map JSON")}
	d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
	if err:=d.Decode(&m);err!=nil{return m,err}
	if err:=typedIRRustSourceMapValidate(m);err!=nil{return m,err}
	canonical,err:=typedIRRustSourceMapEncode(m)
	if err!=nil||!bytes.Equal(canonical,raw){return m,fmt.Errorf("different canonical Rust source map")}
	return m,nil
}

// Read the exact generated project before a separate diagnostic Cargo
// process. The ownership ledger is an immutable local observation, not
// a signature or permission to execute arbitrary user-provided crates.
// No source path is inferred from a Rust diagnostic or symbol spelling.
func typedIRReadRustSourceMap(dir string)(*typedIRRustSourceMap,map[string][]byte,error){
	actual,err:=typedIRProjectSnapshotDirectory(dir);if err!=nil{return nil,nil,err}
	raw,err:=typedIRProjectReadRegular(filepath.Join(actual,typedIRRustSourceMapPath),-1)
	if err!=nil{return nil,nil,err}
	m,err:=typedIRRustSourceMapDecode(raw);if err!=nil{return nil,nil,err}
	if m.Scope!="emitted"{return nil,nil,fmt.Errorf("source map is not an actual emitted receipt")}
	var files map[string][]byte
	if m.Schema==typedIRRustSourceMapMaintenanceSchema{
		// The v2 map owns every other generated file, including the
		// maintenance report. The outer ownership marker owns the map.
		// Reconstruct the only possible outer marker; never follow an
		// independently edited or weaker second ledger.
		want,err:=typedIRRustSourceMapMaintenanceOwnership(m,raw)
		if err!=nil{return nil,nil,err}
		outerRaw,err:=typedIRProjectReadRegular(filepath.Join(actual,typedIRProjectOwnershipPath),int64(len(want)))
		if err!=nil||!bytes.Equal(want,outerRaw){return nil,nil,fmt.Errorf("different exact maintenance source-map ownership envelope")}
		outer,err:=typedIRProjectDecodeOwnership(outerRaw)
		if err!=nil{return nil,nil,err}
		files,err=typedIRProjectReadInventory(actual,outer,typedIRProjectOwnershipPath,outerRaw)
		if err!=nil{return nil,nil,err}
		if !bytes.Equal(files[typedIRRustSourceMapPath],raw){return nil,nil,fmt.Errorf("maintenance source map changed during inventory read")}
		var header struct{Schema string `json:"schema"`}
		if err=json.Unmarshal(files[typedIRManualMaintenancePath],&header);err!=nil||header.Schema!="go2rust-manual-maintenance/v1"{return nil,nil,fmt.Errorf("different actual ordinary v1 maintenance source-map receipt")}
	}else{
		files,err=typedIRProjectReadInventory(actual,m.Ownership,typedIRRustSourceMapPath,raw)
		if err!=nil{return nil,nil,err}
	}
	if !typedIRRustSourceMapCargoPair(files){return nil,nil,fmt.Errorf("different actual ordinary dependency-free Cargo project")}
	for i:=range m.Files{
		f:=&m.Files[i]
		body,ok:=files[f.Path]
		if !ok||typedIRManualDigest(body)!=f.SHA256{return nil,nil,fmt.Errorf("different actual mapped Rust source bytes")}
		if len(f.Ranges)!=0&&!typedIRRustSourceMapCoordinateBytes(body){return nil,nil,fmt.Errorf("different actual mapped Rust byte coordinates")}
		f.Bytes=body
	}
	return &m,files,nil
}
