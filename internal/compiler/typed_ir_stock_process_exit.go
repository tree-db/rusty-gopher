package compiler

// Ordinary direct os.Exit and inherited standard-stream providers.
// The existing redundant fmt-to-os route is retained exactly; a direct
// no-fmt process owner has its own checked source and observable startup
// scope. No arbitrary *os.File, descriptor operation or callback is admitted.
import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type typedIRProcessExitSourcePin struct {
	pkg, name, file, digest string
	assembly                bool
}

var typedIRProcessExitPins = []typedIRProcessExitSourcePin{
	{"fmt", "fmt", "print.go", "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1", false},
	{"os", "os", "proc.go", "54ed65b25fe5251adb4b7799117f38ba0b2176610f2d21b333a7a5745e988200", false},
	{"internal/testlog", "testlog", "exit.go", "8f82410c509c4e38d801c9a022368050e878368400bc6a678b62e62ca5f1215c", false},
	{"internal/testlog", "testlog", "log.go", "116a76747970a636a8888c7419486a3466385145a229cc5db7ca0b9ac7272348", false},
	{"internal/runtime/exithook", "exithook", "hooks.go", "1ee8780b40bd8512ca2bbe16a50b9a4f0ab94e4362bd4c2017e0ac3446880243", false},
	{"runtime", "runtime", "proc.go", "b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6", false},
	{"runtime", "runtime", "runtime.go", "fe478d164989b5cd5783c9820d99879623780ba353f836f499238e76efb24fd8", false},
	{"runtime", "runtime", "race0.go", "40cacda94f0feb4ffb47516bd5d88ac4c7bf988bad78ba375c749900c743ed96", false},
	{"runtime", "runtime", "asan0.go", "34ffa01d044c5abbf40f0fcfa7634e94a7d7320070822fdd874c8c288e114f7e", false},
	{"runtime", "runtime", "msan0.go", "a53ed6335e7b05d189b422b3503d2421203362754eaa7b0b73c7bab4780fc2e4", false},
	{"syscall", "syscall", "syscall.go", "87f7daeec9dbf53bc2b2b2432f6014530218f1ca45ecc91bcb1c7e60858afd6e", false},
	{"runtime", "runtime", "sys_linux_amd64.s", "98ec6f0afedcc07d64f94c299c201b1ca5e7d52f7ed284bf6782c5ca7b9760f2", true},
}

const (
 typedIRProcessDescriptorFileGoSHA="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"
 typedIRProcessDescriptorFileUnixSHA="877dd004355c475e8805b5700061604558422da057037556e0cf6edeb36ab7ec"
 typedIRProcessDescriptorSyscallUnixSHA="31fd5823803feb47f4ea0f13d3e0db5bd3cc6e37467bbebd8abbba8467cb20a7"
)

// The exact selected standard stream binding is independent of any
// direct Exit operation. os/file.go initializes the canonical handles
// from syscall descriptor constants; file_unix.go implements the actual
// inherited NewFile binding, and syscall_unix.go defines 0/1/2.
var typedIRProcessStreamDescriptorPins=[]typedIRProcessExitSourcePin{
 {"os","os","file.go",typedIRProcessDescriptorFileGoSHA,false},
 {"os","os","file_unix.go",typedIRProcessDescriptorFileUnixSHA,false},
 {"syscall","syscall","syscall_unix.go",typedIRProcessDescriptorSyscallUnixSHA,false},
}
func authenticateTypedIRProcessStreamDescriptorBindings(profile *typedIRStockProfile)error{
 for _,pin:=range typedIRProcessStreamDescriptorPins{
  if _,err:=typedIRProcessExitPinned(profile,pin);err!=nil{return err}
 }
 return nil
}
func typedIRProcessStreamDescriptorReceiptPins()[]string{
 pins:=make([]string,0,len(typedIRProcessStreamDescriptorPins))
 for _,pin:=range typedIRProcessStreamDescriptorPins{pins=append(pins,pin.pkg+"/"+pin.file+"="+pin.digest)}
 return pins
}

func typedIRProcessExitReadFile(dir, name string) ([]byte, error) {
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, "/\\\r\n\x00") {
		return nil, fmt.Errorf("invalid selected process-exit source member")
	}
	path := filepath.Join(dir, name)
	physical, err := filepath.EvalSymlinks(path)
	if err != nil || physical != path {
		return nil, fmt.Errorf("noncanonical selected process-exit member: %s", path)
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil, fmt.Errorf("invalid selected process-exit source member: %s", path)
	}
	return os.ReadFile(path)
}

func typedIRProcessExitContainsOnce(names []string, name string) bool {
	n := 0
	for _, item := range names {
		if item == name {
			n++
		}
	}
	return n == 1
}

