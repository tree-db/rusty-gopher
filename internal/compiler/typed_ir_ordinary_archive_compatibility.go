package compiler

// An archived module's declared language and the process-wide compatibility
// defaults are separate facts. The Go checker owns the former. The actual
// pinned Go driver and its versioned GODEBUG table own the latter. No
// historical runtime effect is granted merely by accepting original source.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const typedIRArchivedGodebugTableSHA = "aeddbdbe768f0d186e418d4b8acc72cfb0bc73682493c6d3d19ef049560a2a56"

type typedIRArchivedDefaultSetting struct {
	Name, Package, Value string
}
type typedIRArchivedCompatibility struct {
	Language, EffectiveDefaults, TableSHA string
	Settings []typedIRArchivedDefaultSetting
}
type typedIRArchivedCompatibilityEffect struct {
	typedIRArchivedDefaultSetting
	Reason string
}
type typedIRArchivedCompatibilityReceipt struct {
	Schema, Language, EffectiveDefaults, TableSHA string
	OpaqueImports []string
	Effects []typedIRArchivedCompatibilityEffect
}

func typedIRArchivedLanguageValid(language string) bool {
	return version.IsValid("go"+language) && version.Compare("go"+language, "go1.26.3") <= 0 &&
		strings.HasPrefix(version.Lang("go"+language), "go1.")
}

func typedIRArchivedGodebugDefaults(raw []byte, language string) ([]typedIRArchivedDefaultSetting, error) {
	if !typedIRArchivedLanguageValid(language) {
		return nil, fmt.Errorf("invalid archived command language: %s", language)
	}
	minor, err := strconv.Atoi(strings.TrimPrefix(version.Lang("go"+language), "go1."))
	if err != nil {
		return nil, err
	}
	f, err := parser.ParseFile(token.NewFileSet(), "table.go", raw, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var table *ast.CompositeLit
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, spec := range g.Specs {
			v, ok := spec.(*ast.ValueSpec)
			if !ok || len(v.Names) != 1 || v.Names[0].Name != "All" {
				continue
			}
			if table != nil || len(v.Values) != 1 {
				return nil, fmt.Errorf("different Go GODEBUG setting table")
			}
			table, ok = v.Values[0].(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("different Go GODEBUG table literal")
			}
		}
	}
	if table == nil {
		return nil, fmt.Errorf("missing Go GODEBUG table")
	}
	slice, ok := table.Type.(*ast.ArrayType)
	if !ok || slice.Len != nil {
		return nil, fmt.Errorf("different Go GODEBUG table type")
	}
	if info, ok := slice.Elt.(*ast.Ident); !ok || info.Name != "Info" {
		return nil, fmt.Errorf("different Go GODEBUG info type")
	}
	seen := map[string]bool{}
	var defaults []typedIRArchivedDefaultSetting
	for _, row := range table.Elts {
		record, ok := row.(*ast.CompositeLit)
		if !ok || record.Type != nil {
			return nil, fmt.Errorf("different Go GODEBUG record")
		}
		var name, pkg, old string
		changed := 0
		fields := map[string]bool{}
		for _, item := range record.Elts {
			kv, ok := item.(*ast.KeyValueExpr)
			if !ok {
				return nil, fmt.Errorf("different Go GODEBUG record field")
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok || fields[key.Name] {
				return nil, fmt.Errorf("different Go GODEBUG field identity")
			}
			fields[key.Name] = true
			switch key.Name {
			case "Name", "Package", "Old":
				lit, ok := kv.Value.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return nil, fmt.Errorf("different Go GODEBUG string field")
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					return nil, err
				}
				switch key.Name {
				case "Name":
					name = value
				case "Package":
					pkg = value
				case "Old":
					old = value
				}
			case "Changed":
				lit, ok := kv.Value.(*ast.BasicLit)
				if !ok || lit.Kind != token.INT {
					return nil, fmt.Errorf("different Go GODEBUG version field")
				}
				changed, err = strconv.Atoi(lit.Value)
				if err != nil || changed <= 0 {
					return nil, fmt.Errorf("invalid Go GODEBUG change version")
				}
			case "Opaque", "Immutable":
				b, ok := kv.Value.(*ast.Ident)
				if !ok || b.Name != "true" && b.Name != "false" {
					return nil, fmt.Errorf("different Go GODEBUG flag field")
				}
			default:
				return nil, fmt.Errorf("unrepresented Go GODEBUG table field: %s", key.Name)
			}
		}
		if name == "" || pkg == "" || seen[name] || (changed == 0) != (old == "") {
			return nil, fmt.Errorf("invalid Go GODEBUG setting: %s", name)
		}
		seen[name] = true
		if minor < changed {
			defaults = append(defaults, typedIRArchivedDefaultSetting{Name:name, Package:pkg, Value:old})
		}
	}
	sort.Slice(defaults, func(i,j int)bool{return defaults[i].Name<defaults[j].Name})
	return defaults, nil
}

