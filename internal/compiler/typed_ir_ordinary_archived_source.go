package compiler

// This first ordinary multi-module profile compiles primary Go sources, not
// dependency capsules. The actual cache-only Go driver selects every source
// owner. No caller manifest can select a subset, designate an opaque provider,
// substitute bytes, or grant initialization. The cache and Go SDK are part of
// the trusted local toolchain; archive/module integrity comes from go.sum.
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"io"
	"maps"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// The selected main module is a local Go graph identity, never an
// external cache archive path. A valid root-domain module may consist
// of just one safe component. Retain the existing lowercase segment
// rules and actual Go driver authority; external archive paths still
// require the already authenticated multi-component grammar.
var typedIRArchivedMainRootPath = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9_-])?$`)
func typedIRArchivedMainModulePath(name string)bool{
    return wholeExternalPath.MatchString(name)||typedIRArchivedMainRootPath.MatchString(name)
}

type typedIROrdinaryArchivedOrigin struct {
	logical, physical, owner string
}

type typedIROrdinaryArchivedSource struct {
	root, cache       string
	probe             *exec.Cmd
	envArgs, listArgs []string
	env               typedIRGoEnvironment
	sdk               typedIRStartupSDK
	rows              []typedIRSelectedListPackage
	unit              *typedIRArchivedUnitSource
	pin               typedIRArchivedGraphPin
	graph             *typedIRArchivedGraph
	compatibility     *typedIRArchivedCompatibility
	origins           map[*ast.File]typedIROrdinaryArchivedOrigin
	resourceForeignUse *typedIRSelectedSourceUseProof // final explicit resource v2 no-entry proof
    ownedAuthor bool // internal author-only checked source registry, never emission
    moduleLimit typedIRArchiveModuleLimit // exact selected ordinary archive profile
}

func typedIRArchiveSelectedRows(raw []byte) ([]typedIRSelectedListPackage, error) {
	rows := []typedIRSelectedListPackage{}
	d := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row typedIRSelectedListPackage
		if err := d.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if len(rows) == 512 {
			return nil, fmt.Errorf("archived ordinary Go package inventory exceeds bound")
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func typedIRArchivedRowsContainDependency(raw []byte) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row GoPackage
		if d.Decode(&row) != nil {
			return false
		} // the ordinary decoder retains its exact diagnostics
		if !row.Standard && row.Module != nil && !row.Module.Main {
			return true
		}
	}
}

func (s *typedIROrdinaryArchivedSource) captureInputs() ([]byte, []byte, error) {
	mod, err := externalSourceReadCache(s.root, "go.mod", 1<<20)
	if err != nil {
		return nil, nil, fmt.Errorf("archived ordinary source requires a regular local go.mod")
	}
	sum, err := externalSourceReadCache(s.root, "go.sum", 1<<20)
	if err != nil {
		return nil, nil, fmt.Errorf("archived ordinary source requires a regular local go.sum")
	}
	return mod, sum, nil
}

func (s *typedIROrdinaryArchivedSource) selectRows() ([]byte, []typedIRSelectedListPackage, error) {
	raw, err := typedIRGoCommandOutput(typedIRFrozenGoCommand(s.probe, s.probe.Env, s.envArgs...), "env")
	if err != nil {
		return nil, nil, err
	}
	var wanted typedIRGoEnvironment
	if err = json.Unmarshal(raw, &wanted); err != nil {
		return nil, nil, err
	}
	if wanted != s.env {
		return nil, nil, fmt.Errorf("different actual archived ordinary toolchain/cache profile")
	}
	raw, err = typedIRGoCommandOutput(typedIRFrozenGoCommand(s.probe, s.probe.Env, s.listArgs...), "list")
	if err != nil {
		return nil, nil, err
	}
	rows, err := typedIRArchiveSelectedRows(raw)
	return raw, rows, err
}

func (s *typedIROrdinaryArchivedSource) pins(rows []typedIRSelectedListPackage, mod, sum []byte) (typedIRArchivedGraphPin, error) {
	ret := typedIRArchivedGraphPin{GoModSHA: externalSHA(mod), GoSumSHA: externalSHA(sum), LocalSourceSHA: map[string]string{}}
	groups := map[string]*typedIRArchivedModulePin{}
	var mainPath, mainLanguage string
	for _, row := range rows {
		if row.Module != nil && row.Module.Replace != nil || len(row.ImportMap) != 0 && !row.Standard {
			return ret, fmt.Errorf("unsupported archived ordinary module identity or import remap: %s", row.ImportPath)
		}
		if row.DepOnly {
			continue
		}
		if mainPath != "" || row.Module == nil || !row.Module.Main || row.Module.Replace != nil ||
			s.unit == nil && row.Name != "main" || !typedIRArchivedLanguageValid(row.Module.GoVersion) {
			return ret, fmt.Errorf("unsupported archived ordinary command module or declared language: %s", row.ImportPath)
		}
		mainPath, mainLanguage = row.Module.Path, row.Module.GoVersion
	}
	// No alternate graph or process directives. The accepted trailing
	// indirect marker is standard Go syntax and grants no separate owner.
	if !typedIRArchivedMainModulePath(mainPath) ||
		!typedIRArchivedModuleLanguage(bytes.ReplaceAll(mod, []byte(" // indirect"), nil), typedIRArchivedModulePin{Path: mainPath, Language: mainLanguage}) {
		return ret, fmt.Errorf("unsupported archived ordinary main module manifest")
	}
	for _, row := range rows {
		if row.Standard && row.Goroot {
			continue
		}
		m := row.Module
		if m == nil || m.Replace != nil || row.Standard || row.Goroot || row.ForTest != "" || len(row.ImportMap) != 0 {
			return ret, fmt.Errorf("unsupported archived ordinary module identity or import remap: %s", row.ImportPath)
		}
		if m.Main {
			if !filepath.IsAbs(row.Dir) || filepath.Clean(row.Dir) != row.Dir || !in(s.root, row.Dir) || m.Dir != s.root {
				return ret, fmt.Errorf("different archived ordinary local owner: %s", row.ImportPath)
			}
			rel, err := filepath.Rel(s.root, row.Dir)
			expected := path.Join(mainPath, filepath.ToSlash(rel))
			if s.unit != nil && row.ImportPath == s.unit.external && expected == s.unit.base {
				expected = s.unit.external
			}
			if err != nil || m.Path != mainPath || m.GoVersion != mainLanguage ||
				row.ImportPath != expected || m.Version != "" || m.Sum != "" || m.GoModSum != "" {
				return ret, fmt.Errorf("different actual archived ordinary main-module package identity: %s", row.ImportPath)
			}
			for _, name := range row.GoFiles {
				if filepath.Base(name) != name || !strings.HasSuffix(name, ".go") {
					return ret, fmt.Errorf("invalid archived ordinary local basename")
				}
				rel, err := filepath.Rel(s.root, filepath.Join(row.Dir, name))
				if err != nil || !typedIRSelectedSourceRelative(rel) || ret.LocalSourceSHA[rel] != "" {
					return ret, fmt.Errorf("different archived ordinary local path")
				}
				body, err := externalSourceReadCache(s.root, rel, 8<<20)
				if err != nil {
					return ret, fmt.Errorf("unreadable archived ordinary local source: %s", rel)
				}
				ret.LocalSourceSHA[rel] = externalSHA(body)
			}
			continue
		}
		owner := groups[m.Path]
		if owner == nil {
			owner = &typedIRArchivedModulePin{Path: m.Path, Version: m.Version, Sum: m.Sum, GoModSum: m.GoModSum, Language: m.GoVersion}
			groups[m.Path] = owner
		}
		if owner.Version != m.Version || owner.Sum != m.Sum || owner.GoModSum != m.GoModSum || owner.Language != m.GoVersion {
			return ret, fmt.Errorf("different archived ordinary versions of the same module: %s", m.Path)
		}
		owner.Packages = append(owner.Packages, row.ImportPath)
	}
	if len(groups) == 0 {
		return ret, fmt.Errorf("missing archived ordinary command and dependency owners")
	}
	ids := typedIRArchivedMapKeys(groups)
	sort.Strings(ids)
	for _, id := range ids {
		owner := groups[id]
		sort.Strings(owner.Packages)
		ret.Modules = append(ret.Modules, *owner)
	}
	return ret, nil
}

// The only action in preparedTypedIRStock.initializationActions is
// currently iter. Use this same set when binding the emitted actions so
// a future provider cannot silently bypass the ordering proof.
func typedIRArchivedStockActionOwner(path string) bool {
	return path == "iter"
}

// A chain has a fixed projection only if it also orders every possible
// stock action relative to each source initializer. Otherwise inspect
// the exported Go tasks, including silent forwarding imports.
func typedIRArchivedSourceSiblings(order []string, rows map[string]typedIRSelectedListPackage, edges map[string][]string) bool {
	previous := ""
	for _, id := range order {
		if rows[id].Standard && rows[id].Goroot && !typedIRArchivedStockActionOwner(id) {
			continue
		}
		if previous != "" {
			reachable, err := typedIRArchivedReachable(id, edges)
			if err != nil || !reachable[previous] {
				return true
			}
		}
		previous = id
	}
	return false
}

func typedIRArchivedStartupSchedule(input []typedIRSelectedListPackage) ([]string, error) {
	return typedIRArchivedStartupScheduleWithTasks(input, nil)
}

func typedIRArchivedStartupScheduleWithTasks(input []typedIRSelectedListPackage, tasks map[string]string) ([]string, error) {
	rows := make(map[string]typedIRSelectedListPackage, len(input))
	for _, row := range input {
		name := row.ImportPath
		if name == "" || rows[name].ImportPath != "" {
			return nil, fmt.Errorf("invalid or duplicate archived startup package: %s", name)
		}
		rows[name] = row
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("missing archived startup graph")
	}
	edges:=make(map[string][]string,len(rows))
	all:=make(map[string]bool,len(rows))
	main:=""
	for name,row:=range rows{
		direct,err:=typedIRArchivedDirect(row,rows)
		if err!=nil{return nil,err}
		edges[name]=direct
		all[name]=true
		if row.Name=="main"&&!row.DepOnly{
			if main!=""{return nil,fmt.Errorf("multiple archived executable startup roots")}
			main=name
		}
	}
	if rows["runtime"].ImportPath!=""{
		roots,err:=typedIRArchivedRuntimeRootPlanWithPriorities(rows,edges,main,tasks)
		if err!=nil{return nil,err}
		return roots.EffectiveOrder,nil
	}
	// Pure graph tests do not supply actual SDK/linker metadata; real
	// archived command source custody always requires runtime root proof.
	return typedIRArchivedLexicalOrder(all,edges)
}

func (s *typedIROrdinaryArchivedSource) startupOrder() ([]string, error) {
	if s.unit != nil {
		return s.unit.runtimeRoots.EffectiveOrder, nil
	}
	return typedIRArchivedStartupScheduleWithTasks(s.rows, s.graph.commandTasks)
}

func (s *typedIROrdinaryArchivedSource) projectedStartupOrder(p *IRProgram) ([]IRPackageID, error) {
	if s == nil || p == nil || p.archiveSource != s || s.graph == nil ||
		s.graph.checker == nil || s.graph.checker.c != p.Compiler {
		return nil, fmt.Errorf("different actual archived startup owner")
	}
	complete, err := s.startupOrder()
	if err != nil {
		return nil, err
	}
	out := make([]IRPackageID, 0, len(p.Packages)-1)
	for _, name := range complete {
		owner := p.Compiler.pkgs[name]
		if owner == nil {
			continue
		}
		id := p.packageIDs[owner.Type]
		if id == 0 || int(id) >= len(p.Packages) ||
			p.Packages[id].Path != name || p.Packages[id].Source != owner {
			return nil, fmt.Errorf("different actual archived startup package: %s", name)
		}
		out = append(out, id)
	}
	if len(out) != len(p.Packages)-1 {
		return nil, fmt.Errorf("incomplete actual archived startup projection")
	}
	return out, nil
}

// Discovery for the new ordinary route itself must use exactly this
// profile. Ineligible configurations can still use the untouched
// single-module loader, but can never gain archive source ownership.
func typedIROrdinaryArchiveEligible(root string, probe *exec.Cmd, env typedIRGoEnvironment) bool {
	if probe == nil || !filepath.IsAbs(probe.Path) || !slices.Contains(probe.Env, "GOENV=off") ||
		!typedIRDependencyCapsuleProfile(env) || env.GOENV != "" || env.GO111MODULE == "off" {
		return false
	}
	cache := env.GOMODCACHE
	actual, err := filepath.EvalSymlinks(cache)
	return err == nil && filepath.IsAbs(cache) && actual == cache && !in(root, cache) && !in(cache, root)
}

func prepareTypedIROrdinaryArchivedSource(root,dir string,probe *exec.Cmd,env typedIRGoEnvironment,args,listArgs []string,
    diagnostics ...*typedIRDiagnosticTxn)([]byte,*typedIROrdinaryArchivedSource,error){
    return prepareTypedIROrdinaryArchivedSourceWithResourceIntent(root,dir,probe,env,args,listArgs,false,diagnostics...)
}
func prepareTypedIROrdinaryArchivedSourceWithResourceIntent(root,dir string,probe *exec.Cmd,env typedIRGoEnvironment,args,listArgs []string,
    resource bool,diagnostics ...*typedIRDiagnosticTxn)([]byte,*typedIROrdinaryArchivedSource,error){
    return prepareTypedIROrdinaryArchivedSourceWithPolicies(root,dir,probe,env,args,listArgs,resource,false,false,diagnostics...)
}
func prepareTypedIROrdinaryArchivedSourceWithOwnedIntent(root,dir string,probe *exec.Cmd,env typedIRGoEnvironment,args,listArgs []string,
    author bool,diagnostics ...*typedIRDiagnosticTxn)([]byte,*typedIROrdinaryArchivedSource,error){
    return prepareTypedIROrdinaryArchivedSourceWithPolicies(root,dir,probe,env,args,listArgs,false,true,author,diagnostics...)
}
func prepareTypedIROrdinaryArchivedSourceWithPolicies(root,dir string,probe *exec.Cmd,env typedIRGoEnvironment,args,listArgs []string,
    resource,owned,author bool,diagnostics ...*typedIRDiagnosticTxn)([]byte,*typedIROrdinaryArchivedSource,error){
    if resource&&owned||author&&!owned{return nil,nil,fmt.Errorf("different explicit archived source policies")}
	if len(diagnostics)>1{return nil,nil,fmt.Errorf("different archive source admission diagnostic transaction")}
	var limit typedIRArchiveModuleLimit
	if len(diagnostics)==1&&diagnostics[0]!=nil{limit=diagnostics[0].opts.ArchiveModuleLimit}
	if _,err:=limit.effective();err!=nil{return nil,nil,err}
	if limit!=0&&(resource||owned||author||diagnostics[0].opts.Scope!="selected"||diagnostics[0].opts.Path==""){return nil,nil,fmt.Errorf("different expanded ordinary archive source profile")}
	if !typedIROrdinaryArchiveEligible(root, probe, env) {
		return nil, nil, fmt.Errorf("missing controlled archived ordinary package discovery profile")
	}
	s := &typedIROrdinaryArchivedSource{root: root, cache: env.GOMODCACHE, probe: probe, envArgs: slices.Clone(args), listArgs: slices.Clone(listArgs), env: env,ownedAuthor:author,moduleLimit:limit}
	mod, sum, err := s.captureInputs()
	if err != nil {
		return nil, nil, err
	}
	s.sdk = captureTypedIRStartupSDK(env.GOROOT)
	raw, rows, err := s.selectRows()
	s.rows = rows
	if err != nil {
		return nil, nil, err
	}
	selected := s.rows
	if slices.Contains(listArgs, "-test") {
		if resource || owned || limit != 0 || len(diagnostics) != 0 && diagnostics[0] != nil {
			return nil, nil, fmt.Errorf("archived original unit source requires the ordinary checked unit profile")
		}
		s.unit, selected, err = prepareTypedIRArchivedUnitSource(s.rows, dir, s.env, s.probe)
		if err != nil {
			return nil, nil, err
		}
	}
	s.pin, err = s.pins(selected, mod, sum)
	if err != nil {
		return nil, nil, err
	}
	var admission *typedIRArchiveAdmissionReport
	if len(diagnostics)==1&&diagnostics[0]!=nil&&diagnostics[0].opts.Scope=="selected"{
		d:=diagnostics[0]
		if d.root!=root||d.archiveCache!=s.cache||d.archivePathUnsafe||d.archiveAdmission!=nil{return nil,nil,fmt.Errorf("different actual archive source admission diagnostic owner")}
		admission=&typedIRArchiveAdmissionReport{DiagnosticCensusOnly:d.opts.ArchiveCensusOnly,DiagnosticFocus:d.opts.ArchiveFocus,DiagnosticLocalBody:d.opts.ArchiveLocalBody,DiagnosticLocalFragment:d.opts.ArchiveLocalFragment,DiagnosticLocalFragmentAppendProfile:d.opts.ArchiveLocalFragmentAppendProfile,DiagnosticFocusCutsOnly:d.opts.ArchiveFocusCutsOnly,DiagnosticFocusClosure:d.opts.ArchiveFocusClosure,DiagnosticFocusClosureLocalIR:d.opts.ArchiveFocusClosureLocalIR,DiagnosticFocusClosureFragmentProfile:d.opts.ArchiveFocusClosureFragmentProfile,DiagnosticFocusCutLocalIR:d.opts.ArchiveFocusCutLocalIR,DiagnosticFocusCutFragment:d.opts.ArchiveFocusCutFragment}
		d.archiveAdmission=admission
	}
	s.graph, err = checkTypedIRArchivedSourceGraphSelection(root, s.env, selected, s.pin, resource, owned, s.moduleLimit, s.unit, s.probe, admission)
	if err != nil {
		return nil, nil, err
	}
	for _, row := range selected {
		if s.graph.checker.c.pkgs[row.ImportPath] == nil && (!row.Standard || !row.Goroot) {
			return nil, nil, fmt.Errorf("unrepresented archived ordinary dependency initialization: %s", row.ImportPath)
		}
	}
	if p := s.graph.checker.c.pkgs[s.graph.main]; p == nil || p.Dir != dir {
		return nil, nil, fmt.Errorf("different actual archived ordinary selected package directory")
	}
	if err := s.checkStartupSDK(); err != nil {
		return nil, nil, err
	}
	s.compatibility,err=prepareTypedIRArchivedCompatibility(s.env,s.graph)
	if err!=nil{return nil,nil,err}
    if owned&&s.compatibility!=nil{return nil,nil,fmt.Errorf("explicit archived owned source requires current runtime defaults")}
	if s.unit != nil && s.compatibility != nil {
		return nil, nil, fmt.Errorf("archived original unit source requires current runtime defaults")
	}
	if _,err=s.startupOrder();err!=nil{
		return nil,nil,err
	}
	s.origins = map[*ast.File]typedIROrdinaryArchivedOrigin{}
	for _, id := range s.graph.checker.c.keys() {
		p := s.graph.checker.c.pkgs[id]
		if p.Module.Main {
			continue
		}
		suffix := strings.TrimPrefix(strings.TrimPrefix(id, p.Module.Path), "/")
		for i, f := range p.Files {
            if owned{
                logical,e:=filepath.Rel(root,s.graph.checker.c.fs.PositionFor(f.Pos(),false).Filename)
                if e!=nil{return nil,nil,e}
                logical=filepath.ToSlash(logical);base:=path.Base(logical)
                rel:=path.Join(p.Module.Path+"@"+p.Module.Version,suffix,base)
                if logical!="@modules/"+rel||!slices.Contains(p.GoFiles,base){return nil,nil,fmt.Errorf("different actual archived owned source origin")}
                s.origins[f]=typedIROrdinaryArchivedOrigin{logical,filepath.Join(s.cache,filepath.FromSlash(rel)),id}
                continue
            }
			rel := path.Join(p.Module.Path+"@"+p.Module.Version, suffix, p.GoFiles[i])
			s.origins[f] = typedIROrdinaryArchivedOrigin{"@modules/" + rel, filepath.Join(s.cache, filepath.FromSlash(rel)), id}
		}
	}
	if len(s.origins) == 0 {
		return nil, nil, fmt.Errorf("missing archived ordinary physical origins")
	}
	return raw, s, nil
}

func (s *typedIROrdinaryArchivedSource) checkStartupSDK() error {
	if s.unit == nil && s.graph == nil {
		return nil
	}
	if err := s.sdk.check(s.env.GOROOT); err != nil {
		return err
	}
	if err := s.sdk.checkRuntimePins(); err != nil {
		return err
	}
	if s.unit != nil || s.graph.commandTasks != nil {
		if err := s.sdk.checkTaskPins(); err != nil {
			return err
		}
	}
	if s.unit != nil && !s.sdk.matches(typedIRArchivedUnitDriver) {
		return fmt.Errorf("different pinned Go original unit driver")
	}
	return nil
}

func (s *typedIROrdinaryArchivedSource) verify(p *IRProgram) error {
	if p == nil || s.graph == nil || s.graph.moduleLimit!=s.moduleLimit || s.graph.checker.c != p.Compiler || p.archiveSource != s {
		return fmt.Errorf("different archived ordinary source custody owner")
	}
	if err := s.checkStartupSDK(); err != nil {
		return err
	}
	mod, sum, err := s.captureInputs()
	if err != nil {
		return err
	}
	if externalSHA(mod) != s.pin.GoModSHA || externalSHA(sum) != s.pin.GoSumSHA {
		return fmt.Errorf("archived ordinary command module inputs changed")
	}
	_, rows, err := s.selectRows()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(s.rows, rows) {
		return fmt.Errorf("archived ordinary selected package metadata changed")
	}
	var unit *typedIRArchivedUnitSource
	if s.unit != nil {
		unit, rows, err = prepareTypedIRArchivedUnitSource(rows, s.graph.checker.c.pkgs[s.unit.base].Dir, s.env, s.probe)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(unit, s.unit) {
			return fmt.Errorf("archived original unit selection changed")
		}
	}
	pin, err := s.pins(rows, mod, sum)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(pin, s.pin) {
		return fmt.Errorf("archived ordinary selected inputs changed")
	}
	// Shared archive checker reopens archives and extracted complete
	// package inventories, and authenticates the exact bytes again.
	graph, err := checkTypedIRArchivedSourceGraphSelection(s.root, s.env, rows, pin, s.graph.resourceForeign != nil, s.graph.ownedSource != nil, s.moduleLimit, unit, s.probe)
	if err != nil {
		return err
	}
	if graph.moduleLimit!=s.moduleLimit || graph.main != s.graph.main || !slices.Equal(graph.opaque, s.graph.opaque)||!reflect.DeepEqual(graph.runtimeRoots,s.graph.runtimeRoots)||
		!reflect.DeepEqual(graph.commandTasks, s.graph.commandTasks) ||
        !slices.Equal(graph.pointerIdentity.sourceSites(),s.graph.pointerIdentity.sourceSites())||
        !typedIRSameArchivedResourceForeign(graph.resourceForeign,s.graph.resourceForeign)||!typedIRSameArchivedOwnedSource(graph.ownedSource,s.graph.ownedSource) {
		return fmt.Errorf("archived ordinary dependency graph changed")
	}
	compatibility,err:=prepareTypedIRArchivedCompatibility(s.env,graph)
	if err!=nil{return err}
	if !typedIRSameArchivedCompatibility(compatibility,s.compatibility){return fmt.Errorf("archived historical runtime defaults changed")}
	firstImplicit,err:=s.graph.implicitLanguageRows()
	if err!=nil{return err}
	freshImplicit,err:=graph.implicitLanguageRows()
	if err!=nil||!slices.Equal(firstImplicit,freshImplicit){return fmt.Errorf("archived implicit checked file language changed")}
	projected, err := s.projectedStartupOrder(p)
	if err != nil || !slices.Equal(projected, p.InitPackages) {
		return fmt.Errorf("different actual archived ordinary package startup order")
	}
	n := 0
	for _, f := range p.Files[1:] {
		o, ok := s.origins[f.AST]
		if !ok {
			continue
		}
		n++
		if f.Path != o.logical || f.Physical != o.physical || p.Packages[f.Package].Path != o.owner ||
			!bytes.Equal(f.Source, s.graph.checker.captured[f.AST]) {
			return fmt.Errorf("archived ordinary parser origin changed: %s", o.logical)
		}
	}
	if n != len(s.origins) {
		return fmt.Errorf("incomplete archived ordinary file custody")
	}
	return s.checkStartupSDK()
}

// Source custody proves graph order, not native stock behavior. Only the
// final prepared ordinary stock transaction may substitute an opaque
// import's startup. Existing providers authenticate those owned effects;
// no path spelling, lack of IR use or absent runtime action itself grants
// an import. Each emitted stock startup action is bound to the actual
// canonical checked package owner and projected at its exact native node.
func(s *typedIROrdinaryArchivedSource) verifyPreparedStartupScope(p *IRProgram,q *typedIRInterfacePlanner)error{
	if s==nil||p==nil||q==nil||p.archiveSource!=s||q.program!=p||
		q.stock==nil||!q.stock.matches(p,q){
		return fmt.Errorf("missing final prepared ordinary archived stock startup owner")
	}
	projected,err:=s.projectedStartupOrder(p)
	if err!=nil||!slices.Equal(projected,p.InitPackages){
		return fmt.Errorf("different actual archived prepared startup order")
	}
	if _,_,err=s.preparedStockActionProjection(p,q,q.stock.initializationActions());err!=nil{return err}
	for _,owner:=range p.Packages[1:]{
		if owner.Source==nil||owner.Source.Type==nil{return fmt.Errorf("missing final archived source startup owner")}
		for _,dep:=range owner.Source.Type.Imports(){
			if p.packageIDs[dep]==0&&!s.ownsArchivedPointerImport(owner.Source,dep)&&!q.ownsStandardImport(owner.Source.Type,dep)&&!(s.unit != nil && p.testingOwnsStandardImport(owner.Source.Type, dep)){
				return fmt.Errorf("typed-ir external package initialization not yet lowered: %s",dep.Path())
			}
		}
	}
	return nil
}

func (s *typedIROrdinaryArchivedSource) output(out string) (string, error) {
	dst, err := typedIRSelectedSourceOutput(s.root, out)
	if err != nil {
		return "", err
	}
	if in(s.cache, dst) || in(dst, s.cache) {
		return "", fmt.Errorf("archived ordinary output overlaps the original module cache")
	}
	return dst, nil
}

// A complete actual emitted resource transaction, not source custody
// alone, discharges the original selected foreign no-entry demand.
func(s *typedIROrdinaryArchivedSource) prepareResourceForeignUse(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if s==nil||p==nil||p.archiveSource!=s||s.graph==nil||s.graph.resourceForeign==nil||
        s.resourceForeignUse!=nil||p.ownedV7!=nil||!typedIRManualArchivedResourcePlanAllowed(p)||s.compatibility!=nil||p.manualOrdinaryResources==nil||p.manualOrdinaryResources.program!=p||
        !typedIRManualArchiveResourceSchema(p.manualOrdinaryResources.manifest.Schema)||p.manualOrdinaryResources.host==nil||
        p.manualOrdinaryResources.host.stockStartup!=nil{
        return fmt.Errorf("different actual archived resource foreign no-entry transaction")
    }
    if q==nil||q.stock==nil||len(q.stock.initializationActions())!=0{return fmt.Errorf("archived resource v2 requires no prepared stock startup actions")}
    a:=s.graph.resourceForeign
    if len(a.bodylessOrigins)==0{
        if len(a.files)!=0{return fmt.Errorf("missing actual archived resource bodyless source roster")}
        return nil
    }
    r:=&typedIRSelectedSourceUseProof{program:p,bindings:b,planner:q,archive:a}
    checked,err:=r.collect();if err!=nil{return err};r.checked=checked;s.resourceForeignUse=r
    return nil
}
func(s *typedIROrdinaryArchivedSource) appendResourceForeignReceipt(p *IRProgram)error{
    if s==nil||p==nil||p.archiveSource!=s||s.graph==nil{return fmt.Errorf("missing actual archived source receipt")}
    a:=s.graph.resourceForeign
    if a==nil{return nil}
    if p.ownedV7!=nil||!typedIRManualArchivedResourcePlanAllowed(p)||s.compatibility!=nil||p.manualOrdinaryResources==nil||p.manualOrdinaryResources.program!=p||
        !typedIRManualArchiveResourceSchema(p.manualOrdinaryResources.manifest.Schema)||p.manualOrdinaryResources.host==nil||
        p.manualOrdinaryResources.host.stockStartup!=nil{
        return fmt.Errorf("different actual archived resource foreign receipt")
    }
    var use any
    if len(a.bodylessOrigins)!=0{
        if s.resourceForeignUse==nil||s.resourceForeignUse.archive!=a{return fmt.Errorf("missing actual archived resource no-entry receipt")}
        checked,err:=s.resourceForeignUse.receipt();if err!=nil{return err};use=checked
    }else if s.resourceForeignUse!=nil||len(a.files)!=0{return fmt.Errorf("different empty archived resource foreign receipt")}
    receipt:=map[string]any{
        "schema":typedIRArchivedResourceForeignSchema,"sdk_source_sha256":typedIRArchivedResourceForeignSDKSourcePins,
        "nm_sha256":a.nmSHA,"go_driver_sha256":a.goDriverSHA,"nm_resolution_stdout_sha256":a.nmResolutionSHA,
        "nm_resolution":"actual pinned Go driver builtin tool -n metadata, canonical SDK or selected GOCACHE executable",
        "assembly_files":a.files,"unentered_bodyless":a.stableBodylessRows(),
        "complete_actual_no_entry":use,"native_linked":false,"provider_authority":false,
    }
    if typedIRManualArchivedStartupProfile(p){
        if s.resourceForeignUse==nil||p.manualOrdinaryResources.host.startupBodyless==nil{return fmt.Errorf("missing actual archived resource startup receipt")}
        checked,ok:=use.(typedIRSelectedSourceUseReceipt)
        if !ok||len(checked.AdaptedBodyless)!=1{return fmt.Errorf("different explicit archived resource startup bodyless census")}
        receipt["unentered_bodyless"]=checked.UnenteredBodyless
        receipt["adapted_startup_bodyless"]=checked.AdaptedBodyless
        receipt["explicit_startup_action"]=p.manualOrdinaryResources.host.startupBodyless
    }
    body,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
    dst:="go2rust-archive-resource-foreign-custody.json"
    if _,exists:=p.Compiler.files[dst];exists{return fmt.Errorf("duplicate archived resource foreign receipt")}
    p.Compiler.files[dst]=append(body,'\n')
    return nil
}
func (s *typedIROrdinaryArchivedSource) appendReceipt(p *IRProgram) error {
    if s!=nil&&s.graph!=nil&&s.graph.ownedSource!=nil{return fmt.Errorf("explicit archived owned source emission requires complete actual reached-source and original startup ownership proof")}
    if err:=s.appendResourceForeignReceipt(p);err!=nil{return err}
	compatibility,err:=s.compatibilityReceipt(p)
	if err!=nil{return err}
	if s.graph==nil||s.graph.runtimeRoots==nil{return fmt.Errorf("missing actual archived executable runtime-root receipt")}
	sdkPins := typedIRArchivedRuntimeRootPins
	if s.unit != nil || s.graph.commandTasks != nil {
		sdkPins = maps.Clone(sdkPins)
		maps.Copy(sdkPins, typedIRExecutableInitPins)
	}
	if s.unit != nil {
		sdkPins[typedIRArchivedUnitDriver] = typedIRArchivedUnitDriverSHA
	}
	roots,err:=json.MarshalIndent(struct{
		Schema string
		*typedIRArchivedRuntimeRoots
		SDKSourceSHA256 map[string]string
	}{typedIRArchivedRuntimeRootSchema,s.graph.runtimeRoots,sdkPins},"","  ")
	if err!=nil{return err}
	p.Compiler.files["go2rust-ordinary-archive-runtime-roots.json"]=append(roots,'\n')
	implicit,err:=s.graph.implicitLanguageRows()
	if err!=nil{return err}
	if compatibility!=nil{
		body,err:=json.MarshalIndent(compatibility,"","  ")
		if err!=nil{return err}
		p.Compiler.files["go2rust-ordinary-archive-compatibility.json"]=append(body,'\n')
	}
	if len(implicit)!=0{
		body,err:=json.MarshalIndent(struct{
			Schema, DriverSourceSHA string
			Files []typedIRArchivedImplicitLanguageRow
		}{"go2rust-ordinary-archive-implicit-language/v1",typedIRArchivedImplicitLanguageSHA,implicit},"","  ")
		if err!=nil{return err}
		p.Compiler.files["go2rust-ordinary-archive-implicit-language.json"]=append(body,'\n')
	}
	body,err:=s.sourceReceipt(p)
	if err!=nil{return err}
	p.Compiler.files["go2rust-ordinary-archive-source.json"]=body
	return nil
}

// This is only the deterministic receipt of an already checked source
// selection, not a selection or provider grant. Ordinary emission and
// maintained prior/current custody must agree on the exact same bytes.
func (s *typedIROrdinaryArchivedSource) sourceReceipt(p *IRProgram)([]byte,error){
	if s==nil||p==nil||p.Compiler==nil||p.archiveSource!=s||s.graph==nil||s.graph.checker==nil||
		s.graph.checker.c!=p.Compiler||s.graph.moduleLimit!=s.moduleLimit||len(p.Files)<2{
		return nil,fmt.Errorf("different actual archived ordinary source receipt owner")
	}
	type source struct{ Go, Package, SHA256 string }
	src := []source{}
	for _, f := range p.Files[1:] {
		if o, ok := s.origins[f.AST]; ok {
			src = append(src, source{o.logical, o.owner, externalSHA(f.Source)})
		}
	}
	if len(src)!=len(s.origins)||len(src)==0{return nil,fmt.Errorf("incomplete actual archived ordinary source receipt")}
	var localSHA map[string]string
	if s.unit != nil {
		localSHA = s.pin.LocalSourceSHA
	}
	body, err := json.MarshalIndent(struct {
		Schema, GoModSHA, GoSumSHA string
		Modules                    []typedIRArchivedModulePin
		Sources                    []source
		ArchiveSourceModuleLimit int `json:"ArchiveSourceModuleLimit,omitempty"`
		LocalSourceSHA256 map[string]string `json:"LocalSourceSHA256,omitempty"`
	}{"go2rust-ordinary-archive-source/v1", s.pin.GoModSHA, s.pin.GoSumSHA, s.pin.Modules, src,int(s.moduleLimit), localSHA}, "", "  ")
	if err != nil {return nil,err}
	return append(body,'\n'),nil
}
