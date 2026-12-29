package compiler

// Source-only authority. This internal entry binds an authenticated set of
// ordinary module archives to one complete selected command graph and one
// canonical checker. It installs no native provider, initialization
// disposition or emitter option.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type typedIRArchivedModulePin struct {
	Path, Version, Sum, GoModSum, Language string
	Packages                               []string
}

type typedIRArchivedGraphPin struct {
	GoModSHA, GoSumSHA string
	LocalSourceSHA     map[string]string
	Modules            []typedIRArchivedModulePin
}

type typedIRArchivedGraph struct {
	checker         *typedIRLoader
	main            string
	pointerIdentity *typedIRArchivedPointerIdentity // exact ordinary checked immediate projection only
	opaque          []string
	capturedModules map[string]*typedIRArchivedModuleSnapshot
	// Retain original process profile, even where ordinary generation
	// would reject it. This is not a license to normalize GODEBUG.
	defaultGODEBUG string
	runtimeRoots *typedIRArchivedRuntimeRoots
	commandTasks map[string]string
	resourceForeign *typedIRArchivedResourceForeign // explicit resource v2 only
    ownedSource *typedIRArchivedOwnedSource // explicit owned archive source-only custody
    moduleLimit typedIRArchiveModuleLimit // exact ordinary admission profile, zero default
}

func typedIRArchivedMembers(cache string, p typedIRArchivedModulePin, sum []byte, remainingRetained int64, parser *typedIRArchiveDonorManifestParser) (*typedIRArchivedModuleSnapshot,error) {
    return typedIRArchivedMembersWithBudget(cache,p,sum,remainingRetained,parser,nil)
}
func typedIRArchivedMembersWithBudget(cache string, p typedIRArchivedModulePin, sum []byte, remainingRetained int64, parser *typedIRArchiveDonorManifestParser,work *typedIRArchiveWorkBudget) (out *typedIRArchivedModuleSnapshot, err error) {
	// The shared legacy H1 helper may report a bounded original-input
	// refusal. Streaming archive custody never changes its authority.
	defer func() {
		if r := recover(); r != nil {
			if reject, ok := r.(Reject); ok && reject.Code == externalSourceFeature {
				out, err = nil, fmt.Errorf("%s", reject.Detail)
			} else {
				panic(r)
			}
		}
	}()
	if !wholeExternalPath.MatchString(p.Path) || !wholeExternalVersion.MatchString(p.Version) ||
		p.Language!=""&&(!wholeExternalLanguage.MatchString(p.Language)||!version.IsValid("go"+p.Language)||
			version.Compare("go"+p.Language,"go1.26.3")>0) || !typedIRExternalSum(p.Sum) || !typedIRExternalSum(p.GoModSum) {
		return nil, fmt.Errorf("invalid archived dependency identity")
	}
	if err:=work.spend("pinned checksum input bytes",2*int64(len(sum)));err!=nil{return nil,err}
	for suffix, digest := range map[string]string{p.Version: p.Sum, p.Version + "/go.mod": p.GoModSum} {
		count := 0
		for _, line := range strings.Split(string(sum), "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 && f[0] == p.Path && f[1] == suffix {
				if len(f) != 3 || f[2] != digest {
					return nil, fmt.Errorf("archived dependency sum mismatch: %s", p.Path)
				}
				count++
			}
		}
		if count != 1 {
			return nil, fmt.Errorf("missing unique archived dependency sum: %s", p.Path)
		}
	}
	base := "cache/download/" + p.Path + "/@v/" + p.Version
	prefix := p.Path + "@" + p.Version + "/"
	dirs:=map[string]bool{}
	for _,pkg:=range p.Packages{
		if pkg==p.Path{dirs[""]=true;continue}
		rel,ok:=strings.CutPrefix(pkg,p.Path+"/")
		if !ok||!typedIRSelectedSourceRelative(rel){return nil,fmt.Errorf("invalid selected archived source directory: %s",pkg)}
		dirs[rel]=true
	}
	snapshot,hash,e:=typedIRArchiveReadModuleWithBudget(cache,base+".zip",prefix,dirs,remainingRetained,work)
	if e!=nil{return nil,e}
	if hash!=p.Sum{return nil,fmt.Errorf("archived dependency ZIP sum mismatch: %s",p.Path)}
	snapshot.archiveH1=hash
	member,found:=snapshot.members["go.mod"]
	modBound:=int64(16<<10)
	if work!=nil{
		if !found||!member.captured||member.size<0||member.size>modBound{return snapshot,fmt.Errorf("missing bounded archived dependency module file: %s",p.Path)}
		modBound=member.size
		if err:=work.spend("cached module manifest bytes",modBound+1);err!=nil{return snapshot,err}
	}
	if err:=typedIRArchiveChargeConfinedOpen(work,base+".mod","ZIP path work");err!=nil{return snapshot,err}
	mod,e:=externalSourceReadCache(cache,base+".mod",modBound)
	if e!=nil||!found||!member.captured||!bytes.Equal(mod,member.source)||
		wholeExternalHash1(map[string]string{"go.mod":externalSHA(mod)})!=p.GoModSum{
		return snapshot,fmt.Errorf("archived dependency Go language or module file mismatch: %s",p.Path)
	}
	snapshot.modSHA=externalSHA(mod)
	snapshot.manifest,e=parser.parse(mod,p)
	if e!=nil{return snapshot,fmt.Errorf("archived dependency Go language or module file mismatch: %s: %w",p.Path,e)}
	return snapshot,nil
}