func typedIRArchivedDefaultString(settings []typedIRArchivedDefaultSetting) string {
	parts:=make([]string,0,len(settings))
	for _, s:=range settings{parts=append(parts,s.Name+"="+s.Value)}
	return strings.Join(parts,",")
}

func prepareTypedIRArchivedCompatibility(env typedIRGoEnvironment, graph *typedIRArchivedGraph)(*typedIRArchivedCompatibility,error){
	if graph==nil||graph.checker==nil||graph.checker.c==nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"{
		return nil,fmt.Errorf("different actual archived old-command profile")
	}
	main:=graph.checker.c.pkgs[graph.main]
	if main==nil||main.Module==nil||!typedIRArchivedLanguageValid(main.Module.GoVersion){
		return nil,fmt.Errorf("invalid actual archived command language")
	}
	language:=main.Module.GoVersion
	if language=="1.26.3"&&graph.defaultGODEBUG==""{
		// Keep the already qualified ordinary archive profile unchanged.
		return nil,nil
	}
	raw,err:=externalSourceReadCache(env.GOROOT,"src/internal/godebugs/table.go",32<<10)
	if err!=nil||externalSHA(raw)!=typedIRArchivedGodebugTableSHA{
		return nil,fmt.Errorf("different pinned Go 1.26.3 GODEBUG default table")
	}
	settings,err:=typedIRArchivedGodebugDefaults(raw,language)
	if err!=nil{return nil,err}
	effective:=typedIRArchivedDefaultString(settings)
	if effective!=graph.defaultGODEBUG{
		return nil,fmt.Errorf("actual archived command GODEBUG defaults differ from the declared language profile")
	}
	if len(settings)==0{return nil,nil}
	return &typedIRArchivedCompatibility{Language:language,EffectiveDefaults:effective,TableSHA:externalSHA(raw),Settings:settings},nil
}

func typedIRSameArchivedCompatibility(a,b *typedIRArchivedCompatibility)bool{
	if a==nil||b==nil{return a==b}
	return a.Language==b.Language&&a.EffectiveDefaults==b.EffectiveDefaults&&a.TableSHA==b.TableSHA&&slices.Equal(a.Settings,b.Settings)
}

