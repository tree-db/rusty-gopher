package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A wall value carries an instant and its own wall zone. It is not an epoch
// scalar, a pointer to a location or a replacement for time.Local.
type wallFixtureInstant struct {
	second, nano, offset int64
	zone string
	raw [7]int64
	canonicalUTC bool
}

type wallFixtureCell struct {
	field *types.Var
	text string
	err bool
	instant *wallFixtureInstant
}

type wallFixtureTable struct {
	binding *types.Var
	spec *ast.ValueSpec
	row *types.Struct
	data [][]wallFixtureCell
}

type wallFixturePackage struct {
	stock *types.Package
	stamp, month, location types.Type
	order []*wallFixtureTable
	tables map[*types.Var]*wallFixtureTable
	constructors map[*ast.CallExpr]wallFixtureInstant
	timeFields map[*ast.SelectorExpr]bool
	imports map[*ast.ImportSpec]bool
}

type wallFixturePlan map[*Package]*wallFixturePackage

func wallFixtureStockType(p *types.Package, n string) types.Type {
	v, ok := p.Scope().Lookup(n).(*types.TypeName)
	if !ok || v.IsAlias() {
		return nil
	}
	return v.Type()
}

func wallFixtureQualified(info *types.Info, x ast.Expr, path string) types.Object {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || info.Selections[s] != nil {
		return nil
	}
	i, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	q, ok := info.Uses[i].(*types.PkgName)
	if !ok || q.Imported().Path() != path {
		return nil
	}
	o := info.Uses[s.Sel]
	if o == nil || o.Pkg() != q.Imported() || q.Imported().Scope().Lookup(o.Name()) != o {
		return nil
	}
	return o
}

