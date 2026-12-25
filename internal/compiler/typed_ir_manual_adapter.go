package compiler

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Explicit user-selected LOCAL source function body replacements.
// Nothing here changes the graph, records a standard import, admits a
// dependency, or selects an adapter by matching a body. F owns the
// later separately verified manual graph/IR operation and module writer.
//
//go:embed runtime/go_manual_readonly.rs
var typedIRManualReadOnlyRuntime []byte

//go:embed runtime/go_manual_receiver.rs
var typedIRManualReceiverRuntime []byte

//go:embed runtime/go_manual_results.rs
var typedIRManualResultRuntime []byte

const typedIRManualBodylessSchema = "go2rust-manual-bodyless-adapters/v1"

type typedIRManualArgMode string

const (
	typedIRManualValueArg typedIRManualArgMode = "value"
	typedIRManualVisibleBytesArg typedIRManualArgMode = "readonly_visible_bytes"
)

type typedIRManualEntry struct {
	Package string `json:"package"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Function string `json:"function"`
	RustFile string `json:"rust_file"`
	RustSHA256 string `json:"rust_sha256"`
	Args []typedIRManualArgMode `json:"args"`
	Results []typedIRManualResultMode `json:"results,omitempty"`
	ReceiverType string `json:"receiver_type,omitempty"`
	ReceiverMode string `json:"receiver_mode,omitempty"`
}

type typedIRManualManifest struct {
	Schema string `json:"schema"`
	Adapters []typedIRManualEntry `json:"adapters"`
	Initializers []typedIRManualInitializerEntry `json:"initializers,omitempty"`
	Omissions []typedIRManualOmissionEntry `json:"omissions,omitempty"`
}

type typedIRManualDecl struct {
	program *IRProgram
	spec typedIRManualEntry
	id int
	pkg *Package
	file IRFileID
	origin *types.Func
	decl *ast.FuncDecl
	signature *types.Signature
	receiver *types.Named
	freshResult *typedIRManualFreshResultSourceProof // explicit v6 only, original checked source ownership, never provider authority
	foreignBodyless *typedIRSelectedBodylessReceipt // explicit separately authenticated originally bodyless source
	lifecycle *typedIROwnedV7Operation // explicit prebound v7 owned resource only
	physicalRust string
	rust []byte
}

type typedIRManualPlan struct {
	program *IRProgram
	root string
	manifest []byte
	bodylessOnly bool // distinct explicit selected-source ABI; never inferred from nil Body
	decls []*typedIRManualDecl
	byOrigin map[*types.Func]*typedIRManualDecl
	initializers []*typedIRManualInitializerDecl
	byInitializer map[*types.Initializer]*typedIRManualInitializerDecl
	omissions []typedIRManualOmissionEntry // exact explicit original declaration omission entries, manifest order
	ownedV7 *typedIROwnedV7Input
}

// A user manifest must be unambiguous. encoding/json by itself accepts
// duplicate object keys. Check structural keys first, then use the
// closed schema with unknown fields rejected.
func typedIRManualJSONValue(d *json.Decoder) error {
	t, err := d.Token()
	if err != nil { return err }
	delimiter, ok := t.(json.Delim)
	if !ok { return nil }
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			if err != nil { return err }
			key, ok := k.(string)
			if !ok || key != strings.ToLower(key) || seen[key] {
				return fmt.Errorf("duplicate or invalid manual adapter key")
			}
			seen[key] = true
			if err := typedIRManualJSONValue(d); err != nil { return err }
		}
		end, err := d.Token()
		if err != nil { return err }
		if end != json.Delim('}') { return fmt.Errorf("invalid manual adapter object") }
	case '[':
		for d.More() {
			if err := typedIRManualJSONValue(d); err != nil { return err }
		}
		end, err := d.Token()
		if err != nil { return err }
		if end != json.Delim(']') { return fmt.Errorf("invalid manual adapter array") }
	default:
		return fmt.Errorf("invalid manual adapter JSON delimiter")
	}
	return nil
}

func typedIRManualDecode(raw []byte) (typedIRManualManifest, error) {
	var m typedIRManualManifest
	check := json.NewDecoder(bytes.NewReader(raw))
	if err := typedIRManualJSONValue(check); err != nil { return m, err }
	if _, err := check.Token(); err != io.EOF { return m, fmt.Errorf("trailing manual adapter JSON") }
	// encoding/json matches struct fields case-insensitively, including
	// Unicode case-fold equivalents. Check the exact supported spellings
	// in the raw object and each kind of entry before decoding the struct.
	var fields map[string]json.RawMessage
	if err:=json.Unmarshal(raw,&fields);err!=nil{return m,err}
	var schema string
	if err:=json.Unmarshal(fields["schema"],&schema);err!=nil{return m,err}
	resultRows:=0
	for key,data:=range fields{
		switch key{
		case "schema":
		case "adapters","initializers","omissions":
			var entries []map[string]json.RawMessage
			if err:=json.Unmarshal(data,&entries);err!=nil{return m,err}
			for _,entry:=range entries{
				for field:=range entry{
					switch field{
					case "package","go_file","go_sha256":
					case "rust_file","rust_sha256":
						if key=="omissions"{return m,fmt.Errorf("invalid manual adapter field spelling")}
					case "function":
						if key=="initializers"{return m,fmt.Errorf("invalid manual adapter field spelling")}
					case "args":
						if key!="adapters"{return m,fmt.Errorf("invalid manual adapter field spelling")}
					case "results":
						if key!="adapters"||schema!="go2rust-manual-adapters/v6"{return m,fmt.Errorf("invalid explicit manual result field")}
						var modes []typedIRManualResultMode
						if err:=json.Unmarshal(entry[field],&modes);err!=nil||len(modes)!=2||modes[0]!=typedIRManualOwnedFreshBytesResult||modes[1]!=typedIRManualCheckedErrorResult{return m,fmt.Errorf("invalid explicit ordered fresh bytes and checked error result modes")}
						resultRows++
					case "variable":
						if key!="initializers"{return m,fmt.Errorf("invalid manual adapter field spelling")}
					case "receiver_type":
						if key!="omissions"&&(key!="adapters"||(schema!="go2rust-manual-adapters/v4"&&schema!="go2rust-manual-adapters/v5")){return m,fmt.Errorf("invalid manual adapter receiver field")}
					case "receiver_mode":
						if key!="adapters"||(schema!="go2rust-manual-adapters/v4"&&schema!="go2rust-manual-adapters/v5"){return m,fmt.Errorf("invalid manual adapter receiver field")}
					case "pointer":
						if key!="omissions"{return m,fmt.Errorf("invalid manual adapter field spelling")}
					default:
						return m,fmt.Errorf("invalid manual adapter field spelling")
					}
				}
				if key=="adapters"&&(schema=="go2rust-manual-adapters/v4"||schema=="go2rust-manual-adapters/v5"){
					name,hasType:=entry["receiver_type"];mode,hasMode:=entry["receiver_mode"]
					if hasType!=hasMode{return m,fmt.Errorf("method adapter needs paired explicit receiver identity and mode")}
					if hasType{
						var receiverType,receiverMode *string
						if err:=json.Unmarshal(name,&receiverType);err!=nil||receiverType==nil||!token.IsIdentifier(*receiverType)||*receiverType=="_"{return m,fmt.Errorf("invalid explicit manual receiver type")}
						if err:=json.Unmarshal(mode,&receiverMode);err!=nil||receiverMode==nil||(*receiverMode!=typedIRManualValueReceiverMode&&(schema!="go2rust-manual-adapters/v5"||*receiverMode!=typedIRManualPointerReceiverMode)){return m,fmt.Errorf("invalid explicit manual receiver mode")}
					}
				}
				if key=="omissions"{
					// Every declaration identity field is explicit; null or
					// absent fields must not silently supply a zero receiver.
					if len(entry)!=6{return m,fmt.Errorf("incomplete explicit manual omission identity")}
					for _,field:=range []string{"package","go_file","go_sha256","function","receiver_type"}{
						var value *string
						if err:=json.Unmarshal(entry[field],&value);err!=nil||value==nil{return m,fmt.Errorf("invalid explicit manual omission identity")}
					}
					var pointer *bool
					if err:=json.Unmarshal(entry["pointer"],&pointer);err!=nil||pointer==nil{return m,fmt.Errorf("invalid explicit manual omission receiver")}
				}
			}
		default:
			return m,fmt.Errorf("invalid manual adapter field spelling")
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil { return m, err }
	// Earlier manifest versions never admit a field introduced by a
	// later version, even if the proposed value is null or empty.
	_,hasOmissions:=fields["omissions"]
	switch m.Schema{
	case "go2rust-manual-adapters/v1":
		if _,exists:=fields["initializers"];exists||len(m.Initializers)!=0||len(m.Adapters)==0||hasOmissions||len(m.Omissions)!=0{
			return m,fmt.Errorf("expected explicit nonempty go2rust-manual-adapters/v1 manifest")
		}
	case "go2rust-manual-adapters/v2":
		if len(m.Initializers)==0||hasOmissions||len(m.Omissions)!=0{
			return m,fmt.Errorf("expected explicit v2 nonempty initializer entries")
		}
	case "go2rust-manual-adapters/v3":
		if len(m.Omissions)==0||(len(m.Adapters)==0&&len(m.Initializers)==0){
			return m,fmt.Errorf("expected explicit v3 manual entries and nonempty declaration omissions")
		}
	case "go2rust-manual-adapters/v4","go2rust-manual-adapters/v5":
		if _,exists:=fields["initializers"];exists||len(m.Initializers)!=0||len(m.Adapters)==0||hasOmissions||len(m.Omissions)!=0{return m,fmt.Errorf("expected explicit nonempty v4/v5 ordinary body entries without initializer/omission fields")}
	case "go2rust-manual-adapters/v6":
		if _,exists:=fields["initializers"];exists||len(m.Initializers)!=0||len(m.Adapters)==0||hasOmissions||len(m.Omissions)!=0||resultRows==0{return m,fmt.Errorf("expected explicit v6 receiverless result-mode body entries, with at least one fresh bytes/error result pair and no initializer/omission fields")}
	case typedIRManualBodylessSchema:
		if _,exists:=fields["initializers"];exists||hasOmissions||len(m.Initializers)!=0||len(m.Omissions)!=0||len(m.Adapters)==0||resultRows!=0{return m,fmt.Errorf("expected explicit bodyless adapters without initializer or omission fields")}
	default:
		return m,fmt.Errorf("expected explicit ordinary manual body, initializer, omission, receiver, mediated result or separate selected-source bodyless adapter schema")
	}
	return m, nil
}

func typedIRManualRelative(name, extension string) bool {
	return name != "" && !path.IsAbs(name) && path.Clean(name) == name &&
		name != "." && name != ".." && !strings.HasPrefix(name, "../") &&
		!strings.ContainsAny(name, "\\:\r\n\x00") && path.Ext(name) == extension
}

func typedIRManualDigest(raw []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}
func typedIRManualCanonicalDigest(s string) bool {
	if len(s) != 64 || strings.ToLower(s) != s { return false }
	_, err := hex.DecodeString(s)
	return err == nil
}

// Only ordinary owned value carriers in the first manually-owned ABI.
// In particular, a nested reference-bearing field is not "value"
// merely because the outer Go object is a struct or array. Strings
// are the existing independent raw-byte Go string value carrier.
// Generic nominal layouts, uintptr, complex, opaque/dynamic values,
// pointer-bearing fields and mutable slice values are not admitted.
func typedIRManualValueType(t types.Type, active map[types.Type]bool) bool {
	if t == nil { return false }
	t = types.Unalias(t)
	if active[t] { return false }
	active[t] = true
	defer delete(active, t)
	switch x := t.(type) {
	case *types.Named:
		return typedIRParamLen(x.TypeParams()) == 0 &&
			typedIRManualValueType(x.Underlying(), active)
	case *types.Basic:
		switch x.Kind() {
		case types.Bool, types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
			types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
			types.Float32, types.Float64, types.String:
			return true
		}
	case *types.Array:
		return x.Len() >= 0 && typedIRManualValueType(x.Elem(), active)
	case *types.Struct:
		for j := 0; j < x.NumFields(); j++ {
			if !typedIRManualValueType(x.Field(j).Type(), active) { return false }
		}
		return true
	}
	return false
}
func typedIRManualVisibleBytes(t types.Type) bool {
	if t == nil { return false }
	sl, ok := t.Underlying().(*types.Slice)
	return ok && types.Identical(sl.Elem(), types.Typ[types.Uint8])
}
func typedIRManualSignature(sig *types.Signature, modes []typedIRManualArgMode) error {
	if sig == nil || sig.Recv() != nil || sig.Variadic() ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 ||
		sig.Params().Len() != len(modes) || sig.Results().Len() == 0 {
		return fmt.Errorf("manual adapter needs an ordinary concrete function and at least one owned result")
	}
	for j, mode := range modes {
		t := sig.Params().At(j).Type()
		switch mode {
		case typedIRManualValueArg:
			if !typedIRManualValueType(t, map[types.Type]bool{}) {
				return fmt.Errorf("unproved manual value argument %d", j)
			}
		case typedIRManualVisibleBytesArg:
			if !typedIRManualVisibleBytes(t) {
				return fmt.Errorf("manual visible byte argument %d is not checked []byte", j)
			}
		default:
			return fmt.Errorf("unsupported manual adapter argument mode %d", j)
		}
	}
	for j := 0; j < sig.Results().Len(); j++ {
		v := sig.Results().At(j)
		// First wrapper has a plain return, not a replacement for
		// the named-result/defer slot protocol.
		if v.Name() != "" || !typedIRManualValueType(v.Type(), map[types.Type]bool{}) {
			return fmt.Errorf("unproved manual owned result %d", j)
		}
	}
	return nil
}

func typedIRManualRustBytes(root, relative string) (string, []byte, error) {
	if !typedIRManualRelative(relative, ".rs") { return "", nil, fmt.Errorf("noncanonical manual Rust source path") }
	physical := filepath.Join(root, filepath.FromSlash(relative))
	if !in(root, physical) { return "", nil, fmt.Errorf("manual Rust source outside explicit adapter root") }
	actual, err := filepath.EvalSymlinks(physical)
	if err != nil || actual != physical { return "", nil, fmt.Errorf("manual Rust source is not a canonical file: %s", relative) }
	info, err := os.Lstat(actual)
	if err != nil || !info.Mode().IsRegular() { return "", nil, fmt.Errorf("manual Rust source is not a regular file: %s", relative) }
	raw, err := os.ReadFile(actual)
	return actual, raw, err
}

// Capture exact selected original Go source and explicitly provided
// Rust source BEFORE graph expansion. The original Go source body
// remains present and must already have passed the same Go checker.
// The manifest provides a location and digest, never an asserted
// signature used instead of the actual Go function/type objects.
func typedIRManualProgramProfile(p *IRProgram) bool {
	return p != nil && p.Compiler != nil && p.GoSizes != nil && len(p.Files) >= 2 &&
		len(p.Packages) >= 2 && p.StockProfile != nil && p.StockProfile.GoOS == "linux" &&
		p.StockProfile.GoArch == "amd64" && p.StockProfile.GoVersion == "go1.26.3" &&
		p.IntBits == 64
}
func prepareTypedIRManualPlan(p *IRProgram, adapterRoot string, raw []byte) (*typedIRManualPlan, error) {
	if !typedIRManualProgramProfile(p) || adapterRoot == "" {
		return nil, fmt.Errorf("missing actual typed program/manual adapter root")
	}
	root, err := filepath.Abs(adapterRoot)
	if err != nil { return nil, err }
	root, err = filepath.EvalSymlinks(root)
	if err != nil { return nil, err }
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("manual adapter root is not a directory")
	}
	m, err := typedIRManualDecode(raw)
	if err != nil { return nil, err }
	// An authenticated archive graph does not grant a new manual ABI.
	// Only the existing v1 receiverless body contract may target its
	// selected original declarations; the authored Rust stays in the
	// checked main module, never in the captured dependency cache.
	if p.archiveSource!=nil{
		archive:=p.archiveSource
		startupBodyless:=typedIRManualArchivedStartupProfile(p)&&m.Schema==typedIRManualBodylessSchema&&len(m.Adapters)==1&&typedIRManualDigest(raw)==p.manualOrdinaryResources.manifest.Startup.ManualManifestSHA256
		if (m.Schema!="go2rust-manual-adapters/v1"&&!startupBodyless)||len(m.Initializers)!=0||len(m.Omissions)!=0||
			archive.graph==nil||archive.graph.checker==nil||archive.graph.checker.c!=p.Compiler||
			archive.root!=p.Compiler.root||archive.compatibility!=nil||
			!in(archive.root,root)||in(archive.cache,root)||in(root,archive.cache)||
			p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.localSourceDisposition!=nil||p.manualResourcePlan!=nil{
			return nil,fmt.Errorf("archived ordinary source supports only explicit v1 body adapters owned by the selected main module with current runtime defaults")
		}
	}
	if m.Schema=="go2rust-manual-adapters/v6"&&(p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.localSourceDisposition!=nil||p.manualResourcePlan!=nil){return nil,fmt.Errorf("first explicit fresh-result mode requires an ordinary selected local command without external/capsule/opaque resource dispositions")}
	bodyless:=m.Schema==typedIRManualBodylessSchema
	if bodyless{
		if !typedIRManualBodylessProfile(p){return nil,fmt.Errorf("explicit bodyless adapter requires actual ordinary selected foreign source disposition")}
		if typedIRManualArchivedStartupProfile(p){if err:=p.archiveSource.verify(p);err!=nil{return nil,err}}else if err:=p.selectedSourceDispositions.revalidate();err!=nil{return nil,err}
	}
	out := &typedIRManualPlan{program:p, root:root, manifest:append([]byte(nil),raw...),bodylessOnly:bodyless,
		byOrigin:map[*types.Func]*typedIRManualDecl{},byInitializer:map[*types.Initializer]*typedIRManualInitializerDecl{},
		omissions:append([]typedIRManualOmissionEntry(nil),m.Omissions...)}
	usedRust := map[string]bool{}
	for _, entry := range m.Adapters {
		d, err := out.match(entry)
		if err != nil { return nil, err }
		if out.byOrigin[d.origin] != nil || usedRust[d.physicalRust] {
			return nil, fmt.Errorf("duplicate manual declaration or Rust source: %s", entry.Function)
		}
		out.byOrigin[d.origin] = d
		usedRust[d.physicalRust] = true
		out.decls = append(out.decls, d)
	}
	for _,entry:=range m.Initializers{
		d,err:=out.matchInitializer(entry)
		if err!=nil{return nil,err}
		if out.byInitializer[d.init]!=nil||usedRust[d.physicalRust]{
			return nil,fmt.Errorf("duplicate manual initializer or Rust source: %s",entry.Variable)
		}
		out.byInitializer[d.init]=d
		usedRust[d.physicalRust]=true
		out.initializers=append(out.initializers,d)
	}
	// Deterministic module IDs from actual captured physical source and
	// declaration order, not caller-provided Rust identifiers.
	sort.Slice(out.decls, func(i,j int) bool {
		a,b := out.decls[i],out.decls[j]
		x,y := p.Files[a.file].Path,p.Files[b.file].Path
		if x != y { return x < y }
		return a.decl.Pos() < b.decl.Pos()
	})
	for j,d := range out.decls { d.id = j+1 }
	// Independent namespace; these IDs do not change actual InitOrder.
	// Preserve existing ordinary manual body module IDs.
	sort.Slice(out.initializers,func(i,j int)bool{
		a,b:=out.initializers[i],out.initializers[j]
		x,y:=p.Files[a.file].Path,p.Files[b.file].Path
		if x!=y{return x<y}
		return a.variable.Pos()<b.variable.Pos()
	})
	for j,d:=range out.initializers{d.id=j+1}
	return out, nil
}

func (m *typedIRManualPlan) match(spec typedIRManualEntry) (*typedIRManualDecl,error) {
	p := m.program
	if !typedIRManualRelative(spec.GoFile, ".go") || strings.HasSuffix(spec.GoFile,"_test.go") ||
		!typedIRManualRelative(spec.RustFile,".rs") ||
		!typedIRManualCanonicalDigest(spec.GoSHA256) || !typedIRManualCanonicalDigest(spec.RustSHA256) ||
		spec.Package == "" || spec.Args == nil || !token.IsIdentifier(spec.Function) ||
		spec.Function == "init" || spec.Function == "main" {
		return nil, fmt.Errorf("invalid manual adapter source identity: %s",spec.Function)
	}
	if m.bodylessOnly&&(spec.ReceiverType!=""||spec.ReceiverMode!=""||spec.Results!=nil||len(spec.Args)!=0){return nil,fmt.Errorf("explicit bodyless adapter requires a receiverless zero-argument bool declaration")}
	if spec.ReceiverType!=""||spec.ReceiverMode!=""{
		if spec.Results!=nil{return nil,fmt.Errorf("first mediated fresh-result mode is receiverless")}
		pkg,file,origin,decl,sig,receiver,err:=typedIRManualMethodSource(p,spec,spec.ReceiverMode)
		if err!=nil{return nil,err}
		physical,rust,err:=typedIRManualRustBytes(m.root,spec.RustFile)
		if err!=nil{return nil,err}
		if len(rust)==0||typedIRManualDigest(rust)!=spec.RustSHA256{return nil,fmt.Errorf("different manual Rust source digest: %s",spec.RustFile)}
		spec.Args=append([]typedIRManualArgMode{},spec.Args...)
		return &typedIRManualDecl{program:p,spec:spec,pkg:pkg,file:file,origin:origin,decl:decl,signature:sig,receiver:receiver,physicalRust:physical,rust:rust},nil
	}
	var file IRFileID
	for j := 1; j < len(p.Files); j++ {
		f := p.Files[j]
		if f.Path != spec.GoFile { continue }
		if file != 0 || f.ID != IRFileID(j) || f.Source == nil || f.AST == nil ||
			typedIRManualDigest(f.Source) != spec.GoSHA256 {
			return nil, fmt.Errorf("different captured manual Go source: %s",spec.GoFile)
		}
		file = f.ID
	}
	if file == 0 { return nil, fmt.Errorf("manual Go file is not selected local source: %s",spec.GoFile) }
	f := p.Files[file]
	if archive:=p.archiveSource;archive!=nil{
		if archive.graph==nil||archive.graph.checker==nil||archive.graph.checker.c!=p.Compiler||
			f.Package==0||int(f.Package)>=len(p.Packages)||!bytes.Equal(f.Source,archive.graph.checker.captured[f.AST]){
			return nil,fmt.Errorf("different actual checked archive manual file owner")
		}
		if origin,ok:=archive.origins[f.AST];ok{
			if origin.logical!=f.Path||origin.physical!=f.Physical||origin.owner!=spec.Package||
				p.Packages[f.Package].Path!=origin.owner||!in(archive.cache,f.Physical){
				return nil,fmt.Errorf("different actual archived manual declaration source: %s",spec.GoFile)
			}
		}else if !typedIRSelectedSourceRelative(f.Path)||archive.pin.LocalSourceSHA[f.Path]!=spec.GoSHA256||
			filepath.Join(archive.root,filepath.FromSlash(f.Path))!=f.Physical||!in(archive.root,f.Physical){
			return nil,fmt.Errorf("different actual local manual declaration source in archive graph: %s",spec.GoFile)
		}
	}
	pkg := p.SourcePackage(f.Package)
	if pkg == nil || pkg.Info == nil || pkg.Type == nil || p.packageIDs[pkg.Type] != f.Package ||
		pkg.Type.Path() != spec.Package || p.Packages[f.Package].Path != spec.Package {
		return nil, fmt.Errorf("different actual manual Go package: %s",spec.Package)
	}
	var origin *types.Func
	var decl *ast.FuncDecl
	for _, node := range f.AST.Decls {
		d, ok := node.(*ast.FuncDecl)
		if !ok || d.Recv != nil || d.Name.Name != spec.Function { continue }
		obj,ok := pkg.Info.Defs[d.Name].(*types.Func)
		if !ok || origin != nil || (d.Body == nil)!=m.bodylessOnly || obj.Pkg() != pkg.Type ||
			obj.Origin() != obj || obj.Parent() != pkg.Type.Scope() || pkg.Type.Scope().Lookup(obj.Name()) != obj {
			return nil, fmt.Errorf("different actual manual Go function declaration")
		}
		origin,decl = obj,d
	}
	if origin == nil { return nil, fmt.Errorf("manual source declaration not found: %s",spec.Function) }
	if p.Entry != 0 && int(p.Entry) < len(p.Symbols) && p.Symbols[p.Entry].Object == origin {
		return nil, fmt.Errorf("manual adapter cannot replace original command entry")
	}
	for _,r := range p.TestRoots {
		if r.Object == origin { return nil, fmt.Errorf("manual adapter cannot replace original test root") }
	}
	sig,_ := origin.Type().(*types.Signature)
	if err := typedIRManualSignatureWithResultModes(sig,spec.Args,spec.Results); err != nil { return nil, err }
	physical,rust,err := typedIRManualRustBytes(m.root,spec.RustFile)
	if err != nil { return nil,err }
	if len(rust) == 0 || typedIRManualDigest(rust) != spec.RustSHA256 {
		return nil,fmt.Errorf("different manual Rust source digest: %s",spec.RustFile)
	}
	spec.Args=append([]typedIRManualArgMode{},spec.Args...)
	if spec.Results!=nil{spec.Results=append([]typedIRManualResultMode{},spec.Results...)}
	bound:=&typedIRManualDecl{program:p,spec:spec,pkg:pkg,file:file,origin:origin,decl:decl,
		signature:sig,physicalRust:physical,rust:rust}
	if m.bodylessOnly{
		if !typedIRManualBodylessProfile(p){return nil,fmt.Errorf("missing actual ordinary selected bodyless source")}
		if typedIRManualArchivedStartupProfile(p){bound.foreignBodyless=p.archiveSource.graph.resourceForeign.bodylessOrigins[origin]}else{bound.foreignBodyless=p.selectedSourceDispositions.bodylessOrigins[origin]}
		if typedIRManualArchivedStartupProfile(p){if _,err:=typedIRManualArchivedStartupSourceFor(m,bound);err!=nil{return nil,err}}
		if !m.validBodyless(bound){return nil,fmt.Errorf("unproved explicit selected source bodyless bool declaration: %s",spec.Function)}
	}
	if spec.Results!=nil{
		bound.freshResult,err=prepareTypedIRManualFreshResultSource(p,bound,spec.Results);if err!=nil{return nil,err}
	}
	return bound,nil
}

func (m *typedIRManualPlan) declaration(origin *types.Func) *typedIRManualDecl {
	if m == nil || origin == nil { return nil }
	return m.byOrigin[origin]
}

// Final source re-authentication is independent of semantic proof.
// A changed manual file is not silently reread into this receipt.
func (m *typedIRManualPlan) recheckSources() error {
	if m == nil || m.program == nil { return fmt.Errorf("missing actual manual adapter plan") }
	if m.ownedV7!=nil{
        if m.bodylessOnly{return fmt.Errorf("different explicit owned v7/bodyless source schema")}
        for _,d:=range m.decls{if d==nil||d.foreignBodyless!=nil{return fmt.Errorf("different explicit owned v7/bodyless source identity")}}
        return m.ownedV7.recheckPlan(m)
    }
	manifest,err:=typedIRManualDecode(m.manifest)
	if err!=nil{return err}
	if (manifest.Schema==typedIRManualBodylessSchema)!=m.bodylessOnly{return fmt.Errorf("different explicit manual source bodyless schema")}
	if m.bodylessOnly{
		if !typedIRManualBodylessProfile(m.program){return fmt.Errorf("different explicit selected bodyless profile")}
		if typedIRManualArchivedStartupProfile(m.program){if err=m.program.archiveSource.verify(m.program);err!=nil{return err}}else if err=m.program.selectedSourceDispositions.revalidate();err!=nil{return err}
	}
	if len(manifest.Omissions)!=len(m.omissions){return fmt.Errorf("different explicit declaration omission set")}
	for j,entry:=range manifest.Omissions{
		if entry!=m.omissions[j]{return fmt.Errorf("different explicit declaration omission identity")}
	}
	for _,d := range m.decls {
		now,err:=m.match(d.spec)
		if err!=nil{return err}
		if (now.freshResult==nil)!=(d.freshResult==nil){return fmt.Errorf("different explicit manual result ownership proof")}
		if d.freshResult!=nil{if err:=d.freshResult.revalidate();err!=nil{return err}}
		if now.pkg!=d.pkg || now.file!=d.file || now.origin!=d.origin || now.decl!=d.decl ||
			now.signature!=d.signature || now.receiver!=d.receiver || now.foreignBodyless!=d.foreignBodyless || now.physicalRust!=d.physicalRust || !bytes.Equal(now.rust,d.rust) {
			return fmt.Errorf("manual adapter source or declaration changed: %s",d.spec.Function)
		}
	}
	for _,d:=range m.initializers{if err:=m.recheckInitializer(d);err!=nil{return err}}
	return nil
}

type typedIRManualBinding struct {
	decl *typedIRManualDecl
	bindings *typedIRInstanceBindings
	function *IRFunction
	receiver IRTypeID
	receiverValue IRTypeID // actual owned referent for explicit scoped pointer receiver
	params,results []IRTypeID
}

// Bind only the SAME actual local instance/body shell after the
// graph/type registry is rebuilt. No TypeIDs from pre-graph temporary
// storage survive this proof; no new type or artificial symbol is
// interned. The future manual IR marker is independently required by F.
func (m *typedIRManualPlan) bind(b *typedIRInstanceBindings,
	f *IRFunction) (*typedIRManualBinding,error) {
	if m==nil || b==nil || f==nil || b.Program!=m.program || b.Graph==nil ||
		f.Symbol==0 || int(f.Symbol)>=len(m.program.Symbols) ||
		m.program.Function(f.Symbol)!=f || f.InitOwner || f.Closure!=0 {
		return nil,fmt.Errorf("manual adapter lacks actual local function shell")
	}
	p:=m.program
	row:=p.Symbols[f.Symbol]
	if row.ID!=f.Symbol || row.Kind!=IRSymbolFunc || row.External ||
		row.Package!=f.Package || row.Type!=f.Signature {
		return nil,fmt.Errorf("different actual manual adapter local symbol")
	}
	origin,_:=row.Object.(*types.Func)
	d:=m.declaration(origin)
	inst:=b.Graph.Instance(f.Instance)
	if d==nil || inst==nil || inst.External || inst.InitOwner || inst.Origin!=origin ||
		inst.Package!=d.pkg || inst.Decl!=d.decl || len(inst.Args)!=0 ||
		inst.Signature==nil || !types.Identical(inst.Signature,d.signature) ||
		b.functions[f.Instance]!=f.Symbol || f.Decl!=d.decl || f.Body!=d.decl.Body ||
		f.File!=d.file || f.Package!=p.Files[d.file].Package ||
		f.Signature==0 || int(f.Signature)>=len(p.Types) ||
		p.Types[f.Signature].Go==nil || !types.Identical(p.Types[f.Signature].Go,d.signature) ||
		len(f.Captures)!=0 || len(f.CapturedCells)!=0 ||
		len(f.Params)!=d.signature.Params().Len() || len(f.Results)!=d.signature.Results().Len() {
		return nil,fmt.Errorf("different actual manual adapter instance or source signature")
	}
	if (d.foreignBodyless!=nil)!=m.bodylessOnly||m.bodylessOnly&&!m.validBodyless(d){return nil,fmt.Errorf("different actual manual bodyless source ABI")}
	out:=&typedIRManualBinding{decl:d,bindings:b,function:f}
	if d.lifecycle!=nil{
		if m.ownedV7==nil||m.ownedV7!=p.ownedV7{return nil,fmt.Errorf("missing actual v7 manual source plan")}
		if err:=m.ownedV7.revalidateOperation(d);err!=nil{return nil,err}
		if d.receiver==nil{
			if f.Receiver!=0||d.signature.Recv()!=nil{return nil,fmt.Errorf("different v7 constructor receiver")}
		}else{
			if !m.ownedV7.terminal(p,d.receiver)||d.spec.ReceiverMode!=typedIROwnedV7ReceiverMode||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||d.signature.Recv()==nil{return nil,fmt.Errorf("missing actual v7 receiver slot")}
			r:=p.Symbols[f.Receiver];obj:=d.signature.Recv()
			if r.ID!=f.Receiver||r.Kind!=IRSymbolVar||r.Global||r.Object!=obj||r.Type==0||int(r.Type)>=len(p.Types)||!types.Identical(p.Types[r.Type].Go,obj.Type()){return nil,fmt.Errorf("different actual v7 receiver ABI")}
			ptr:=p.Types[r.Type]
			if ptr.Kind!=IRTypePointer||ptr.Elem==0||int(ptr.Elem)>=len(p.Types)||p.Types[ptr.Elem].Go!=d.receiver||p.Types[ptr.Elem].Underlying!=0{return nil,fmt.Errorf("different actual v7 opaque terminal pointer")}
			out.receiver=r.Type
		}
	}else if d.receiver==nil{
		if f.Receiver!=0||d.signature.Recv()!=nil{return nil,fmt.Errorf("unexpected receiver on ordinary manual body")}
		if err:=typedIRManualSignatureWithResultModes(d.signature,d.spec.Args,d.spec.Results);err!=nil{return nil,err}
		if (d.spec.Results!=nil)!=(d.freshResult!=nil){return nil,fmt.Errorf("missing exact explicit fresh-result source ownership")}
		if d.freshResult!=nil{if err:=d.freshResult.revalidate();err!=nil{return nil,err}}
	}else{
		if f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||d.signature.Recv()==nil{return nil,fmt.Errorf("missing actual manual method receiver slot")}
		row:=p.Symbols[f.Receiver];obj:=d.signature.Recv()
		if row.ID!=f.Receiver||row.Kind!=IRSymbolVar||row.Global||row.Object!=obj||row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,obj.Type()){return nil,fmt.Errorf("different actual manual method receiver ABI slot")}
		if err:=typedIRManualMethodSignature(d.signature,d.receiver,d.spec.Args,d.spec.ReceiverMode);err!=nil{return nil,err}
		if d.spec.ReceiverMode==typedIRManualPointerReceiverMode{
			t:=p.Types[row.Type];if t.Kind!=IRTypePointer||t.Elem==0||int(t.Elem)>=len(p.Types)||p.Types[t.Elem].Go==nil||!types.Identical(p.Types[t.Elem].Go,d.receiver){return nil,fmt.Errorf("different actual manual pointer receiver referent")}
			out.receiverValue=t.Elem
		}
		out.receiver=row.Type
	}
	groups:=[][]IRSymbolID{f.Params,f.Results}
	formals:=[]*types.Tuple{d.signature.Params(),d.signature.Results()}
	for j,group:=range groups {
		for k,id:=range group {
			if id==0 || int(id)>=len(p.Symbols){return nil,fmt.Errorf("invalid manual ABI slot")}
			row:=p.Symbols[id]
			obj:=formals[j].At(k)
			if row.ID!=id || row.Kind!=IRSymbolVar || row.Global || row.Object!=obj ||
				row.Type==0 || int(row.Type)>=len(p.Types) || p.Types[row.Type].Go==nil ||
				!types.Identical(p.Types[row.Type].Go,obj.Type()) {
				return nil,fmt.Errorf("different actual manual ABI slot")
			}
			if j==0 {out.params=append(out.params,row.Type)} else {out.results=append(out.results,row.Type)}
		}
	}
	return out,nil
}

// Require every explicitly selected declaration to resolve to a real
// concrete local source shell. A manifest with an unused/nonexistent
// graph entry is not silently counted as an implemented adapter.
func (m *typedIRManualPlan) bindAll(b *typedIRInstanceBindings) ([]*typedIRManualBinding,error) {
	if m==nil || b==nil || b.Program!=m.program || b.Graph==nil {
		return nil,fmt.Errorf("missing final manual adapter graph")
	}
	out:=make([]*typedIRManualBinding,0,len(m.decls))
	for _,d:=range m.decls {
		id,ok:=b.Graph.concreteOrigin(d.origin,nil)
		symbol:=b.functions[id]
		if !ok || symbol==0 {
			return nil,fmt.Errorf("explicit manual declaration not reached: %s",d.spec.Function)
		}
		bound,err:=m.bind(b,m.program.Function(symbol))
		if err!=nil{return nil,err}
		out=append(out,bound)
	}
	return out,nil
}

type typedIRManualArtifact struct {
	Module string `json:"module"`
	GoPackage string `json:"go_package"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Function string `json:"function"`
	ReceiverType string `json:"receiver_type,omitempty"`
	ReceiverMode string `json:"receiver_mode,omitempty"`
	GoSignature string `json:"go_signature"` // display only; never admission
	Instance IRInstanceID `json:"instance"`
	Symbol IRSymbolID `json:"symbol"`
	Span IRSpan `json:"span"`
	OriginalRust string `json:"original_rust"`
	WrapperPath string `json:"wrapper_path"`
	SourcePath string `json:"source_path"`
	InputRustFile string `json:"input_rust_file"`
	RustSHA256 string `json:"rust_sha256"`
	WrapperSHA256 string `json:"wrapper_sha256"`
	Modes []typedIRManualArgMode `json:"argument_modes"`
	Role string `json:"role"`
	ForeignBodylessID string `json:"foreign_bodyless_id,omitempty"`
	NeedsReadOnlyBytes bool `json:"readonly_bytes"`
	NeedsReceiverBorrow bool `json:"receiver_borrow,omitempty"`
	ResultModes []typedIRManualResultMode `json:"result_modes,omitempty"`
	FreshResultSource *typedIRManualFreshResultReceipt `json:"fresh_result_source,omitempty"`
	FreshResultErrorBridge *typedIRManualFreshResultErrorBridgeReceipt `json:"fresh_result_error_bridge,omitempty"`
	OwnedResourceID string `json:"owned_resource_id,omitempty"`
	DeclarationID string `json:"declaration_id,omitempty"`
	DeclarationSHA256 string `json:"declaration_sha256,omitempty"`
	BodySHA256 string `json:"body_sha256,omitempty"`
	OwnedABI string `json:"owned_abi_sha256,omitempty"`
	OwnedOperation string `json:"owned_operation,omitempty"`
	HandSymbol string `json:"hand_symbol,omitempty"`
	VisibleByteInput *typedIROwnedVisibleByteReceipt `json:"visible_byte_input,omitempty"`
 OperationOwner string `json:"operation_owner,omitempty"`
 DelegatedRead *typedIROwnedDelegatedRead `json:"delegated_read,omitempty"`
	Wrapper,Source []byte `json:"-"`
}