// Narrow, directive-free module grammar. The actual pinned Go driver is
// still authority for MVS. This check binds the language and rules out a
// different module graph directive in the captured original bytes.
func typedIRArchivedModuleLanguage(raw []byte, p typedIRArchivedModulePin) bool {
	module, lang, inRequire := false, false, false
	require := func(f []string) bool {
		return len(f) == 2 && wholeExternalPath.MatchString(f[0]) && wholeExternalVersion.MatchString(f[1])
	}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if inRequire {
			if slices.Equal(f, []string{")"}) {
				inRequire = false
				continue
			}
			if !require(f) {
				return false
			}
			continue
		}
		switch {
		case slices.Equal(f, []string{"module", p.Path}) && !module:
			module = true
		case slices.Equal(f, []string{"go", p.Language}) && !lang:
			lang = true
		case slices.Equal(f, []string{"require", "("}):
			inRequire = true
		case f[0] == "require" && require(f[1:]):
		default:
			return false
		}
	}
	return module && lang==(p.Language!="") && !inRequire
}

func typedIRArchivedDirect(row typedIRSelectedListPackage, rows map[string]typedIRSelectedListPackage) ([]string, error) {
	names := map[string]bool{}
	for _, n := range append(slices.Clone(row.Imports), typedIRArchivedMapKeys(row.ImportMap)...) {
		if v := row.ImportMap[n]; v != "" {
			n = v
		}
		if n == "" || n == row.ImportPath || rows[n].ImportPath != n {
			return nil, fmt.Errorf("incomplete canonical dependency edge: %s", row.ImportPath)
		}
		names[n] = true
	}
	out := typedIRArchivedMapKeys(names)
	sort.Strings(out)
	return out, nil
}

func typedIRArchivedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func typedIRArchivedSelectedForeign(row GoPackage) bool {
	return len(row.CgoFiles)+len(row.SFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+
		len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) != 0
}

func typedIRArchivedForeign(row GoPackage) bool {
	return typedIRArchivedSelectedForeign(row)||len(row.IgnoredOtherFiles)!=0
}

// Shared physical archive package identity. This proves only selected
// location and module identity; the ordinary emitter preflight retains
// its separate strict metadata/build/source rules below.
func typedIRArchivedPackageLocation(cache string,row typedIRSelectedListPackage,p typedIRArchivedModulePin,archive *typedIRArchivedModuleSnapshot)(string,string,string,error){
	pkg := row.GoPackage
	m := pkg.Module
	if archive==nil||m == nil || pkg.Standard || !pkg.DepOnly || pkg.Name == "main" || m.Main || m.Replace != nil || m.Path != p.Path || m.Version != p.Version ||
		m.Sum != p.Sum || m.GoModSum != p.GoModSum || m.GoVersion != p.Language || len(row.ImportMap) != 0 {
		return "","","",fmt.Errorf("invalid selected archived package metadata: %s", pkg.ImportPath)
	}
	sub, root := p.Path+"@"+p.Version, p.Path+"@"+p.Version
	prefix := ""
	if pkg.ImportPath != p.Path {
		suffix := strings.TrimPrefix(pkg.ImportPath, p.Path+"/")
		if suffix == pkg.ImportPath || !typedIRSelectedSourceRelative(suffix) {
			return "","","",fmt.Errorf("archived source package outside module")
		}
		sub += "/" + suffix
		prefix = suffix + "/"
	}
	dir := filepath.Join(cache, filepath.FromSlash(sub))
	if pkg.Dir != dir || m.Dir != filepath.Join(cache, filepath.FromSlash(root)) {
		return "","","",fmt.Errorf("different actual archived package directory")
	}
	return dir,sub,prefix,nil
}