func wallFixtureConstString(info *types.Info, x ast.Expr) (string, bool) {
	v := info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

func wallFixtureConstInt(info *types.Info, x ast.Expr) (int64, bool) {
	v := info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func (p *wallFixturePackage) checkedFixedZone(info *types.Info, x ast.Expr) (*time.Location, bool) {
	if v, _ := wallFixtureQualified(info, x, "time").(*types.Var); v != nil &&
		v == p.stock.Scope().Lookup("UTC") && types.Identical(v.Type(), types.NewPointer(p.location)) {
		return time.UTC, true
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return nil, false
	}
	f, ok := wallFixtureQualified(info, call.Fun, "time").(*types.Func)
	if !ok || f != p.stock.Scope().Lookup("FixedZone") {
		return nil, false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(0).Type(), types.NewPointer(p.location)) {
		return nil, false
	}
	name, nameOK := wallFixtureConstString(info, call.Args[0])
	offset, offsetOK := wallFixtureConstInt(info, call.Args[1])
	if !nameOK || len(name) > 128 || !offsetOK || offset < -86400 || offset > 86400 {
		return nil, false
	}
	return time.FixedZone(name, int(offset)), true
}

// Go's Date normalization runs only on certified constants with a bounded
// fixed stock zone. No source function or configurable ambient clock runs.
func (p *wallFixturePackage) checkedDate(info *types.Info, call *ast.CallExpr) (wallFixtureInstant, bool) {
	var w wallFixtureInstant
	f, ok := wallFixtureQualified(info, call.Fun, "time").(*types.Func)
	if !ok || f != p.stock.Scope().Lookup("Date") || len(call.Args) != 8 || call.Ellipsis.IsValid() {
		return w, false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 8 || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), p.stamp) ||
		!types.Identical(s.Params().At(7).Type(), types.NewPointer(p.location)) {
		return w, false
	}
	var a [7]int
	for i := range a {
		want := types.Type(types.Typ[types.Int])
		if i == 1 {
			want = p.month
		}
		n, valid := wallFixtureConstInt(info, call.Args[i])
		bound := int64(1_000_000)
		if i == 6 {
			bound = 1_000_000_000_000
		}
		if !valid || n < -bound || n > bound || !types.Identical(s.Params().At(i).Type(), want) {
			return w, false
		}
		a[i] = int(n)
	}
	z, ok := p.checkedFixedZone(info, call.Args[7])
	if !ok {
		return w, false
	}
	v := time.Date(a[0], time.Month(a[1]), a[2], a[3], a[4], a[5], a[6], z)
	label, offset := v.Zone()
	out:=wallFixtureInstant{second:v.Unix(),nano:int64(v.Nanosecond()),zone:label,offset:int64(offset),canonicalUTC:z==time.UTC}
	for i,n:=range a {
		out.raw[i]=int64(n)
	}
	return out,true
}

func wallFixtureCheckedDecimal(info *types.Info, call *ast.CallExpr) (string, bool) {
	f, ok := wallFixtureQualified(info, call.Fun, "fmt").(*types.Func)
	if !ok || f.Name() != "Sprintf" || len(call.Args) != 2 || call.Ellipsis.IsValid() || !types.Identical(info.TypeOf(call), types.Typ[types.String]) {
		return "", false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) {
		return "", false
	}
	mask, maskOK := wallFixtureConstString(info, call.Args[0])
	n, nOK := wallFixtureConstInt(info, call.Args[1])
	source := info.TypeOf(call.Args[1])
	if source==nil {return "",false}
	t := types.Default(source)
	if !maskOK || !nOK || n < 0 || !types.Identical(t, types.Typ[types.Int]) ||
		len(mask) < 4 || !strings.HasPrefix(mask, "%0") || !strings.HasSuffix(mask, "d") {
		return "", false
	}
	digits := mask[2:len(mask)-1]
	for _, ch := range digits {
		if ch < '0' || ch > '9' {
			return "", false
		}
	}
	width, failure := strconv.Atoi(digits)
	if failure != nil || width < 1 || width > 1024 {
		return "", false
	}
	value := strconv.FormatInt(n, 10)
	return strings.Repeat("0", max(0, width-len(value))) + value, true
}

func (p *wallFixturePackage) checkedCell(info *types.Info, x ast.Expr, f *types.Var) (wallFixtureCell, bool) {
	target := f.Type()
	cell := wallFixtureCell{field:f}
	if types.Identical(target, types.Typ[types.String]) {
		if s, ok := wallFixtureConstString(info, x); ok {
			cell.text = s
			return cell, len(s) <= 16384
		}
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return cell, false
	}
	switch {
	case types.Identical(target, p.stamp):
		v, ok := p.checkedDate(info, call)
		if ok {
			cell.instant = &v
		}
		return cell, ok
	case goError(target):
		f, ok := wallFixtureQualified(info, call.Fun, "errors").(*types.Func)
		if !ok || f.Name() != "New" || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			return cell, false
		}
		s := f.Type().(*types.Signature)
		if s.Recv() != nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len()!=1 ||
			!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) || !goError(s.Results().At(0).Type()) {
			return cell, false
		}
		msg, ok := wallFixtureConstString(info, call.Args[0])
		cell.text, cell.err = msg, true
		return cell, ok && len(msg) <= 16384
	case types.Identical(target, types.Typ[types.String]):
		value, ok := wallFixtureCheckedDecimal(info, call)
		cell.text = value
		return cell, ok
	}
	return cell, false
}