func typedIRProcessExitPinned(profile *typedIRStockProfile, pin typedIRProcessExitSourcePin) ([]byte, error) {
	meta, err := typedIRPrivateInitActualStockMetadata(profile, pin.pkg, pin.name)
	if err != nil {
		return nil, err
	}
	dir, err := filepath.EvalSymlinks(meta.Dir)
	if err != nil {
		return nil, err
	}
	if pin.assembly {
		if !typedIRProcessExitContainsOnce(meta.SFiles, pin.file) {
			return nil, fmt.Errorf("missing selected Linux process-exit assembly: %s", pin.file)
		}
	} else {
		compiled, err := typedIRStockInventoryNames(dir, profile.compiledGoFiles[pin.pkg], true)
		if err != nil || !typedIRProcessExitContainsOnce(meta.GoFiles, pin.file) ||
			!typedIRProcessExitContainsOnce(compiled, pin.file) {
			return nil, fmt.Errorf("missing actual selected/compiled process-exit source: %s/%s", pin.pkg, pin.file)
		}
	}
	raw, err := typedIRProcessExitReadFile(dir, pin.file)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.digest {
		return nil, fmt.Errorf("different pinned process-exit source: %s/%s", pin.pkg, pin.file)
	}
	return raw, nil
}

// Only the actual runtime and os stock owners may import the hook
// packages. Inspect their physical selected Go files for hook setters,
// including renamed or retained selectors; no testing/coverage hook
// registration may be silently omitted from a process exit.
func typedIRProcessExitNoHookSetter(path, name string, raw []byte) error {
	f, err := parser.ParseFile(token.NewFileSet(), name, raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	aliases := map[string]string{}
	for _, spec := range f.Imports {
		dep, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		var setter, alias string
		switch dep {
		case "internal/runtime/exithook":
			setter, alias = "Add", "exithook"
		case "internal/testlog":
			setter, alias = "SetPanicOnExit0", "testlog"
		default:
			continue
		}
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		if alias == "_" || alias == "." {
			return fmt.Errorf("unproved process-exit hook package import in %s/%s", path, name)
		}
		aliases[alias] = setter
	}
	var found bool
	ast.Inspect(f, func(node ast.Node) bool {
		if sel, ok := node.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && aliases[id.Name] == sel.Sel.Name {
				found = true
			}
		}
		return !found
	})
	if found {
		return fmt.Errorf("unproved actual selected process-exit hook registration: %s/%s", path, name)
	}
	return nil
}