// First genuinely historical emission proof: pure generated computation
// and direct canonical scalar fmt.Print/Println console output. No arbitrary
// stock effects, panic/recovery, process inspection, timer, or concurrency
// observation is granted. The existing ordinary emitter still verifies all
// reached calls and the entire selected opaque startup boundary.
func (s *typedIROrdinaryArchivedSource) compatibilityReceipt(p *IRProgram)(*typedIRArchivedCompatibilityReceipt,error){
	if s==nil||p==nil||p.archiveSource!=s||s.graph==nil||s.graph.checker==nil||s.graph.checker.c!=p.Compiler{
		return nil,fmt.Errorf("different actual archived compatibility source")
	}
	if s.compatibility==nil{return nil,nil}
	c:=s.compatibility
	if c.TableSHA!=typedIRArchivedGodebugTableSHA||typedIRArchivedDefaultString(c.Settings)!=s.graph.defaultGODEBUG{
		return nil,fmt.Errorf("different actual historic Go defaults")
	}
	proof:=&typedIRArchivedCompatibilityReceipt{Schema:"go2rust-ordinary-archive-compatibility/v1",Language:c.Language,
		EffectiveDefaults:c.EffectiveDefaults,TableSHA:c.TableSHA}
	if s.unit != nil {
		if err := s.checkHistoricalUnit(p); err != nil { return nil, err }
	}
	selected:=map[string]bool{}
	for _,row:=range s.rows{selected[row.ImportPath]=true}
	opaque:=map[string]bool{}
	for _,name:=range p.Compiler.keys(){
		pkg:=p.Compiler.pkgs[name]
		if pkg==nil||pkg.Type==nil||pkg.Info==nil{return nil,fmt.Errorf("missing actual archived compatibility source owner")}
		for _,dep:=range pkg.Type.Imports(){
			if p.packageIDs[dep]==0{opaque[dep.Path()]=true}
		}
	}
	proof.OpaqueImports=typedIRArchivedMapKeys(opaque)
	sort.Strings(proof.OpaqueImports)
	for _,name:=range proof.OpaqueImports{
		if name == "testing" && s.unit != nil { continue }
		if name!="fmt"{
			return nil,fmt.Errorf("historical GODEBUG runtime compatibility not proved for direct stock import: %s",name)
		}
	}
	for _,name:=range p.Compiler.keys(){
		pkg:=p.Compiler.pkgs[name]
		info:=pkg.Info
		for _,file:=range pkg.Files{
			allowedFmt:=map[*ast.Ident]bool{}
			for node:=range ast.Preorder(file){
				switch n:=node.(type){
				case *ast.GoStmt,*ast.SendStmt,*ast.SelectStmt,*ast.ChanType:
					return nil,fmt.Errorf("historical GODEBUG scheduler compatibility not proved for source concurrency")
				case *ast.UnaryExpr:
					if n.Op==token.ARROW{return nil,fmt.Errorf("historical GODEBUG scheduler compatibility not proved for source channel receive")}
				case *ast.RangeStmt:
					if t:=info.TypeOf(n.X);t!=nil{
						if _,ok:=t.Underlying().(*types.Chan);ok{return nil,fmt.Errorf("historical GODEBUG scheduler compatibility not proved for source channel range")}
					}
				case *ast.CallExpr:
					var id *ast.Ident
					switch fun:=n.Fun.(type){
					case *ast.Ident:id=fun
					case *ast.SelectorExpr:id=fun.Sel
					}
					if id==nil{continue}
					fn,_:=info.Uses[id].(*types.Func)
					if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"{continue}
					if fn.Pkg().Scope().Lookup(fn.Name())!=fn.Origin()||(fn.Name()!="Print"&&fn.Name()!="Println")||n.Ellipsis.IsValid(){
						return nil,fmt.Errorf("historical GODEBUG compatibility requires direct canonical scalar console formatting")
					}
					for _,arg:=range n.Args{
						t:=info.TypeOf(arg)
						if t==nil{return nil,fmt.Errorf("missing actual historical console operand type")}
						basic,ok:=types.Unalias(t).(*types.Basic)
						if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)==0{
							return nil,fmt.Errorf("historical GODEBUG compatibility requires concrete basic console operands")
						}
					}
					allowedFmt[id]=true
				}
			}
			// Checked object identity, not textual call spelling. Reject
			// panic/recover even in unentered source of this first profile;
			// no compatibility claim is made for their historical behavior.
			for node:=range ast.Preorder(file){
				id,ok:=node.(*ast.Ident);if !ok{continue}
				obj:=info.Uses[id]
				if b,ok:=obj.(*types.Builtin);ok{
					switch b.Name(){
					case "panic","recover":return nil,fmt.Errorf("historical GODEBUG panicnil compatibility not proved for checked %s",b.Name())
					case "close":return nil,fmt.Errorf("historical GODEBUG scheduler compatibility not proved for checked channel close")
					}
				}
				if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="fmt"&&!allowedFmt[id]{
					return nil,fmt.Errorf("historical GODEBUG compatibility requires direct scalar console use of fmt")
				}
			}
		}
	}
	for _,setting:=range c.Settings{
		effect:=typedIRArchivedCompatibilityEffect{typedIRArchivedDefaultSetting:setting}
		if !selected[setting.Package]{effect.Reason="owner-not-selected"}else{
			switch setting.Package+"/"+setting.Name{
			case "runtime/panicnil":
				effect.Reason="no-checked-panic-or-recover"
			case "runtime/containermaxprocs","runtime/updatemaxprocs":
				effect.Reason="no-source-concurrency-or-runtime-observer"
			case "runtime/decoratemappings":
				effect.Reason="no-process-inspection-provider"
			case "time/asynctimerchan":
				effect.Reason="no-timer-capable-direct-stock-use"
			case "os/winreadlinkvolume","os/winsymlink":
				effect.Reason="linux-only-selected-source"
			case "crypto/cryptocustomrand", "math/rand/randseednop":
				// These packages are present behind the synthetic driver.
				// The serial test harness has no driver flags or random
				// providers. The complete client check above admits only
				// basic reporting, pure computation and scalar console I/O.
				if s.unit == nil {
					return nil,fmt.Errorf("historical GODEBUG %s compatibility not proved for selected package %s",setting.Name,setting.Package)
				}
				effect.Reason = "serial-unit-no-random-reader-or-seed-operation"
			default:
				return nil,fmt.Errorf("historical GODEBUG %s compatibility not proved for selected package %s",setting.Name,setting.Package)
			}
		}
		proof.Effects=append(proof.Effects,effect)
	}
	return proof,nil
}