func (p *wallFixturePackage) checkedTable(info *types.Info, v *types.Var, s *ast.ValueSpec) *wallFixtureTable {
	t, ok := v.Type().(*types.Slice)
	if !ok || v.Exported() || len(s.Names) != 1 || len(s.Values) != 1 || s.Names[0].Name == "_" {
		return nil
	}
	row, ok := t.Elem().(*types.Struct)
	lit, literal := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok || !literal || row.NumFields() < 1 || row.NumFields() > 16 ||
		len(lit.Elts) < 1 || len(lit.Elts) > 512 || !types.Identical(info.TypeOf(lit), t) {
		return nil
	}
	fields := map[*types.Var]bool{}
	hasTime := false
	for i:=0;i<row.NumFields();i++ {
		f:=row.Field(i)
		isTime:=types.Identical(f.Type(), p.stamp)
		if f.Embedded() || f.Name()=="_" || row.Tag(i)!="" ||
			(!isTime && !goError(f.Type()) && !types.Identical(f.Type(), types.Typ[types.String])) {
			return nil
		}
		hasTime = hasTime || isTime
		fields[f]=true
	}
	if !hasTime {
		return nil
	}
	out:=&wallFixtureTable{binding:v,spec:s,row:row}
	for _, elem:=range lit.Elts {
		r, ok:=ast.Unparen(elem).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(r),row) {
			return nil
		}
		seen:=map[*types.Var]bool{}
		var cells []wallFixtureCell
		for _, item:=range r.Elts {
			kv, ok:=item.(*ast.KeyValueExpr)
			if !ok {return nil}
			id, ok:=kv.Key.(*ast.Ident)
			if !ok {return nil}
			f, _:=info.Uses[id].(*types.Var)
			if !fields[f] || seen[f] {return nil}
			seen[f]=true
			cell, ok:=p.checkedCell(info,kv.Value,f)
			if !ok {return nil}
			cells=append(cells,cell)
		}
		out.data=append(out.data,cells)
	}
	return out
}

func wallFixtureOuter(n ast.Node, parent map[ast.Node]ast.Node) ast.Node {
	for {
		p, ok := parent[n].(*ast.ParenExpr)
		if !ok {
			return n
		}
		n = p
	}
}

func wallFixtureWritten(n ast.Node, parent map[ast.Node]ast.Node) bool {
	n = wallFixtureOuter(n, parent)
	switch p:=parent[n].(type) {
	case *ast.UnaryExpr:
		return p.Op==token.AND
	case *ast.IncDecStmt:
		return true
	case *ast.RangeStmt:
		return p.Tok==token.ASSIGN && (p.Key==n || p.Value==n)
	case *ast.AssignStmt:
		for _, lhs:=range p.Lhs {
			if lhs==n {return true}
		}
	}
	return false
}

func wallFixtureCanonicalUTC(c *Compiler, stock *types.Package) bool {
	// Only the trusted stock dependencies of a test data package may be
	// opaque here. All other packages in the translated graph must be
	// loaded with source so their uses and init bodies can be inspected.
	for _, key:=range c.keys() {
		p:=c.pkgs[key]
		for _, imp:=range p.Type.Imports() {
			if c.pkgs[imp.Path()]!=nil {continue}
			switch imp.Path() {
			case "errors","fmt","log","math","strconv","strings","testing","time":
			default:
				return false
			}
		}
		for _, file:=range p.Files {
			for _, group:=range file.Comments {
				for _, comment:=range group.List {
					if strings.HasPrefix(comment.Text,"//go:linkname ") {return false}
				}
			}
			parents:=mixedFixtureParents(file)
			allow:=true
			ast.Inspect(file,func(n ast.Node) bool {
				s,ok:=n.(*ast.SelectorExpr)
				if ok && wallFixtureQualified(p.Info,s,"time")==stock.Scope().Lookup("UTC") && wallFixtureWritten(s,parents) {
					allow=false
				}
				return allow
			})
			if !allow {return false}
		}
	}
	return true
}