func typedIRArchivedPackageFiles(cache string, row typedIRSelectedListPackage, p typedIRArchivedModulePin, archive *typedIRArchivedModuleSnapshot) (map[string][]byte, error) {
    return typedIRArchivedPackageFilesWithResourceIntent(cache,row,p,archive,false)
}
func typedIRArchivedPackageFilesWithResourceIntent(cache string,row typedIRSelectedListPackage,p typedIRArchivedModulePin,
    archive *typedIRArchivedModuleSnapshot,resource bool)(map[string][]byte,error){
    return typedIRArchivedPackageFilesWithPolicies(cache,row,p,archive,resource,nil)
}
func typedIRArchivedPackageFilesWithPolicies(cache string,row typedIRSelectedListPackage,p typedIRArchivedModulePin,
    archive *typedIRArchivedModuleSnapshot,resource bool,ordinary *typedIRGoEnvironment)(map[string][]byte,error){
	pkg:=row.GoPackage
    if ordinary!=nil{
        if resource||!typedIRDependencyCapsuleProfile(*ordinary)||cache!=ordinary.GOMODCACHE||typedIRArchivedSelectedForeign(pkg){
            return nil,fmt.Errorf("invalid selected archived package metadata: %s",pkg.ImportPath)
        }
    }else if typedIRArchivedForeign(pkg)&&!(resource&&typedIRArchivedResourceOnlyAssembly(pkg)){
        return nil,fmt.Errorf("invalid selected archived package metadata: %s",pkg.ImportPath)
    }
	dir,sub,prefix,locationErr:=typedIRArchivedPackageLocation(cache,row,p,archive)
	if locationErr!=nil{return nil,locationErr}
	files,e:=typedIRArchiveSelectedGoInventoryWithIgnoredAssembly(dir,row,archive,prefix,ordinary)
	if e!=nil{return nil,e}
	// Preserve the complete actual selected package subtree proof,
	// including every inert member, without retaining non-source bodies.
	// The exact original ZIP Go bytes remain the parser input.
	if err:=archive.verifySubtree(cache,sub,prefix);err!=nil{
		return nil,fmt.Errorf("archived extracted package inventory differs: %s: %w",pkg.ImportPath,err)
	}
	return files, nil
}

