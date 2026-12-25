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
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

type typedIROrdinaryArchivedOrigin struct {
	logical, physical, owner string
}

type typedIROrdinaryArchivedSource struct {
	root, cache       string
	probe             *exec.Cmd
	envArgs, listArgs []string
	env               typedIRGoEnvironment
	rows              []typedIRSelectedListPackage
	pin               typedIRArchivedGraphPin
	graph             *typedIRArchivedGraph
	compatibility     *typedIRArchivedCompatibility
	origins           map[*ast.File]typedIROrdinaryArchivedOrigin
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
			row.Name != "main" || !typedIRArchivedLanguageValid(row.Module.GoVersion) {
			return ret, fmt.Errorf("unsupported archived ordinary command module or declared language: %s", row.ImportPath)
		}
		mainPath, mainLanguage = row.Module.Path, row.Module.GoVersion
	}
	// No alternate graph or process directives. The accepted trailing
	// indirect marker is standard Go syntax and grants no separate owner.
	if mainPath == "" || !wholeExternalPath.MatchString(mainPath) ||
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
			if err != nil || m.Path != mainPath || m.GoVersion != mainLanguage ||
				row.ImportPath != path.Join(mainPath, filepath.ToSlash(rel)) || m.Version != "" || m.Sum != "" || m.GoModSum != "" {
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

// Until actual stock runtime actions are placed in the full original
// schedule, retain this conservative dependency-order proof for any
// prepared transaction that emits such actions. It is not a source
// eligibility rule or a stock startup permission.
func (s *typedIROrdinaryArchivedSource) verifyStartupScope(graph *typedIRArchivedGraph) error {
	rows := map[string]typedIRSelectedListPackage{}
	for _, r := range s.rows {
		rows[r.ImportPath] = r
	}
	direct := map[string][]string{}
	for _, r := range s.rows {
		var err error
		direct[r.ImportPath], err = typedIRArchivedDirect(r, rows)
		if err != nil {
			return err
		}
	}
	reaches := func(start string) map[string]bool {
		got := map[string]bool{}
		seen := []string{start}
		for len(seen) != 0 {
			n := seen[len(seen)-1]
			seen = seen[:len(seen)-1]
			if got[n] {
				continue
			}
			got[n] = true
			seen = append(seen, direct[n]...)
		}
		return got
	}
	// Only opaque imports explicitly imported by generated source can have
	// admitted operations; check them even if no operation runs at entry.
	var opaqueEdges []string
	var initialized []string
	for _, id := range graph.checker.c.keys() {
		p := graph.checker.c.pkgs[id]
		for _, dep := range p.Type.Imports() {
			n := dep.Path()
			if graph.checker.c.pkgs[n] == nil && !slices.Contains(opaqueEdges, n) {
				opaqueEdges = append(opaqueEdges, n)
			}
		}
		hasStartup := len(p.Info.InitOrder) > 0
		for _, f := range p.Files {
			for _, decl := range f.Decls {
				if f, ok := decl.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "init" {
					hasStartup = true
				}
			}
		}
		if hasStartup {
			initialized = append(initialized, id)
		}
	}
	sort.Strings(opaqueEdges)
	for _, n := range initialized {
		in := reaches(n)
		for _, opaque := range opaqueEdges {
			if !in[opaque] {
				return fmt.Errorf("unproved opaque startup predecessor of archived source %s: %s", n, opaque)
			}
		}
	}
	_, err := typedIRArchivedStartupSchedule(s.rows)
	return err
}

// Schedule all checked packages before projecting generated owners. A silent
// package can unblock a lexically earlier initialized package, even if no
// runtime task survives for that silent package. Opaque dependencies must
// remain in the ordering graph, independently of their effect eligibility.
func typedIRArchivedStartupSchedule(input []typedIRSelectedListPackage) ([]string, error) {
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
		roots,err:=typedIRArchivedRuntimeRootPlan(rows,edges,main)
		if err!=nil{return nil,err}
		return roots.EffectiveOrder,nil
	}
	// Pure graph tests do not supply actual SDK/linker metadata; real
	// archived command source custody always requires runtime root proof.
	return typedIRArchivedLexicalOrder(all,edges)
}