func wallFixtureErrorRead(p *Package, field *ast.SelectorExpr, parent map[ast.Node]ast.Node) bool {
	n:=wallFixtureOuter(field,parent)
	switch x:=parent[n].(type) {
	case *ast.BinaryExpr:
		if x.Op!=token.EQL && x.Op!=token.NEQ {return false}
		y:=x.X
		if y==n {y=x.Y}
		id,_:=ast.Unparen(y).(*ast.Ident)
		return id!=nil && p.Info.ObjectOf(id)==types.Universe.Lookup("nil")
	case *ast.SelectorExpr:
		m:=p.Info.Selections[x]
		call,_:=parent[wallFixtureOuter(x,parent)].(*ast.CallExpr)
		return m!=nil && m.Kind()==types.MethodVal && m.Obj().Name()=="Error" &&
			goError(m.Recv()) && call!=nil && ast.Unparen(call.Fun)==x && len(call.Args)==0
	case *ast.CallExpr:
		s,_:=ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if s==nil {return false}
		m:=p.Info.Selections[s]
		if m==nil || m.Kind()!=types.MethodVal || !standardTestT(m.Recv()) {return false}
		switch m.Obj().Name() {
		case "Error","Fatal","Log":
			return true // default text formatting for the certified errors.New value
		case "Errorf","Fatalf","Logf":
			// Only the literal, unmodified string/error verbs in the
			// scoped diagnostic. Address/type/flag verbs would expose
			// properties not retained by the text-error ABI.
			return wallFixtureDiagnosticErrorOperand(p.Info,x,n)
		}
	}
	return false
}

func wallFixtureDiagnosticErrorOperand(info *types.Info, call *ast.CallExpr, operand ast.Node) bool {
	if call.Ellipsis.IsValid() || len(call.Args)<2 {return false}
	mask,ok:=wallFixtureConstString(info,call.Args[0])
	if !ok {return false}
	arg,wanted:=1,false
	for i:=0;i<len(mask);i++ {
		if mask[i]!='%' {continue}
		i++
		if i==len(mask) {return false}
		if mask[i]=='%' {continue}
		if arg>=len(call.Args) {return false}
		switch mask[i] {
		case 'v','s','d','q','t':
		default:
			return false
		}
		if call.Args[arg]==operand {
			wanted=mask[i]=='v' || mask[i]=='s'
		}
		arg++
	}
	return wanted && arg==len(call.Args)
}

func (p *wallFixturePackage) tableUsesClose(pkg *Package) bool {
	parents:=map[ast.Node]ast.Node{}
	for _, f:=range pkg.Files {
		for a,b:=range mixedFixtureParents(f) {
			parents[a]=b
		}
	}
	rows:=map[*types.Var]*types.Struct{}
	for id,obj:=range pkg.Info.Uses {
		v,_:=obj.(*types.Var)
		table:=p.tables[v]
		if table==nil {continue}
		outer:=wallFixtureOuter(id,parents)
		r,ok:=parents[outer].(*ast.RangeStmt)
		if !ok || r.X!=outer || r.Tok!=token.DEFINE {return false}
		value,ok:=r.Value.(*ast.Ident)
		if !ok || value.Name=="_" {return false}
		row,ok:=pkg.Info.Defs[value].(*types.Var)
		if !ok || !types.Identical(row.Type(),table.row) {return false}
		rows[row]=table.row
	}
	for id,obj:=range pkg.Info.Uses {
		v,_:=obj.(*types.Var)
		row:=rows[v]
		if row==nil {continue}
		outer:=wallFixtureOuter(id,parents)
		s,ok:=parents[outer].(*ast.SelectorExpr)
		if !ok || s.X!=outer || wallFixtureWritten(s,parents) {return false}
		field:=pkg.Info.Selections[s]
		if field==nil || field.Kind()!=types.FieldVal || field.Indirect() || len(field.Index())!=1 ||
			!types.Identical(field.Recv(),row) {return false}
		if goError(field.Obj().Type()) && !wallFixtureErrorRead(pkg,s,parents) {return false}
		if types.Identical(field.Obj().Type(),p.stamp) {
			p.timeFields[s]=true
		}
	}
	return true
}