func authenticateTypedIRProcessExitSource(profile *typedIRStockProfile) (string, error) {
 return authenticateTypedIRProcessExitSourceMode(profile,false)
}
func authenticateTypedIRProcessExitSourceMode(profile *typedIRStockProfile,independent bool) (string, error) {
	if profile == nil || profile.GoVersion != "go1.26.3" || profile.GoOS != "linux" ||
		profile.GoArch != "amd64" || profile.GoFlags != "" {
		return "", fmt.Errorf("ordinary os.Exit requires pinned default Linux/amd64 Go 1.26.3 without instrumentation")
	}
	for _, path := range []string{"testing", "internal/coverage/cfile", "runtime/cgo", "runtime/race", "runtime/asan", "runtime/msan"} {
		if _, present := profile.packages[path]; present {
			return "", fmt.Errorf("ordinary os.Exit cannot omit selected process/exit-hook instrumentation: %s", path)
		}
	}
 _,fmtPresent:=profile.packages["fmt"]
 if !independent||fmtPresent{
  fmtStock,err:=typedIRPrivateInitActualStockMetadata(profile,"fmt","fmt")
  if err!=nil||!typedIRProcessExitContainsOnce(fmtStock.Imports,"os")||len(fmtStock.ImportMap)!=0{
   return "",fmt.Errorf("ordinary os.Exit lacks the actual canonical fmt-to-os stock dependency edge")
  }
 }
	osStock, err := typedIRPrivateInitActualStockMetadata(profile, "os", "os")
	if err != nil || !typedIRProcessExitContainsOnce(osStock.Imports, "internal/testlog") ||
		!typedIRProcessExitContainsOnce(osStock.Imports, "syscall") || len(osStock.ImportMap) != 0 {
		return "", fmt.Errorf("different actual selected os.Exit dependency owners")
	}
	runtimeStock, err := typedIRPrivateInitActualStockMetadata(profile, "runtime", "runtime")
	if err != nil || !typedIRProcessExitContainsOnce(runtimeStock.Imports, "internal/runtime/exithook") ||
		len(runtimeStock.ImportMap) != 0 {
		return "", fmt.Errorf("different actual runtime exit-hook dependency owner")
	}
	for _, row := range []struct {
		path, name string
		files      []string
	}{
		{"internal/testlog", "testlog", []string{"exit.go", "log.go"}},
		{"internal/runtime/exithook", "exithook", []string{"hooks.go"}},
	} {
		meta, err := typedIRPrivateInitActualStockMetadata(profile, row.path, row.name)
		if err != nil || !typedIRStockInventorySameSet(meta.GoFiles, row.files) {
			return "", fmt.Errorf("different selected process-exit hook owner inventory: %s", row.path)
		}
	}
	for _, pin := range typedIRProcessExitPins {
  if independent&&!fmtPresent&&pin.pkg=="fmt"{continue}
		raw, err := typedIRProcessExitPinned(profile, pin)
		if err != nil {
			return "", err
		}
		if pin.pkg == "fmt" {
			f, err := parser.ParseFile(token.NewFileSet(), pin.file, raw, parser.ImportsOnly)
			if err != nil {
				return "", err
			}
			found := false
			for _, im := range f.Imports {
				path, err := strconv.Unquote(im.Path.Value)
				if err != nil {
					return "", err
				}
				if path == "os" {
					found = true
				}
			}
			if !found {
				return "", fmt.Errorf("missing pinned physical fmt-to-os source edge")
			}
		}
	}

	paths := make([]string, 0, len(profile.packages))
	for path := range profile.packages {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	hash := sha256.New()
	for _, path := range paths {
		meta := profile.packages[path]
		if meta.ForTest != "" || len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+
			len(meta.FFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles) != 0 {
			return "", fmt.Errorf("unproved actual process-exit selected native/test effect: %s", path)
		}
		if len(meta.ImportMap) != 0 {
			return "", fmt.Errorf("unproved actual process-exit selected import remap: %s", path)
		}
		for _, dep := range meta.Imports {
			if (dep == "internal/runtime/exithook" && path != "runtime") ||
				(dep == "internal/testlog" && path != "os") {
				return "", fmt.Errorf("unproved actual selected process-exit hook importer: %s -> %s", path, dep)
			}
		}
		if !meta.Standard || !meta.Goroot {
			continue
		}
		// The canonical unsafe pseudo-package is an intrinsic compiler
		// identity, not a linked stock object or runtime hook owner. Its
		// existing ordinary layout-only source guard remains independent.
		if path == "unsafe" {
			fmt.Fprint(hash, "canonical-unsafe-pseudo-package\n")
			continue
		}
		stock, err := typedIRPrivateInitActualStockMetadata(profile, path, meta.Name)
		if err != nil {
			return "", err
		}
		dir, err := filepath.EvalSymlinks(stock.Dir)
		if err != nil {
			return "", err
		}
		goNames, err := typedIRStockInventoryNames(dir, stock.GoFiles, false)
		if err != nil {
			return "", err
		}
		compiled, err := typedIRStockInventoryNames(dir, profile.compiledGoFiles[path], true)
		if err != nil || !typedIRStockInventorySameSet(goNames, compiled) {
			return "", fmt.Errorf("unproved actual selected/compiled process-exit stock source: %s", path)
		}
		names := append(append([]string{}, goNames...), stock.SFiles...)
		names = append(names, stock.HFiles...)
		seen := map[string]bool{}
		for _, name := range names {
			if seen[name] {
				return "", fmt.Errorf("duplicate process-exit selected stock source: %s/%s", path, name)
			}
			seen[name] = true
			raw, err := typedIRProcessExitReadFile(dir, name)
			if err != nil {
				return "", err
			}
			if strings.HasSuffix(name, ".go") {
				if path == "runtime" || path == "os" {
					if err := typedIRProcessExitNoHookSetter(path, name, raw); err != nil {
						return "", err
					}
				}
				// A selected stock linkname bypassing the ordinary imports
				// must not bypass the checked hook-package importer census.
				if bytes.Contains(raw, []byte("//go:linkname")) {
					for _, line := range bytes.Split(raw, []byte("\n")) {
						if bytes.HasPrefix(bytes.TrimSpace(line), []byte("//go:linkname")) &&
							(bytes.Contains(line, []byte("internal/runtime/exithook.")) ||
								bytes.Contains(line, []byte("internal/testlog."))) {
							return "", fmt.Errorf("unproved selected stock process-exit hook linkname: %s/%s", path, name)
						}
					}
				}
			} else if bytes.Contains(raw, []byte("exithook")) || bytes.Contains(raw, []byte("testlog")) {
				return "", fmt.Errorf("unproved selected stock process-exit assembly hook reference: %s/%s", path, name)
			}
			fmt.Fprintf(hash, "%s/%s\x00%x\n", path, name, sha256.Sum256(raw))
		}
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

type typedIRProcessExitProvider struct {
	transaction *preparedTypedIRStock
	os, console *types.Package
	sourceProof string
    exit bool
    args *typedIRProcessArgs
    internalFlag *flagCommandSourcePlan // same exact private backing; not a direct user Args, Exit or stream operation
    foldedArgs *typedIRProcessArgs // exact source facts only; no process argument runtime asset
    foldedOwners map[*types.Package]int // independent source-only os startup edges, never physical operations
    independent *typedIRIndependentProcessStartup
    streams *typedIRProcessStreams
}

func typedIRProcessExitOrdinary(p *IRProgram) bool {
	return p != nil && p.Entry != 0 && p.Function(p.Entry) != nil && p.IntBits == 64 &&
		len(p.TestRoots) == 0 && p.TestingPackage == nil && p.TestingType == nil &&
		p.manualPlan == nil && p.manualOrdinaryResources == nil && p.manualResourcePlan == nil &&
		p.manualLocalResourceSource == nil && p.manualLocalResourcePlan == nil &&
		p.manualUnsafeRegions == nil && p.localSourceDisposition == nil &&
		p.externalPlan == nil && p.externalValueStartup == nil && p.externalValueEmission == nil &&
		p.externalManualProvider == nil && len(p.externalManualEmissions) == 0 &&
		len(p.manualBodies) == 0 && len(p.manualInitializers) == 0 && len(p.manualInitializerOwners) == 0 &&
		p.dependencyCapsuleInput == nil && p.dependencyCapsuleProgram == nil &&
		p.selectedSourceDispositions == nil && p.selectedSourceUse == nil &&
		p.privateInitializerPartition == nil && p.selectedSubsetUse == nil
}

func (u *typedIRProcessExitProvider) matches(id IRSymbolID) bool {
	p := u.transaction.program
	return id != 0 && int(id) < len(p.Symbols) && p.Symbols[id].Object != nil &&
		p.Symbols[id].Object.Pkg() == u.os
}

func (u *typedIRProcessExitProvider) checkCallShape(f *IRFunction, i IRInstr) error {
	s := u.transaction
	p := s.program
	obj, _ := p.Symbols[i.Symbol].Object.(*types.Func)
	fail := func() error {
		return irUnsupported(i.Span, "ordinary process exit supports only a direct canonical os.Exit(int) call")
	}
	if obj == nil || obj.Pkg() != u.os || obj.Name() != "Exit" || !p.Symbols[i.Symbol].External ||
		i.Op != IRCall || i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone ||
		i.DeclaringReceiver != 0 || i.Spread || i.Ellipsis || len(i.Inputs) != 1 ||
		len(i.Results) != 0 || len(i.Places) != 0 || len(i.FieldPath) != 0 ||
		i.Type == 0 || int(i.Type) >= len(p.Types) || !typedIRProcessTypePresent(p.Types[i.Type].Go) {
		return fail()
	}
	origin, callable := typedIRStockFunctionSignatures(obj, p.Types[i.Type].Go)
	if !irStdSignature(origin, false, []types.Type{types.Typ[types.Int]}, nil) ||
		!typedIRProcessIdentical(origin, callable) || typedIRParamLen(origin.TypeParams()) != 0 {
		return fail()
	}
	input, err := irInterfaceValueType(p, f, i.Inputs[0])
	if err != nil || !typedIRProcessIdentical(input, types.Typ[types.Int]) {
		return fail()
	}
 return nil
}
func(u *typedIRProcessExitProvider)checkCall(f *IRFunction,i IRInstr)error{
 if e:=u.checkCallShape(f,i);e!=nil{return e}
 s:=u.transaction;source:=s.program.SourcePackage(f.Package)
 if !u.legacySourceOwner(source)&&!u.independent.ownsCall(f,i){
  return irUnsupported(i.Span,"ordinary os.Exit requires an actual admitted direct fmt dependency with the existing os startup edge or an independent direct process startup owner")
 }
 return s.checkExternalInstance(i)
}

func (u *typedIRProcessExitProvider) checkedSourceCensus() error {
	p := u.transaction.program
	for _, row := range p.Packages[1:] {
		pkg := row.Source
		if pkg == nil || pkg.Type == nil || pkg.Info == nil {
			return fmt.Errorf("missing actual generated process-exit source owner")
		}
  if (u.independent!=nil||u.streams!=nil)&&typedIRProcessExitDirectImport(pkg,u.os){
   if e:=pkg.typedIRProcessOriginal.validate(pkg);e!=nil{return e}
  }
		for _, file := range pkg.Files {
			allowed := map[*ast.Ident]bool{}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:linkname") {
						return fmt.Errorf("ordinary os.Exit cannot omit an unproved source linkname effect")
					}
				}
			}
			ast.Inspect(file, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok || call.Ellipsis.IsValid() {
					return true
				}
				var id *ast.Ident
				switch fun := ast.Unparen(call.Fun).(type) {
				case *ast.Ident:
					id = fun
				case *ast.SelectorExpr:
					id = fun.Sel
				}
				if id != nil {
					if obj, ok := pkg.Info.Uses[id].(*types.Func); ok && obj.Pkg() == u.os &&
						obj.Origin() == u.os.Scope().Lookup("Exit") {
						allowed[id] = true
					}
				}
				return true
			})
            if u.args!=nil{
                for id:=range u.args.allowed{allowed[id]=true}
            }
            if u.foldedArgs!=nil{
                for id:=range u.foldedArgs.allowed{allowed[id]=true}
            }
            if u.streams!=nil{for id:=range u.streams.allowed{allowed[id]=true}}
            if r:=u.transaction.owner.inheritedFile;r!=nil{
                if r.source.os!=u.os||r.q!=u.transaction.owner||r.source.bindings!=u.transaction.bindings{return fmt.Errorf("different retained File process source owner")}
                for id:=range r.allowed{allowed[id]=true}
            }
			var invalid bool
			ast.Inspect(file, func(node ast.Node) bool {
				if id, ok := node.(*ast.Ident); ok {
					if obj := pkg.Info.Uses[id]; obj != nil && obj.Pkg() == u.os && !allowed[id] {
						invalid = true
					}
				}
				return !invalid
			})
			if invalid {
				return fmt.Errorf("ordinary os.Exit cannot admit any other checked os source observation or retained function value")
			}
		}
	}
	return nil
}