// The caller must obtain input from the ordinary readonly go-list driver
// under profile, from the same stable trusted cache used below. Opaque
// packages remain source-check-only Go export evidence; this routine is
// deliberately not wired to the emitting CLI route.
func checkTypedIRArchivedSourceGraph(root string, profile typedIRGoEnvironment, input []typedIRSelectedListPackage,
    pin typedIRArchivedGraphPin,reports ...*typedIRArchiveAdmissionReport)(*typedIRArchivedGraph,error){
    return checkTypedIRArchivedSourceGraphWithResourceIntent(root,profile,input,pin,false,reports...)
}
func checkTypedIRArchivedSourceGraphWithResourceIntent(root string,profile typedIRGoEnvironment,input []typedIRSelectedListPackage,
    pin typedIRArchivedGraphPin,resource bool,reports ...*typedIRArchiveAdmissionReport)(*typedIRArchivedGraph,error){
    return checkTypedIRArchivedSourceGraphWithPolicies(root,profile,input,pin,resource,false,reports...)
}
func checkTypedIRArchivedSourceGraphWithOwnedIntent(root string,profile typedIRGoEnvironment,input []typedIRSelectedListPackage,
    pin typedIRArchivedGraphPin,reports ...*typedIRArchiveAdmissionReport)(*typedIRArchivedGraph,error){
    return checkTypedIRArchivedSourceGraphWithPolicies(root,profile,input,pin,false,true,reports...)
}
// Preserve exact default admission behavior. Explicit expanded requests get\n// distinct profile, graph-row and module-count refusal details.
func typedIRArchivedSourceAdmissionLimits(profile typedIRGoEnvironment,packageRows,modulePins int,limit typedIRArchiveModuleLimit)error{
    allowed,err:=limit.effective();if err!=nil{return err}
    if limit==0{
        if !typedIRDependencyCapsuleProfile(profile)||packageRows<1||packageRows>512||modulePins<1||modulePins>allowed{
            return fmt.Errorf("archived source checker requires the fixed ordinary cached Go profile")
        }
        return nil
    }
    if !typedIRDependencyCapsuleProfile(profile){
        return fmt.Errorf("archived source checker requires the fixed ordinary cached Go profile (profile accepted=false; selected package rows=%d; external module pins=%d)",packageRows,modulePins)
    }
    if packageRows<1||packageRows>512||modulePins<1||modulePins>allowed{
        return fmt.Errorf("archived source checker selected graph outside fixed admission limits (profile accepted=true; selected package rows=%d, allowed 1..512; external module pins=%d, allowed 1..%d)",packageRows,modulePins,allowed)
    }
    return nil
}
func checkTypedIRArchivedSourceGraphWithPolicies(root string,profile typedIRGoEnvironment,input []typedIRSelectedListPackage,
    pin typedIRArchivedGraphPin,resource,owned bool,reports ...*typedIRArchiveAdmissionReport)(*typedIRArchivedGraph,error){
    return checkTypedIRArchivedSourceGraphWithModuleLimit(root,profile,input,pin,resource,owned,0,reports...)
}
func checkTypedIRArchivedSourceGraphWithModuleLimit(root string,profile typedIRGoEnvironment,input []typedIRSelectedListPackage,
    pin typedIRArchivedGraphPin,resource,owned bool,limit typedIRArchiveModuleLimit,reports ...*typedIRArchiveAdmissionReport)(*typedIRArchivedGraph,error){
	return checkTypedIRArchivedSourceGraphSelection(root, profile, input, pin, resource, owned, limit, nil, nil, reports...)
}