func (c *Compiler) inspectWallFixturePackage(pkg *Package) *wallFixturePackage {
	var stock *types.Package
	for _,imp:=range pkg.Type.Imports() {
		if imp.Path()=="time" {stock=imp}
	}
	if stock==nil || c.pkgs["time"]!=nil || c.pkgs["errors"]!=nil || c.pkgs["fmt"]!=nil {return nil}
	if _,ok:=stock.Scope().Lookup("UTC").(*types.Var);!ok {return nil}
	p:=&wallFixturePackage{stock:stock,stamp:wallFixtureStockType(stock,"Time"),
		month:wallFixtureStockType(stock,"Month"),location:wallFixtureStockType(stock,"Location"),
		tables:map[*types.Var]*wallFixtureTable{},constructors:map[*ast.CallExpr]wallFixtureInstant{},
		timeFields:map[*ast.SelectorExpr]bool{},imports:map[*ast.ImportSpec]bool{}}
	if p.stamp==nil || p.month==nil || p.location==nil {return nil}
	for _,file:=range pkg.Files {
		f:=c.fs.File(file.Pos())
		if f==nil || !strings.HasSuffix(f.Name(),"_test.go") {return nil}
		for _,raw:=range file.Decls {
			switch d:=raw.(type) {
			case *ast.FuncDecl:
				if d.Body==nil || d.Name.Name=="init" {return nil}
			case *ast.GenDecl:
				if d.Tok!=token.VAR {continue}
				for _,raw:=range d.Specs {
					s:=raw.(*ast.ValueSpec)
					if len(s.Names)!=1 {return nil}
					v,ok:=pkg.Info.Defs[s.Names[0]].(*types.Var)
					if !ok || v.Pkg()!=pkg.Type || v.Parent()!=pkg.Type.Scope() {return nil}
					table:=p.checkedTable(pkg.Info,v,s)
					if table==nil {return nil}
					p.tables[v]=table
				}
			}
		}
	}
	if len(p.tables)==0 || !wallFixtureCanonicalUTC(c, stock) || !p.tableUsesClose(pkg) {return nil}
	// Run these exact fields in Go's declaration-independent InitOrder.
	// Decline a package with other init rows rather than move work across them.
	order,err:=checkedPackageInitialization(pkg.Type,pkg.Info)
	if err!=nil || len(order)!=len(p.tables) {return nil}
	for _,init:=range order {
		if len(init.destinations)!=1 {return nil}
		table:=p.tables[init.destinations[0]]
		if table==nil || init.expression!=table.spec.Values[0] {return nil}
		p.order=append(p.order,table)
	}
	// Additional direct Date constructors in original test bodies reuse the
	// same typed, by-value ABI. Unsupported calls still use normal refusal.
	for _,file:=range pkg.Files {
		for _,decl:=range file.Decls {
			f,ok:=decl.(*ast.FuncDecl)
			if !ok || f.Body==nil {continue}
			ast.Inspect(f.Body,func(n ast.Node) bool {
				if call,ok:=n.(*ast.CallExpr);ok {
					if v,ok:=p.checkedDate(pkg.Info,call);ok {
						p.constructors[call]=v
					}
				}
				return true
			})
		}
	}
	// Import permission is per canonical binding, including original imports
	// retained by root selection. Do not authorize an unrelated time call.
	covered:=map[*ast.Ident]bool{}
	mark:=func(root ast.Node) {
		ast.Inspect(root,func(node ast.Node) bool {
			id,ok:=node.(*ast.Ident)
			if ok {
				if imp,ok:=pkg.Info.Uses[id].(*types.PkgName);ok && imp.Imported()==stock {
					covered[id]=true
				}
			}
			return true
		})
	}
	for _, table:=range p.order {mark(table.spec)}
	for call:=range p.constructors {mark(call)}
	blocked:=map[*types.PkgName]bool{}
	for id,obj:=range pkg.Info.Uses {
		if imp,ok:=obj.(*types.PkgName);ok && imp.Imported()==stock && !covered[id] {
			blocked[imp]=true
		}
	}
	for _,file:=range pkg.Files {
		for _,im:=range file.Imports {
			o:=testImportObject(pkg,im)
			if o!=nil && o.Imported()==stock && o.Name()!="_" && o.Name()!="." && !blocked[o] {
				p.imports[im]=true
			}
		}
	}
	return p
}