// A prepared Args-only transaction has no process Exit operation.
// Recompute the actual independent canonical physical demand, including
// at final emission; the source role may never be inferred from a related
// os variable's separate readiness.
func typedIRProcessExitDemand(p *IRProgram,target *types.Package)bool{
    if p==nil||target==nil{return false}
    canonical,_:=target.Scope().Lookup("Exit").(*types.Func)
    if canonical==nil{return false}
    for _,fn:=range p.Functions{
        for _,block:=range fn.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            if obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok&&obj.Pkg()==target&&obj.Origin()==canonical{return true}
        }}
    }
    return false
}


func(u *typedIRProcessExitProvider) prepareFoldedImportOwners()(map[*types.Package]int,error){
    bad:=func()(map[*types.Package]int,error){return nil,fmt.Errorf("different actual folded-only os.Args importer or admitted fmt-to-os source edge")}
    if u==nil||u.transaction==nil||u.transaction.program==nil||u.transaction.owner==nil{return bad()}
    s:=u.transaction;p:=s.program
    proof:=u.args;if proof==nil{proof=u.foldedArgs}
    out:=map[*types.Package]int{}
    if proof==nil||len(proof.folded)==0{return out,nil}
    // A genuine operation in one importer never grants another
    // importer's source-only edge. Derive physical owners from the
    // exact existing checked Args/Exit operation geometry, not from
    // the standardUses ledger.
    physical:=map[*types.Package]bool{}
    if u.args!=nil{for f,rows:=range u.args.physical{
        for _,site:=range rows{
            src:=p.SourcePackage(f.Package)
            if src==nil||src!=site.source||src.Type==nil{return bad()}
            physical[src.Type]=true
        }
    }}
    for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
        if !u.matches(i.Symbol){continue}
        if !u.exit||u.checkCall(f,i)!=nil{return bad()}
        src:=p.SourcePackage(f.Package);if src==nil||src.Type==nil{return bad()}
        physical[src.Type]=true
    }}}
    bySource:=map[*Package]map[*ast.Ident]bool{}
    for expr,site:=range proof.folded{
        source:=site.source
        if source==nil||source.Type==nil||source.Info==nil||site.constant==nil||
            p.SourcePackage(p.packageIDs[source.Type])!=source{return bad()}
        if physical[source.Type]{continue}
        var id *ast.Ident
        switch x:=ast.Unparen(expr).(type){
        case *ast.Ident:id=x
        case *ast.SelectorExpr:id=x.Sel
        }
        if id==nil||source.Info.Uses[id]!=proof.variable||!proof.allowed[id]{return bad()}
        if bySource[source]==nil{bySource[source]=map[*ast.Ident]bool{}}
        if bySource[source][id]{return bad()};bySource[source][id]=true
    }
    for source,ids:=range bySource{
        if s.owner.standardUses[source.Type][u.os]||!s.owner.ownsStandardImport(source.Type,u.console){return bad()}
        actual:=false
        for _,dep:=range source.Type.Imports(){if dep==u.os{actual=true}}
        if !actual{return bad()}
        // No other os source observation (including an unentered
        // source function or an unrelated dormant Exit call) gets
        // permission from this independent folded-only import edge.
        for id,obj:=range source.Info.Uses{
            if obj!=nil&&obj.Pkg()==u.os&&!ids[id]{return bad()}
        }
        for _,owner:=range proof.source{if owner==source{return bad()}}
        imports:=0
        for _,file:=range source.Files{for _,im:=range file.Imports{
            pn:=source.Info.PkgNameOf(im)
            if pn!=nil&&pn.Imported()==u.os{
                if pn.Pkg()!=source.Type||pn.Name()=="_"{return bad()}
                imports++
            }
        }}
        if imports==0||len(ids)==0{return bad()}
        out[source.Type]=len(ids)
    }
    return out,nil
}