func (s *typedIROrdinaryArchivedSource) projectedStartupOrder(p *IRProgram) ([]IRPackageID, error) {
	if s == nil || p == nil || p.archiveSource != s || s.graph == nil ||
		s.graph.checker == nil || s.graph.checker.c != p.Compiler {
		return nil, fmt.Errorf("different actual archived startup owner")
	}
	complete, err := typedIRArchivedStartupSchedule(s.rows)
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

func prepareTypedIROrdinaryArchivedSource(root, dir string, probe *exec.Cmd, env typedIRGoEnvironment, args, listArgs []string) ([]byte, *typedIROrdinaryArchivedSource, error) {
	if !typedIROrdinaryArchiveEligible(root, probe, env) {
		return nil, nil, fmt.Errorf("missing controlled archived ordinary package discovery profile")
	}
	s := &typedIROrdinaryArchivedSource{root: root, cache: env.GOMODCACHE, probe: probe, envArgs: slices.Clone(args), listArgs: slices.Clone(listArgs), env: env}
	mod, sum, err := s.captureInputs()
	if err != nil {
		return nil, nil, err
	}
	raw, rows, err := s.selectRows()
	s.rows = rows
	if err != nil {
		return nil, nil, err
	}
	s.pin, err = s.pins(s.rows, mod, sum)
	if err != nil {
		return nil, nil, err
	}
	s.graph, err = checkTypedIRArchivedSourceGraph(root, s.env, s.rows, s.pin)
	if err != nil {
		return nil, nil, err
	}
	for _, row := range s.rows {
		if s.graph.checker.c.pkgs[row.ImportPath] == nil && (!row.Standard || !row.Goroot) {
			return nil, nil, fmt.Errorf("unrepresented archived ordinary dependency initialization: %s", row.ImportPath)
		}
	}
	if p := s.graph.checker.c.pkgs[s.graph.main]; p == nil || p.Dir != dir {
		return nil, nil, fmt.Errorf("different actual archived ordinary selected command directory")
	}
	s.compatibility,err=prepareTypedIRArchivedCompatibility(s.env,s.graph)
	if err!=nil{return nil,nil,err}
	if _,err=typedIRArchivedStartupSchedule(s.rows);err!=nil{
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
			rel := path.Join(p.Module.Path+"@"+p.Module.Version, suffix, p.GoFiles[i])
			s.origins[f] = typedIROrdinaryArchivedOrigin{"@modules/" + rel, filepath.Join(s.cache, filepath.FromSlash(rel)), id}
		}
	}
	if len(s.origins) == 0 {
		return nil, nil, fmt.Errorf("missing archived ordinary physical origins")
	}
	return raw, s, nil
}

func (s *typedIROrdinaryArchivedSource) verify(p *IRProgram) error {
	if p == nil || s.graph == nil || s.graph.checker.c != p.Compiler || p.archiveSource != s {
		return fmt.Errorf("different archived ordinary source custody owner")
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
	pin, err := s.pins(rows, mod, sum)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(pin, s.pin) {
		return fmt.Errorf("archived ordinary selected inputs changed")
	}
	// Shared archive checker reopens archives and extracted complete
	// package inventories, and authenticates the exact bytes again.
	graph, err := checkTypedIRArchivedSourceGraph(s.root, s.env, rows, pin)
	if err != nil {
		return err
	}
	if graph.main != s.graph.main || !slices.Equal(graph.opaque, s.graph.opaque)||!reflect.DeepEqual(graph.runtimeRoots,s.graph.runtimeRoots) {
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
	return nil
}

// Source custody proves graph order, not native stock behavior. Only the
// final prepared ordinary stock transaction may substitute an opaque
// import's startup. Existing providers authenticate those owned effects;
// no path spelling, lack of IR use or absent runtime action itself grants
// an import. A real emitted stock startup action still needs the original
// conservative dependency proof until native-order action placement is
// separately implemented.
func(s *typedIROrdinaryArchivedSource) verifyPreparedStartupScope(p *IRProgram,q *typedIRInterfacePlanner)error{
	if s==nil||p==nil||q==nil||p.archiveSource!=s||q.program!=p||
		q.stock==nil||!q.stock.matches(p,q){
		return fmt.Errorf("missing final prepared ordinary archived stock startup owner")
	}
	projected,err:=s.projectedStartupOrder(p)
	if err!=nil||!slices.Equal(projected,p.InitPackages){
		return fmt.Errorf("different actual archived prepared startup order")
	}
	if len(q.stock.initializationActions())!=0{
		if err=s.verifyStartupScope(s.graph);err!=nil{
			return fmt.Errorf("ordinary archived prepared stock action ordering remains restricted: %w",err)
		}
	}
	for _,owner:=range p.Packages[1:]{
		if owner.Source==nil||owner.Source.Type==nil{return fmt.Errorf("missing final archived source startup owner")}
		for _,dep:=range owner.Source.Type.Imports(){
			if p.packageIDs[dep]==0&&!q.ownsStandardImport(owner.Source.Type,dep){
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

func (s *typedIROrdinaryArchivedSource) appendReceipt(p *IRProgram) error {
	compatibility,err:=s.compatibilityReceipt(p)
	if err!=nil{return err}
	if s.graph==nil||s.graph.runtimeRoots==nil{return fmt.Errorf("missing actual archived executable runtime-root receipt")}
	roots,err:=json.MarshalIndent(struct{
		Schema string
		*typedIRArchivedRuntimeRoots
		SDKSourceSHA256 map[string]string
	}{typedIRArchivedRuntimeRootSchema,s.graph.runtimeRoots,typedIRArchivedRuntimeRootPins},"","  ")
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
	type source struct{ Go, Package, SHA256 string }
	src := []source{}
	for _, f := range p.Files[1:] {
		if o, ok := s.origins[f.AST]; ok {
			src = append(src, source{o.logical, o.owner, externalSHA(f.Source)})
		}
	}
	body, err := json.MarshalIndent(struct {
		Schema, GoModSHA, GoSumSHA string
		Modules                    []typedIRArchivedModulePin
		Sources                    []source
	}{"go2rust-ordinary-archive-source/v1", s.pin.GoModSHA, s.pin.GoSumSHA, s.pin.Modules, src}, "", "  ")
	if err != nil {
		return err
	}
	p.Compiler.files["go2rust-ordinary-archive-source.json"] = append(body, '\n')
	return nil
}