func (e Emitter) wallFixtureImport(im *ast.ImportSpec) bool {
	p:=e.c.wallCalendarFixtures[e.p]
	return e.test && p!=nil && p.imports[im]
}

func (c *Compiler) collectWallCalendarFixtures() {
	if !c.wallCalendarUTCProfile || !c.stockWorkerTime {return}
	var candidates []*Package
	for _,key:=range c.keys() {
		if !c.testOnly[key] {continue}
		p:=c.pkgs[key]
		for _,imp:=range p.Type.Imports() {
			if imp.Path()=="time" && wallFixtureCandidate(p,wallFixtureStockType(imp,"Time")) {
				candidates=append(candidates,p)
				break
			}
		}
	}
	if len(candidates)==0 || !c.literalNumericProfile() {return}
	out,err:=c.literalNumericDriver("env","GOROOT").Output()
	root:=strings.TrimSpace(string(out))
	if err!=nil || !filepath.IsAbs(root) {fail("wall-calendar-fixtures","cannot locate stock Go root")}
	for _, source:=range []struct{path,sum string}{
		{"src/time/time.go","e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a"},
		{"src/time/zoneinfo.go","03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c"},
		{"src/errors/errors.go","865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"},
		{"src/fmt/format.go","a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"},
	} {
		raw,err:=os.ReadFile(filepath.Join(root,filepath.FromSlash(source.path)))
		if err!=nil || fmt.Sprintf("%x",sha256.Sum256(raw))!=source.sum {
			fail("wall-calendar-fixtures","stock source differs: "+source.path)
		}
	}
	plans:=wallFixturePlan{}
	for _,pkg:=range candidates {
		if x:=c.inspectWallFixturePackage(pkg);x!=nil {plans[pkg]=x}
	}
	if len(plans)!=0 {c.wallCalendarFixtures=plans}
}

// The expensive stock-provenance query is only done for a test package
// with a possible typed calendar table, not every import of time.
func wallFixtureCandidate(p *Package, stamp types.Type) bool {
	if stamp==nil {return false}
	for _, init:=range p.Info.InitOrder {
		if len(init.Lhs)!=1 || init.Lhs[0].Exported() {continue}
		v,ok:=init.Lhs[0].Type().(*types.Slice)
		if !ok {continue}
		row,ok:=v.Elem().(*types.Struct)
		if !ok {continue}
		for i:=0;i<row.NumFields();i++ {
			if types.Identical(row.Field(i).Type(),stamp) {return true}
		}
	}
	return false
}

func (e Emitter) wallFixtureRow(t types.Type) bool {
	if e.test {
		if p:=e.c.wallCalendarFixtures[e.p];p!=nil {
			for _, table:=range p.order {
				if types.Identical(table.row,t) {return true}
			}
		}
	}
	return false
}

func (e Emitter) wallFixtureValueType(t types.Type) string {
	if e.test {
		if p:=e.c.wallCalendarFixtures[e.p];p!=nil && t!=nil {
			if types.Identical(t,p.stamp) {
				return "crate::go_wall_calendar::Wall"
			}
		}
	}
	return ""
}

func (e Emitter) wallFixtureRustString(s string) string {
	return "crate::go_string::Str::new(" + e.c.sourceByteLiteral(s) + ")"
}

func (e Emitter) wallFixtureInstant(v wallFixtureInstant) string {
	args:=make([]string,len(v.raw))
	for i,raw:=range v.raw {
		args[i]=fmt.Sprintf("%di64",raw)
	}
	// Emit raw Go calendar components to the common normalizer. The
	// host Go value is an audit reference, not the rendered result.
	return fmt.Sprintf("crate::go_wall_calendar::Wall::from_parts([%s], %s, %di64, %t)",
		strings.Join(args,", "),e.wallFixtureRustString(v.zone),v.offset,v.canonicalUTC)
}