func(u *typedIRProcessExitProvider) ownsFoldedStandardImport(s *preparedTypedIRStock,source,dep *types.Package)bool{
    return u!=nil&&s!=nil&&u.transaction==s&&s.owner!=nil&&s.owner.stock==s&&
        source!=nil&&dep==u.os&&u.foldedOwners[source]>0&&
        !s.owner.standardUses[source][dep]&&u.revalidate(s)==nil
}

func prepareTypedIRProcessExit(s *preparedTypedIRStock) (*typedIRProcessExitProvider, error) {
	p := s.program
	var target *types.Package
	for _, row := range p.Packages[1:] {
		source := row.Source
		if source == nil || source.Type == nil {
			return nil, fmt.Errorf("missing generated process-exit source owner")
		}
		for _, dep := range source.Type.Imports() {
			if dep != nil && dep.Path() == "os" && p.StockPaths["os"] && p.packageIDs[dep] == 0 {
				if target != nil && target != dep {
					return nil, fmt.Errorf("different checked os.Exit stock identity")
				}
				target = dep
			}
		}
	}
    internal,err:=typedIRFlagInternalProcessCandidate(s)
    if err!=nil{return nil,err}
    if internal!=nil{
        if target!=nil{role,e:=typedIRFlagGenericDirectStreamRole(s,internal);if e!=nil{return nil,e};if role==nil||target!=internal.os{return nil,fmt.Errorf("different private flag backing and direct stream owner")}}
        target=internal.os
    }
	if target == nil {
		return nil, nil
	}
    active:=typedIRProcessExitDemand(p,target)
    argsActive:=typedIRProcessArgsDemand(p,target)
    streams:=s.owner.processStreams
    var foldedOnly *typedIRProcessArgs
	if !active&&!argsActive&&streams==nil&&internal==nil {
        if !typedIRProcessExitOrdinary(p){return nil,nil}
        var err error
        foldedOnly,err=typedIRProcessArgsSourceFor(s,target)
        if err!=nil{return nil,err}
        if foldedOnly==nil||len(foldedOnly.folded)==0{return nil,nil}
        if len(foldedOnly.source)!=0{return nil,fmt.Errorf("missing actual evaluated os.Args physical demand")}
	}
	if !typedIRProcessExitOrdinary(p) {
		return nil, fmt.Errorf("ordinary os.Exit requires a complete ordinary command without test, manual or native source substitutions")
	}
	actual, err := s.owner.actualStockPackage("os")
	if err != nil || actual != target || !target.Complete() || target.Name() != "os" {
		return nil, fmt.Errorf("different actual canonical os.Exit stock package")
	}
 var console *types.Package
 if p.StockPaths["fmt"]{
  console,err=s.owner.actualStockPackage("fmt")
  if err!=nil||console==nil||!console.Complete()||console.Name()!="fmt"{return nil,fmt.Errorf("ordinary os.Exit requires the actual canonical fmt import and its existing os startup edge")}
 }else if !active||argsActive||foldedOnly!=nil{
  return nil,fmt.Errorf("ordinary os.Exit requires the actual canonical fmt import and its existing os startup edge")
 }
 u:=&typedIRProcessExitProvider{transaction:s,os:target,console:console,exit:active,streams:streams,internalFlag:internal}
    if argsActive{
        u.args,err=prepareTypedIRProcessArgs(s,target,console)
        if err!=nil{return nil,err}
        for f,rows:=range u.args.physical{for pid:=range rows{
            if err:=s.owner.recordStandardUse(f.Package,f.Places[pid].Symbol);err!=nil{return nil,err}
        }}
    }else if internal!=nil{
        u.args,err=prepareTypedIRFlagInternalArgs(s,target,console,internal)
        if err!=nil{return nil,err}
    }else{
        u.foldedArgs=foldedOnly
        if u.foldedArgs==nil{
            u.foldedArgs,err=typedIRProcessArgsSourceFor(s,target)
            if err!=nil{return nil,err}
        }
        if u.foldedArgs!=nil&&len(u.foldedArgs.source)!=0{return nil,fmt.Errorf("missing actual evaluated os.Args physical demand")}
    }
 if streams!=nil{
  if streams.os!=target||streams.fmt!=console||(u.args!=nil&&(internal==nil||u.args.internalFlag!=internal))||u.foldedArgs!=nil||streams.stock!=nil{return nil,fmt.Errorf("unsupported mixed inherited stream and process argument proof")}
  if err:=streams.revalidateGeometry();err!=nil{return nil,err}
 }
 u.independent,err=u.prepareIndependentStartup()
 if err!=nil{return nil,err}
 if err:=u.checkedSourceCensus();err!=nil{return nil,err}
	for _, fn := range p.Functions {
		for _, block := range fn.Blocks[1:] {
			for _, i := range block.Instrs {
				if !u.matches(i.Symbol) {
					continue
				}
				if err := u.checkCall(fn, i); err != nil {
					return nil, err
				}
				if err := s.owner.recordStandardUse(fn.Package, i.Symbol); err != nil {
					return nil, err
				}
			}
		}
	}
	u.sourceProof, err = authenticateTypedIRProcessExitSourceMode(s.profile,u.independent!=nil)
	if err != nil {
		return nil, err
	}
    if u.streams!=nil{if err=authenticateTypedIRProcessStreamDescriptorBindings(s.profile);err!=nil{return nil,err}}
    u.foldedOwners,err=u.prepareFoldedImportOwners()
    if err!=nil{return nil,err}
    if !u.exit&&u.args==nil&&len(u.foldedOwners)==0&&u.streams==nil{return nil,fmt.Errorf("missing actual source-only os.Args import owner")}
    if u.streams!=nil{u.streams.stock=s}
	return u, nil
}