const typedIRArchivedImplicitLanguageSHA = "724c0bc61f114149c33e64276ad38be7b27a31570a06c41b17ded76e844aef68"

func typedIRAuthenticateArchivedImplicitLanguage(env typedIRGoEnvironment)error{
	if env.GOVERSION!="go1.26.3"{return fmt.Errorf("different implicit module language driver")}
	raw,err:=externalSourceReadCache(env.GOROOT,"src/cmd/go/internal/gover/version.go",16<<10)
	if err!=nil||externalSHA(raw)!=typedIRArchivedImplicitLanguageSHA{
		return fmt.Errorf("different pinned Go 1.26.3 implicit module language source")
	}
	// This exact pinned driver source defines DefaultGoModVersion="1.16".
	// The ordinary Go compiler invokes -lang=go1.16 when Module.GoVersion
	// is absent. The independently authenticated donor go.mod must actually
	// omit the directive before its exact checked source owner gets this value.
	return nil
}

type typedIRArchivedImplicitLanguageRow struct{
	Package,File,DeclaredLanguage,EffectiveLanguage string
}
func(g *typedIRArchivedGraph) implicitLanguageRows()([]typedIRArchivedImplicitLanguageRow,error){
	if g==nil||g.checker==nil||g.checker.c==nil{return nil,fmt.Errorf("missing actual implicit module language owner")}
	var rows []typedIRArchivedImplicitLanguageRow
	seen:=0
	for _,name:=range g.checker.c.keys(){
		pkg:=g.checker.c.pkgs[name]
		lang:=g.checker.archivedImplicitLanguage[pkg]
		if lang==""{continue}
		seen++
		if pkg==nil||pkg.Module==nil||pkg.Module.Main||pkg.Module.GoVersion!=""||lang!="1.16"||pkg.Info==nil{
			return nil,fmt.Errorf("different actual implicit module source language: %s",name)
		}
		for i,file:=range pkg.Files{
			if i>=len(pkg.GoFiles)||pkg.Info.FileVersions[file]!="go1.16"{
				return nil,fmt.Errorf("different actual implicit checked file version: %s",name)
			}
			rows=append(rows,typedIRArchivedImplicitLanguageRow{Package:name,File:pkg.GoFiles[i],DeclaredLanguage:"",EffectiveLanguage:"go1.16"})
		}
	}
	if seen!=len(g.checker.archivedImplicitLanguage){return nil,fmt.Errorf("incomplete actual implicit module language receipt")}
	return rows,nil
}