func (e Emitter) wallFixtureOrigin(p *wallFixturePackage, root ast.Expr) bool {
	switch x:=ast.Unparen(root).(type) {
	case *ast.CallExpr:
		_,ok:=p.constructors[x]
		return ok
	case *ast.SelectorExpr:
		return p.timeFields[x]
	}
	return false
}

// Identical nominal methods on values that are already proved wall values.
// Unknown clocks, locations, method values and other Go Time operators do
// not get an inferred implementation from this carrier.
func (e Emitter) wallFixtureCall(n *ast.CallExpr) string {
	p:=e.c.wallCalendarFixtures[e.p]
	if !e.test || p==nil || n.Ellipsis.IsValid() {return ""}
	if v,ok:=p.constructors[n];ok {return e.wallFixtureInstant(v)}
	sel,ok:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {return ""}
	selection:=e.p.Info.Selections[sel]
	if selection==nil || selection.Kind()!=types.MethodVal || selection.Indirect() ||
		len(selection.Index())!=1 || !types.Identical(selection.Recv(),p.stamp) || !e.wallFixtureOrigin(p,sel.X) {return ""}
	f,ok:=selection.Obj().(*types.Func)
	if !ok || f.Pkg()!=p.stock {return ""}
	s:=f.Type().(*types.Signature)
	if s.Recv()==nil || !types.Identical(s.Recv().Type(),p.stamp) || s.Variadic() ||
		s.Params().Len()!=len(n.Args) {return ""}
	integer:=types.Type(types.Typ[types.Int])
	var op string
	var want []types.Type
	switch f.Name() {
	case "Clock":
		op,want="clock",[]types.Type{integer,integer,integer}
	case "Zone":
		op,want="zone",[]types.Type{types.Typ[types.String],integer}
	case "Unix":
		op,want="unix",[]types.Type{types.Typ[types.Int64]}
	case "Nanosecond":
		op,want="nanosecond",[]types.Type{integer}
	case "Year":
		op,want="year",[]types.Type{integer}
	case "Day":
		op,want="day",[]types.Type{integer}
	case "Hour":
		op,want="hour",[]types.Type{integer}
	case "Minute":
		op,want="minute",[]types.Type{integer}
	case "Second":
		op,want="second",[]types.Type{integer}
	case "YearDay":
		op,want="year_day",[]types.Type{integer}
	case "ISOWeek":
		op,want="iso_week",[]types.Type{integer,integer}
	case "IsZero":
		op,want="is_zero",[]types.Type{types.Typ[types.Bool]}
	case "Equal":
		op,want="equal",[]types.Type{types.Typ[types.Bool]}
	default:
		return ""
	}
	if len(want)!=s.Results().Len() {return ""}
	for i,t:=range want {
		if t==nil || !types.Identical(t,s.Results().At(i).Type()) {return ""}
	}
	arg:=""
	if op=="equal" {
		if len(n.Args)!=1 || !types.Identical(s.Params().At(0).Type(),p.stamp) ||
			!e.wallFixtureOrigin(p,n.Args[0]) {return ""}
		// The generated receiver precedes the single argument, as in Go.
		e.checkSiblingTrapOrder([]ast.Expr{sel.X,n.Args[0]}, "wall calendar Equal operands require ordinary Go evaluation order")
		arg="&("+e.eval(n.Args[0],p.stamp)+")"
	} else if len(n.Args)!=0 {
		return ""
	}
	return "("+e.eval(sel.X,p.stamp)+")."+op+"("+arg+")"
}

//go:embed runtime/wall_calendar_fixtures.rs
var wallFixtureRuntime string

func (e Emitter) wallFixtureTableName(v *types.Var) string {
	// Always use the checked package facade so same-file readable
	// names and local shadowing resolve the same sealed backing.
	return "crate::"+e.c.layoutPackageMember(v.Pkg().Path(),v,v.Name())
}