func (u *typedIRProcessExitProvider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
    if code,handled,err:=u.streams.instruction(e,i);handled||err!=nil{return code,handled,err}
    if u.args!=nil{
        if code,handled,err:=u.args.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
	if !u.matches(i.Symbol) {
		return "", false, nil
	}
    if !u.exit{return "",true,fmt.Errorf("missing independently prepared ordinary os.Exit demand")}
	s := u.transaction
	if e.p != s.program || e.interfaces != s.owner || e.interfaces.stock != s {
		return "", true, fmt.Errorf("different prepared os.Exit transaction")
	}
	if err := u.checkCall(e.fn, i); err != nil {
		return "", true, err
	}
 if !u.legacySourceOwner(s.program.SourcePackage(e.fn.Package))&&!u.independent.ownsEmitter(e,i){return "",true,fmt.Errorf("different prepared independent os.Exit emission site")}
	// Go syscall.Exit calls exit(int32(code)); the pinned Linux amd64
	// implementation terminates the whole process. Neither language's
	// deferred/user destruction code may run; direct stdout/stderr are
	// explicitly flushed, not Rust/Go user-defined buffered writers.
	return fmt.Sprintf("{ let __rg_exit_status = %s as i32;\nlet _ = ::std::io::Write::flush(&mut ::std::io::stdout());\nlet _ = ::std::io::Write::flush(&mut ::std::io::stderr());\n::std::process::exit(__rg_exit_status);\n}\n",
		e.value(i.Inputs[0])), true, nil
}

func (u *typedIRProcessExitProvider) revalidate(s *preparedTypedIRStock) error {
	if u == nil {
		return nil
	}
	if u.transaction != s || s.owner.stock != s || !typedIRProcessExitOrdinary(s.program) {
		return fmt.Errorf("different final ordinary os.Exit transaction")
	}
	proof, err := authenticateTypedIRProcessExitSourceMode(s.profile,u.independent!=nil)
	if err != nil || proof != u.sourceProof {
		return fmt.Errorf("selected ordinary os.Exit source/exit-hook effect proof changed")
	}
    if typedIRProcessExitDemand(s.program,u.os)!=u.exit{return fmt.Errorf("different actual final os.Exit demand")}
    internal,e:=typedIRFlagInternalProcessCandidate(s)
    if e!=nil{return e};if internal!=u.internalFlag{return fmt.Errorf("different actual final private flag process backing")}
    if u.internalFlag!=nil{
        if typedIRProcessArgsDemand(s.program,u.os)||u.exit!=typedIRFlagLogPairedExit(s,u.internalFlag)||u.foldedArgs!=nil||u.args==nil||u.args.internalFlag!=u.internalFlag{return fmt.Errorf("different actual zero direct user os process role")}
        fresh,err:=prepareTypedIRFlagInternalArgs(s,u.os,u.console,u.internalFlag)
        if err!=nil{return err}
        if !u.args.same(fresh){return fmt.Errorf("different actual final private flag Args receipt")}
    }else if typedIRProcessArgsDemand(s.program,u.os)!=(u.args!=nil){return fmt.Errorf("different actual final os.Args demand")}
    if u.internalFlag==nil&&u.args!=nil{
        fresh,err:=prepareTypedIRProcessArgs(s,u.os,u.console)
        if err!=nil{return err}
        if !u.args.same(fresh)||u.foldedArgs!=nil{return fmt.Errorf("different actual final os.Args source or physical receipt")}
    }else if u.internalFlag==nil{
        fresh,err:=typedIRProcessArgsSourceFor(s,u.os)
        if err!=nil{return err}
        if fresh!=nil&&len(fresh.source)!=0||!u.foldedArgs.same(fresh){return fmt.Errorf("different actual final folded-only os.Args source receipt")}
    }
    current,err:=u.prepareFoldedImportOwners()
    if err!=nil||len(current)!=len(u.foldedOwners){return fmt.Errorf("different actual final folded-only os.Args import owners")}
    for source,count:=range current{if u.foldedOwners[source]!=count{return fmt.Errorf("different actual final folded-only os.Args import owner")}}
    independent,err:=u.prepareIndependentStartup();if err!=nil||!u.independent.same(independent){return fmt.Errorf("different actual final independent process startup owner: %v",err)}
    if u.streams!=s.owner.processStreams{return fmt.Errorf("different actual final inherited process stream owner")}
    if u.streams!=nil{if err:=authenticateTypedIRProcessStreamDescriptorBindings(s.profile);err!=nil{return err}}
    if err:=u.streams.revalidate(s);err!=nil{return err}
	return u.checkedSourceCensus()
}

func (u *typedIRProcessExitProvider) receipt(s *preparedTypedIRStock) ([]byte, error) {
	if err := u.revalidate(s); err != nil {
		return nil, err
	}
    if u.internalFlag!=nil{return u.internalFlagReceipt(s)}
	var owners []string
	for source, deps := range s.owner.standardUses {
		if deps[u.os] {
   direct:=u.independent!=nil&&u.independent.owners[source]!=0
   if !direct&&(u.console==nil||!s.owner.ownsStandardImport(source,u.console)){return nil,fmt.Errorf("different final admitted redundant fmt-to-os edge")}
			owners = append(owners, source.Path())
		}
	}
    foldedOwners:=[]string{}
    for source:=range u.foldedOwners{
        foldedOwners=append(foldedOwners,source.Path())
        owners=append(owners,source.Path())
    }
    sort.Strings(foldedOwners)
	sort.Strings(owners)
	if len(owners) == 0 {
		return nil, fmt.Errorf("missing actual ordinary process-exit owner")
	}
	pins := make([]string, 0, len(typedIRProcessExitPins))
	for _, pin := range typedIRProcessExitPins {
  if u.independent!=nil&&u.console==nil&&pin.pkg=="fmt"{continue}
		pins = append(pins, pin.pkg+"/"+pin.file+"="+pin.digest)
	}
 if u.independent!=nil||u.streams!=nil{
  operation:=[]string{};if u.exit{operation=append(operation,"os.Exit(int)")};if u.streams!=nil{operation=append(operation,"fmt.Fprintf(inherited standard stream)")}
  startup:="existing_admitted_direct_fmt_to_os_edge_redundant"
  if u.independent!=nil{
   startup="checked_direct_os_process_owner_with_existing_iter_due_and_bounded_observable_startup"
   for _,pin:=range typedIRIndependentProcessStartupPins{pins=append(pins,pin.pkg+"/"+pin.file+"="+pin.digest)}
  }
  var descriptorPins []string
  if u.streams!=nil{
   descriptorPins=typedIRProcessStreamDescriptorReceiptPins()
   for _,pin:=range descriptorPins{if !typedIRProcessExitContainsOnce(pins,pin){pins=append(pins,pin)}}
  }
  receipt:=map[string]any{"schema":"go2rust-ordinary-process/v3","operations":operation,"startup":startup,"owners":owners,
    "selected_source_hook_census_sha256":u.sourceProof,"pinned_operation_source":pins,
    "independent_os_owners":u.independent.ownerNames(),"inherited_stream_owners":u.streams.ownerNames(),
    "supported_process_scope":"ordinary inherited valid blocking standard descriptors; no observable descriptor manipulation, resource-limit or poller interactions, subprocess or runtime hook observation; not universal OS startup equivalence",
    "test_coverage_and_race_hooks":"absent_in_selected_ordinary_profile"}
  if u.exit{receipt["exit_status"]="linux_amd64_int32_process_exit"}
  if u.streams!=nil{receipt["stream_sites"]=len(u.streams.sites);receipt["stream_descriptor_source_pins"]=descriptorPins}
  return json.MarshalIndent(receipt,"","  ")
 }
    if u.args!=nil{
        operations:=[]string{"os.Args"}
        if u.exit{operations=append(operations,"os.Exit(int)")}
        count:=0;for _,rows:=range u.args.physical{count+=len(rows)}
        receipt:=map[string]any{
            "schema":"go2rust-ordinary-process/v2",
            "operations":operations,
            "startup":"existing_admitted_direct_fmt_to_os_edge_redundant",
            "owners":owners,
            "selected_source_hook_census_sha256":u.sourceProof,
            "pinned_operation_source":pins,
            "args_source_heap_census_sha256":u.args.proof,
            "args_actual_checked_source_sites":len(u.args.source),
            "args_actual_folded_source_sites":len(u.args.folded),
            "args_actual_physical_loads":count,
            "args_storage":"shared_process_slice_raw_unix_bytes_authenticated_escaping_append_capacity",
            "test_coverage_and_race_hooks":"absent_in_selected_ordinary_profile",
        }
        if len(foldedOwners)!=0{receipt["args_folded_only_startup_owners"]=foldedOwners}
        return json.MarshalIndent(receipt,"","  ")
    }
    // Preserve the original Exit-only receipt for ordinary programs
    // with no Args source. Folded-only Args remain a checked source
    // observation, not an independently prepared process operation.
    if u.foldedArgs!=nil{
        operations:=[]string{}
        if u.exit{operations=append(operations,"os.Exit(int)")}
        receipt:=map[string]any{
            "schema":"go2rust-ordinary-process/v2",
            "operations":operations,
            "startup":"existing_admitted_direct_fmt_to_os_edge_redundant",
            "owners":owners,
            "selected_source_hook_census_sha256":u.sourceProof,
            "pinned_operation_source":pins,
            "args_actual_folded_source_sites":len(u.foldedArgs.folded),
            "args_actual_physical_loads":0,
            "test_coverage_and_race_hooks":"absent_in_selected_ordinary_profile",
        }
        if u.exit{receipt["exit_status"]="linux_amd64_int32_process_exit"}
        if len(foldedOwners)!=0{receipt["args_folded_only_startup_owners"]=foldedOwners}
        return json.MarshalIndent(receipt,"","  ")
    }
	return json.MarshalIndent(map[string]any{
		"schema": "go2rust-ordinary-process-exit/v1",
		"operation": "os.Exit(int)",
		"startup": "existing_admitted_direct_fmt_to_os_edge_redundant",
		"owners": owners,
		"selected_source_hook_census_sha256": u.sourceProof,
		"pinned_operation_source": pins,
		"test_coverage_and_race_hooks": "absent_in_selected_ordinary_profile",
		"exit_status": "linux_amd64_int32_process_exit",
	}, "", "  ")
}