// Generate a real Rust ABI wrapper from the actual bound Go slot
// types. The user's source defines exactly invoke; Rust checks its
// safe function pointer signature. The hand source remains a separate
// physical file. This checks ABI, NOT behavior, test success, semantic
// purity, lack of stubs, or a sandbox for manually supplied Rust.
func (m *typedIRManualPlan) artifact(e irRustEmitter, b *typedIRManualBinding) (*typedIRManualArtifact,error) {
	if m==nil || b==nil || b.decl==nil || e.p!=m.program || e.fn!=b.function {
		return nil,fmt.Errorf("different manual ABI emitter owner")
	}
	now,err:=m.bind(b.bindings,b.function)
	if err!=nil{return nil,err}
	if now.decl!=b.decl || now.receiver!=b.receiver || now.receiverValue!=b.receiverValue || len(now.params)!=len(b.params) || len(now.results)!=len(b.results) {
		return nil,fmt.Errorf("different final manual ABI")
	}
	for j,t:=range now.params {if t!=b.params[j]{return nil,fmt.Errorf("different final manual parameter")}}
	for j,t:=range now.results {if t!=b.results[j]{return nil,fmt.Errorf("different final manual result")}}
	d:=b.decl
	if d.id<=0{return nil,fmt.Errorf("invalid manual adapter module ID")}
	module:=fmt.Sprintf("manual_adapter_%d",d.id)
	sourceName:=module+"_source.rs"
	var body strings.Builder
	fmt.Fprintf(&body,"// Explicit manually owned Rust callable; generated ABI only.\n#[forbid(unsafe_code)]\n#[path = %s]\nmod source;\n",quote(sourceName))
	var args,formals,sourceFormals,results []string
	readonly:=false
	borrowReceiver:=b.receiverValue!=0
	if b.receiver!=0{
		rt,err:=e.rustType(b.receiver);if err!=nil{return nil,err}
		formals=append(formals,"receiver: "+rt)
		if borrowReceiver{
			value,err:=e.rustType(b.receiverValue);if err!=nil{return nil,err}
			fmt.Fprintf(&body,"pub(crate) type ReceiverValue = %s;\n",value)
			body.WriteString("pub(crate) type Receiver<'a> = crate::go_manual_receiver::ReadWriteReceiver<'a, ReceiverValue>;\n")
			sourceFormals=append(sourceFormals,"Receiver<'a>")
			args=append(args,"crate::go_manual_receiver::ReadWriteReceiver::from_ptr(&receiver)")
		}else{
			fmt.Fprintf(&body,"pub(crate) type Receiver = %s;\n",rt)
			sourceFormals=append(sourceFormals,"Receiver");args=append(args,"receiver")
		}
	}
	for j,id:=range b.params {
		rt,err:=e.rustType(id)
		if err!=nil{return nil,err}
		name:=fmt.Sprintf("Arg%d",j)
		arg:=fmt.Sprintf("a%d",j)
		formals=append(formals,arg+": "+rt)
		if d.spec.Args[j]==typedIRManualVisibleBytesArg {
			if rt!="crate::go_memory::Slice<u8>" {return nil,fmt.Errorf("different actual visible-byte Rust carrier")}
			readonly=true
			fmt.Fprintf(&body,"pub(crate) type %s<'a> = crate::go_manual_readonly::ReadOnlyBytes<'a>;\n",name)
			sourceFormals=append(sourceFormals,name+"<'a>")
			args=append(args,"crate::go_manual_readonly::ReadOnlyBytes::from_slice(&"+arg+")")
		} else {
			fmt.Fprintf(&body,"pub(crate) type %s = %s;\n",name,rt)
			sourceFormals=append(sourceFormals,name)
			args=append(args,arg)
		}
	}
	var resultSource *typedIRManualFreshResultReceipt
	var resultBridge *typedIRManualFreshResultErrorBridgeReceipt
	if d.freshResult!=nil{
		if borrowReceiver||b.receiver!=0{return nil,fmt.Errorf("different explicit receiverless mediated result wrapper")}
		resultSource,resultBridge,err=renderTypedIRManualFreshResultBridge(e,b,&body,formals,sourceFormals,args,readonly)
		if err!=nil{return nil,err}
	}else{
	for j,id:=range b.results {
		rt,err:=e.rustType(id)
		if err!=nil{return nil,err}
		name:=fmt.Sprintf("Result%d",j)
		fmt.Fprintf(&body,"pub(crate) type %s = %s;\n",name,rt)
		results=append(results,name)
	}
	quantifier:=""
	if readonly||borrowReceiver {quantifier="for<'a> "}
	resultType:=irResultType(results)
	fmt.Fprintf(&body,"const IMPLEMENTATION: %sfn(%s) -> %s = source::invoke;\n",quantifier,strings.Join(sourceFormals,", "),resultType)
	fmt.Fprintf(&body,"pub(crate) fn call(%s) -> %s {\n    IMPLEMENTATION(%s)\n}\n",strings.Join(formals,", "),resultType,strings.Join(args,", "))
	}
	wrapper:=[]byte(body.String())
	var foreignID string
	if d.foreignBodyless!=nil{
		if !m.validBodyless(d){return nil,fmt.Errorf("different actual emitted manual bodyless source")}
		foreignID=d.foreignBodyless.id
	}
	return &typedIRManualArtifact{
		Module:module,GoPackage:d.spec.Package,GoFile:d.spec.GoFile,GoSHA256:d.spec.GoSHA256,
		Function:d.spec.Function,ReceiverType:d.spec.ReceiverType,ReceiverMode:d.spec.ReceiverMode,GoSignature:types.TypeString(d.signature,func(pkg *types.Package)string{if pkg==nil{return ""};return pkg.Path()}),
		Instance:b.function.Instance,Symbol:b.function.Symbol,Span:e.p.Span(d.file,d.decl),
		OriginalRust:"src/go/"+strings.TrimSuffix(d.spec.GoFile,".go")+".rs",
		WrapperPath:"src/"+module+".rs",SourcePath:"src/"+sourceName,
		InputRustFile:d.spec.RustFile,RustSHA256:d.spec.RustSHA256,
		WrapperSHA256:typedIRManualDigest(wrapper),Modes:append([]typedIRManualArgMode{},d.spec.Args...),
		Role:"manual",ForeignBodylessID:foreignID,NeedsReadOnlyBytes:readonly,NeedsReceiverBorrow:borrowReceiver,Wrapper:wrapper,Source:append([]byte(nil),d.rust...),
		ResultModes:append([]typedIRManualResultMode(nil),d.spec.Results...),FreshResultSource:resultSource,FreshResultErrorBridge:resultBridge,
	},nil
}