func (e Emitter) wallFixtureDeclaration(v *types.Var,s *ast.ValueSpec) (string,string,bool) {
	p:=e.c.wallCalendarFixtures[e.p]
	if !e.test || p==nil || p.tables[v]==nil || p.tables[v].spec!=s {return "","",false}
	e.c.usesWallCalendarFixtures=true
	table:=p.tables[v]
	row:=e.valueType(table.row,s)
	typ:=e.valueType(v.Type(),s)
	var rows []string
	for _, fields:=range table.data {
		var members []string
		for _, f:=range fields {
			var value string
			switch {
			case f.instant!=nil:
				value=e.wallFixtureInstant(*f.instant)
			case f.err:
				value=e.newTextError(e.wallFixtureRustString(f.text))
			default:
				value=e.wallFixtureRustString(f.text)
			}
			members=append(members,name(f.field.Name())+": "+value)
		}
		if len(members)!=table.row.NumFields() {
			members=append(members,"..Default::default()")
		}
		rows=append(rows,row+" { "+strings.Join(members,", ")+" }")
	}
	leaf:="_rg_wall_fixture_"+name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = <%s>::literal(vec![%s]); }\n",
		leaf,typ,typ,strings.Join(rows,",\n")),leaf+" as "+e.c.readableName(v,v.Name()),true
}

func (e Emitter) wallFixturePrelude() string {
	var body strings.Builder
	if p:=e.c.wallCalendarFixtures[e.p];e.test && p!=nil {
		for _, table:=range p.order {
			fmt.Fprintf(&body,"%s.with(|_| ());\n", e.wallFixtureTableName(table.binding))
		}
	}
	return body.String()
}

func (c *Compiler) emitWallCalendarFixtures(top *strings.Builder) {
	if len(c.wallCalendarFixtures) == 0 && c.wallStockFlow == nil {
		return
	}
	c.emitGo1263Licenses()
	if c.wallStockFlow != nil {
		top.WriteString("mod go_wall_calendar;\n")
	} else {
		top.WriteString("#[cfg(test)] mod go_wall_calendar;\n")
	}
	provider := wallFixtureRuntime + "\n" + wallFixtureCivilRuntime
	if p := c.wallStockFlow; p != nil && (p.timestampParsing || p.timestampFormatting) {
		provider += "\n" + wallTimestampRuntime
	}
	c.files["src/go_wall_calendar.rs"] = []byte(provider)
	if p := c.wallStockFlow; p != nil {
		scope, _ := json.MarshalIndent(struct {
			Profile, Go, Target, Local string
			Calls int
		}{"closed-wall-calendar-utc", "1.26.3", "linux/amd64/v1", "TZ=UTC", len(p.calls)}, "", "  ")
		c.files["go2rust-wall-calendar-profile.json"] = append(scope, '\n')
	}
	type entry struct {Package string; Table string; Rows int}
	var ledger []entry
	for _, key:=range c.keys() {
		p:=c.pkgs[key]
		if data:=c.wallCalendarFixtures[p];data!=nil {
			for _, table:=range data.order {
				ledger=append(ledger,entry{key,table.binding.Name(),len(table.data)})
			}
		}
	}
	report,_:=json.MarshalIndent(ledger,"","  ")
	c.files["go2rust-wall-calendar-fixtures.json"]=append(report,'\n')
}

// Shared unchanged Gregorian kernel from the pinned native epoch path.
const wallFixtureCivilRuntime = `fn civil(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let d = z.rem_euclid(146_097);
    let y = (d - d / 1_460 + d / 36_524 - d / 146_096) / 365;
    let doy = d - (365 * y + y / 4 - y / 100);
    let march_month = (5 * doy + 2) / 153;
    let m = march_month + if march_month < 10 { 3 } else { -9 };
    (era * 400 + y + if m <= 2 { 1 } else { 0 }, m, doy - (153 * march_month + 2) / 5 + 1)
}
`