func checkTypedIRArchivedSourceGraphSelection(root string, profile typedIRGoEnvironment, input []typedIRSelectedListPackage,
	pin typedIRArchivedGraphPin, resource, owned bool, limit typedIRArchiveModuleLimit, unit *typedIRArchivedUnitSource, probe *exec.Cmd, reports ...*typedIRArchiveAdmissionReport) (out *typedIRArchivedGraph, failure error) {
    if resource&&owned||limit!=0&&(resource||owned)||unit!=nil&&(resource||owned||limit!=0||len(reports)!=0&&reports[0]!=nil){return nil,fmt.Errorf("different explicit archive source policies")}
	if len(reports)>1{return nil,fmt.Errorf("different archive source admission diagnostic transaction")}
	var admission *typedIRArchiveAdmissionReport
	if len(reports)==1{admission=reports[0]}
	defer func(){
		if admission!=nil&&admission.Schema!=""&&failure!=nil{admission.NormalFailure=failure.Error()}
	}()
	if err:=typedIRArchivedSourceAdmissionLimits(profile,len(input),len(pin.Modules),limit);err!=nil{return nil,err}
	work:=newTypedIRArchiveWorkBudget(limit)
	if q, e := filepath.EvalSymlinks(root); e != nil || q != root {
		return nil, fmt.Errorf("different canonical archived source command root")
	}
	if _, e := os.Lstat(filepath.Join(root, "@modules")); !os.IsNotExist(e) {
		return nil, fmt.Errorf("reserved archive source namespace occupied")
	}
	mod, e := externalSourceReadCache(root, "go.mod", 1<<20)
	if e != nil || externalSHA(mod) != pin.GoModSHA {
		return nil, fmt.Errorf("selected command go.mod pin mismatch")
	}
	sum, e := externalSourceReadCache(root, "go.sum", 1<<20)
	if e != nil || externalSHA(sum) != pin.GoSumSHA {
		return nil, fmt.Errorf("selected command go.sum pin mismatch")
	}
	rows := map[string]typedIRSelectedListPackage{}
	source := map[string]bool{}
	main := ""
	for _, row := range input {
		p := row.GoPackage
		if p.ImportPath == "" || rows[p.ImportPath].ImportPath != "" || p.ForTest != "" || p.Standard != p.Goroot ||
			(!p.Standard && (p.Module == nil || p.Module.Replace != nil)) {
			return nil, fmt.Errorf("invalid original selected source graph row")
		}
		if p.Module != nil && p.Module.Main {
			source[p.ImportPath] = true
		}
		if !p.DepOnly {
			if main != "" || p.Module == nil || !p.Module.Main || unit == nil && p.Name != "main" || unit != nil && p.ImportPath != unit.base {
				return nil, fmt.Errorf("expected one actual selected main command")
			}
			main = p.ImportPath
		}
		rows[p.ImportPath] = row
	}
	if main == "" {
		return nil, fmt.Errorf("missing actual selected main command")
	}
	planned := map[string]typedIRArchivedModulePin{}
	modules := map[string]bool{}
	externalPackages:=0
	for _, m := range pin.Modules {
		if !limit.permitsOwnerPackages(len(m.Packages)) || modules[m.Path] {
			if limit!=0&&!limit.permitsOwnerPackages(len(m.Packages)){
				return nil,fmt.Errorf("expanded archived source module %s selected package rows=%d, allowed 1..%d (selected package rows=%d; external module pins=%d)",m.Path,len(m.Packages),limit.ownerPackageLimit(),len(input),len(pin.Modules))
			}
			return nil, fmt.Errorf("invalid archived source module selection")
		}
		modules[m.Path] = true
		externalPackages+=len(m.Packages)
		for _, name := range m.Packages {
			if source[name] || rows[name].ImportPath != name {
				return nil, fmt.Errorf("invalid or duplicate archived source owner: %s", name)
			}
			planned[name] = m
			source[name] = true
		}
	}
	if !limit.permitsExternalPackages(externalPackages){
		return nil,fmt.Errorf("expanded archived source selected external package rows=%d, allowed 1..%d (selected package rows=%d; external module pins=%d)",externalPackages,typedIRArchiveExpandedPackageLimit,len(input),len(pin.Modules))
	}
	names := typedIRArchivedMapKeys(rows)
	sort.Strings(names)
	direct := map[string][]string{}
	for _, n := range names {
		r := rows[n]
		edges, err := typedIRArchivedDirect(r, rows)
		if err != nil {
			return nil, err
		}
		direct[n] = edges
		if source[n] && len(r.ImportMap) != 0 {
			return nil, fmt.Errorf("mapped imports in selected source owner: %s", n)
		}
		for _, to := range edges {
			if !source[n] && source[to] {
				return nil, fmt.Errorf("opaque package imports selected archived source: %s -> %s", n, to)
			}
		}
	}
	var runtimeRoots *typedIRArchivedRuntimeRoots
	var commandTasks map[string]string
	var err error
	defaultGODEBUG := rows[main].DefaultGODEBUG
	if unit == nil {
		runtimeRoots, err = typedIRArchivedRuntimeRootPlan(rows, direct, main)
		if err != nil {
			return nil, err
		}
		if probe != nil && !resource && !owned && limit == 0 && typedIRArchivedSourceSiblings(runtimeRoots.EffectiveOrder, rows, direct) {
			if profile.GOCACHEPROG != "" {
				return nil, fmt.Errorf("archived executable requires the pinned Go task graph")
			}
			commandTasks, err = typedIRExecutableInitTasks(rows, direct, main, func(id string) string { return id }, profile, probe, captureTypedIRStartupSDK(profile.GOROOT))
			if err != nil {
				return nil, err
			}
			runtimeRoots, err = typedIRArchivedRuntimeRootPlanWithPriorities(rows, direct, main, commandTasks)
			if err != nil {
				return nil, err
			}
		}
	} else {
		driver, err := externalSourceReadCache(profile.GOROOT, typedIRArchivedUnitDriver, 512<<10)
		if err != nil || externalSHA(driver) != typedIRArchivedUnitDriverSHA {
			return nil, fmt.Errorf("different pinned Go original unit driver")
		}
		runtimeRoots, defaultGODEBUG = unit.runtimeRoots, unit.defaultGODEBUG
	}
	if err=typedIRAuthenticateArchivedRuntimeRoots(profile,rows,runtimeRoots);err!=nil{return nil,err}
	c := &Compiler{root: root, fs: token.NewFileSet(), pkgs: map[string]*Package{}, files: map[string][]byte{}, workspaceOff: true}
	l := &typedIRLoader{c: c, sizes: types.SizesFor("gc", "amd64"), captured: map[*ast.File][]byte{}, archivedImplicitLanguage: map[*Package]string{}}
	result := &typedIRArchivedGraph{checker: l, main: main, capturedModules: map[string]*typedIRArchivedModuleSnapshot{}, defaultGODEBUG: defaultGODEBUG,runtimeRoots:runtimeRoots,moduleLimit:limit}
	result.commandTasks = commandTasks
	if resource{
        if admission!=nil{return nil,fmt.Errorf("explicit archived resource transaction does not grant diagnostic authority")}
        result.resourceForeign,err=newTypedIRArchivedResourceForeign(c,profile)
        if err!=nil{return nil,err}
    }
	manifestParser,err:=newTypedIRArchiveDonorManifestParser(root,profile)
	if err!=nil{return nil,err}
	manifestParser.work=work
	admission.start(pin)
	if admission!=nil&&limit!=0{admission.ArchiveModuleLimit=int(limit);admission.SelectedPackageRows=len(input);admission.ExternalModulePins=len(pin.Modules);admission.ExternalPackageRows=externalPackages}
	var retained int64
	var first error
	failedModules:=map[string]error{}
	for _,m:=range pin.Modules{
		data,err:=typedIRArchivedMembersWithBudget(profile.GOMODCACHE,m,sum,typedIRArchiveSelectedBytesMax-retained,manifestParser,work)
		admission.module(m,data,err)
		if err!=nil{
			if admission==nil{return nil,err}
			if first==nil{first=err}
			failedModules[m.Path]=err
			// No failed module supplies source or a retained byte grant.
			// An authenticated ZIP whose manifest refused can still
			// contribute observed H1/SHA evidence in its report row.
			continue
		}
		retained+=data.retainedBytes
		result.capturedModules[m.Path]=data
	}
    if owned{
        // Actual checked-source acquisition can be broader than
        // emitting body eligibility only in this distinct explicit
        // profile. No diagnostic row is treated as source authority:
        // the fresh, complete actual checker object registry itself
        // and independently authenticated module/native custody are
        // retained. Actual source effects remain unproved.
        checked,registry:=typedIRArchiveCheckedSourceRegistry(root,profile,rows,source,planned,direct,pin,result.capturedModules,failedModules,main)
        if admission!=nil{
            admission.DiagnosticCheckedSource=checked
            admission.OwnedSourcePolicy=typedIROwnedV11SourcePolicy
            admission.Complete=true
            if checked!=nil{for _,owner:=range checked.Packages{
                status:="owned_archive_source_refused";var e error
                if owner.Status=="source_typechecked"{status="owned_archive_source_only_checked"}else{e=fmt.Errorf("%s: %s",owner.Status,owner.Failure)}
                admission.pkg(rows[owner.Package],status,e)
            }}
        }
        if first!=nil{return nil,first}
        if registry==nil||checked==nil{
            if checked!=nil{
                for _,owner:=range checked.Packages{if owner.Status!="source_typechecked"{return nil,fmt.Errorf("archived owned source registry refused %s: %s",owner.Package,owner.Failure)}}
                if checked.Failure!=""{return nil,fmt.Errorf("archived owned source registry refused: %s",checked.Failure)}
            }
            return nil,fmt.Errorf("incomplete actual archived owned selected checked source registry")
        }
        evidence,e:=newTypedIRArchivedOwnedSource(root,profile,registry,checked,rows,source,planned,result.capturedModules,pin,main)
        if e!=nil{return nil,e}
        result.checker=registry;result.ownedSource=evidence
        for _,name:=range names{if !source[name]{result.opaque=append(result.opaque,name)}}
        if admission!=nil{
            admission.TypecheckStarted=true
            // Actual source-only custody of selected native inputs and
            // export archive bytes. No object is executed or linked.
            admission.OwnedSourceNativeInputs=evidence.native
        }
        return result,nil
    }
	localFiles := map[string]bool{}
	var pointerFiles []typedIRArchivedPointerFile
	for _, name := range names {
		row := rows[name]
		if !source[name] {
			result.opaque = append(result.opaque, name)
			continue
		}
		if authority,ok:=planned[name];ok&&failedModules[authority.Path]!=nil{
			admission.pkg(row,"blocked_by_module",failedModules[authority.Path])
			continue
		}
		// Isolate each selected owner's source-only preflight. A
		// diagnostic census can keep measuring independent owners
		// without publishing or type-checking any partial graph.
		preflight:=func()error{
		p := &Package{GoPackage: row.GoPackage}
		var archived map[string][]byte
		if authority, ok := planned[name]; ok {
			var err error
            var ordinary *typedIRGoEnvironment
            if !resource{ordinary=&profile}
			archived, err = typedIRArchivedPackageFilesWithPolicies(profile.GOMODCACHE,row,authority,
                result.capturedModules[authority.Path],resource,ordinary)
			if err != nil {
				return err
			}
            if resource&&typedIRArchivedForeign(row.GoPackage){
                if err=result.resourceForeign.collectPackage(row,authority,result.capturedModules[authority.Path]);err!=nil{return err}
            }
			if authority.Language==""{
				if err=typedIRAuthenticateArchivedImplicitLanguage(profile);err!=nil{return err}
				l.archivedImplicitLanguage[p]="1.16"
			}
		} else {
			dir, e := filepath.EvalSymlinks(row.Dir)
			compiled, compErr := typedIRStockInventoryNames(row.Dir, row.CompiledGoFiles, true)
			if e != nil || dir != row.Dir || !in(root, dir) || row.Module.Dir != root || typedIRArchivedForeign(row.GoPackage) ||
				((compErr != nil || !slices.Equal(row.GoFiles, compiled) || len(compiled) == 0) && !unit.matchesLocalFiles(row)) {
				return fmt.Errorf("different actual local source package inventory: %s", name)
			}
		}
		for _, file := range row.GoFiles {
			var raw []byte
			var logical string
			if archived != nil {
				authority := planned[name]
				logical = path.Join("@modules", authority.Path+"@"+authority.Version, strings.TrimPrefix(strings.TrimPrefix(name, authority.Path), "/"), file)
				raw = archived[file]
			} else {
				rel, err := filepath.Rel(root, filepath.Join(row.Dir, file))
				logical = filepath.ToSlash(rel)
				if err != nil || !typedIRSelectedSourceRelative(logical) || localFiles[logical] {
					return fmt.Errorf("invalid local archived graph source identity")
				}
				localFiles[logical] = true
				raw, err = externalSourceReadCache(root, logical, 8<<20)
				if err != nil || externalSHA(raw) != pin.LocalSourceSHA[logical] {
					return fmt.Errorf("local archived graph source pin mismatch: %s", logical)
				}
			}
			f, err := parser.ParseFile(c.fs, filepath.Join(root, filepath.FromSlash(logical)), raw, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			if f.Name.Name!=row.Name{return fmt.Errorf("different actual selected source package name: %s",logical)}
			for _,group:=range f.Comments{
				for _,comment:=range group.List{
					if err:=typedIRArchiveSourceComment(comment.Text);err!=nil&&!(resource&&len(row.SFiles)!=0&&typedIRArchivedResourceBodylessComment(f,comment)){return fmt.Errorf("%s: %s",err.Error(),logical)}
				}
			}
			var pointerFile *typedIRArchivedPointerFile
			for _, im := range f.Imports {
				dep, err := strconv.Unquote(im.Path.Value)
				if err != nil || dep == "C" || !slices.Contains(direct[name], dep) {
					return fmt.Errorf("unproved selected source import: %s", logical)
				}
				if dep == "unsafe" {
					if archived == nil || resource || pointerFile != nil {
						return fmt.Errorf("unproved selected source import: %s", logical)
					}
					candidate, ok := typedIRProvisionalArchivedPointerFile(p, f, im, logical)
					if !ok { return fmt.Errorf("unproved selected source import: %s", logical) }
					pointerFile = &candidate
				}
			}
			if pointerFile != nil { pointerFiles = append(pointerFiles, *pointerFile) }
			p.Files = append(p.Files, f)
			l.captured[f] = bytes.Clone(raw)
		}
		c.pkgs[name] = p
		return nil
		}
		err:=preflight()
		if err!=nil{
			admission.pkg(row,"refused",err)
			if admission==nil{return nil,err}
			if first==nil{first=err}
		}else{
			admission.pkg(row,"source_preflight_checked",nil)
		}
	}
	if admission!=nil{admission.Complete=true}
	if first!=nil{
		if admission!=nil{admission.DiagnosticCheckedSource=typedIRArchiveDiagnosticCheckSourceWithCensus(root,profile,rows,source,planned,direct,pin,result.capturedModules,failedModules,main,admission.DiagnosticCensusOnly,admission.DiagnosticFocus,admission.DiagnosticLocalBody,admission.DiagnosticLocalFragment,admission.focusRoute())}
		return nil,first
	}
	if len(localFiles) != len(pin.LocalSourceSHA) {
		return nil, fmt.Errorf("local archived graph source manifest not exact")
	}
	if admission!=nil&&(admission.DiagnosticFocusCutsOnly||admission.DiagnosticFocusCutLocalIR){
        admission.DiagnosticCheckedSource=typedIRArchiveDiagnosticCheckSourceWithCensus(root,profile,rows,source,planned,direct,pin,result.capturedModules,failedModules,main,admission.DiagnosticCensusOnly,admission.DiagnosticFocus,admission.DiagnosticLocalBody,admission.DiagnosticLocalFragment,admission.focusRoute())
        admission.DiagnosticFocusCutsOnlyStop=true
        return nil,fmt.Errorf("explicit root cuts-only checked source report stop")
    }
	if admission!=nil&&admission.DiagnosticLocalFragment{
		admission.DiagnosticCheckedSource=typedIRArchiveDiagnosticCheckSourceWithCensus(root,profile,rows,source,planned,direct,pin,result.capturedModules,failedModules,main,admission.DiagnosticCensusOnly,admission.DiagnosticFocus,admission.DiagnosticLocalBody,true,admission.focusRoute())
		admission.DiagnosticFragmentOnlyStop=true
		return nil,fmt.Errorf("explicit focused local fragment report-only observation; normal source preflight complete")
	}
	if admission!=nil{admission.TypecheckStarted=true}
	l.external = importer.ForCompiler(c.fs, "gc", func(n string) (io.ReadCloser, error) {
		if source[n] || !filepath.IsAbs(rows[n].Export) {
			return nil, fmt.Errorf("missing opaque export or duplicate archived source owner: %s", n)
		}
		return os.Open(rows[n].Export)
	})
	c.ext = l.external
	for _, n := range names {
		if source[n] {
			p, err := l.check(n)
			if err != nil {
				return nil, err
			}
			if p == nil || p.Path() != n || !p.Complete() {
				return nil, fmt.Errorf("different canonical archived checker identity: %s", n)
			}
		}
	}
	for _, n := range names {
		p := c.pkgs[n]
		if p == nil {
			continue
		}
		actual := make([]string, 0, len(p.Type.Imports()))
		for _, dep := range p.Type.Imports() {
			im := dep.Path()
			other, err := l.check(im)
			if err != nil || other != dep {
				return nil, fmt.Errorf("duplicate actual checked package identity: %s -> %s", n, im)
			}
			actual = append(actual, im)
		}
		sort.Strings(actual)
		if !slices.Equal(actual, direct[n]) {
			return nil, fmt.Errorf("different checked archive source import graph: %s", n)
		}
	}
	result.pointerIdentity, err = typedIRBindArchivedPointerIdentity(root, c.fs, pointerFiles)
	if err != nil { return nil, err }
	if resource{
        if result.resourceForeign==nil{return nil,fmt.Errorf("missing explicit archived resource foreign custody")}
        if err=result.resourceForeign.bind(l);err!=nil{return nil,err}
    }
	return result, nil
}
