package compiler

import (
	"crypto/sha256"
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

const utcCalendarSourceSHA = "e8b6ea9e6e7cb890aeed1d24ee7163a2237b6fa78ffc564efb8688dba717f02a"
const utcCalendarZoneSourceSHA = "03bc9ba0ed7f4657121992620a83621f2ac7c5a6eb8b559d46600829e618211c"
const utcCalendarMaxOffset = 86400

type utcCalendarSite struct {
	date        [7]int
	wallSeconds int64
	location    ast.Expr
	method      string
	receiver    ast.Expr
	argument    ast.Expr
	fixed       *utcCalendarFixed
	seconds     *int64
}

type utcCalendarFixed struct {
	label  string
	offset ast.Expr
}

type utcCalendarPlan struct {
	stock    *types.Package
	stamp    types.Type
	month    types.Type
	duration types.Type
	loc      types.Type
	imports  map[*ast.ImportSpec]bool
	sites    map[*ast.CallExpr]utcCalendarSite
}

func utcStockType(pkg *types.Package, name string) types.Type {
	n, ok := pkg.Scope().Lookup(name).(*types.TypeName)
	if !ok || n.IsAlias() {
		return nil
	}
	return n.Type()
}

func (p *utcCalendarPlan) packageSelector(info *types.Info, x ast.Expr) (*ast.Ident, types.Object) {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || info.Selections[sel] != nil {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	imp, ok := info.Uses[id].(*types.PkgName)
	obj := info.Uses[sel.Sel]
	if !ok || imp.Imported() != p.stock || obj == nil || p.stock.Scope().Lookup(obj.Name()) != obj {
		return nil, nil
	}
	return id, obj
}

// Constant civil inputs need no hidden runtime lookup. A location must be
// separately proven to be canonical UTC or a closed fixed-offset value.
func (p *utcCalendarPlan) dateSite(info *types.Info, call *ast.CallExpr) (utcCalendarSite, bool) {
	_, raw := p.packageSelector(info, call.Fun)
	f, ok := raw.(*types.Func)
	if !ok || f.Name() != "Date" || len(call.Args) != 8 || call.Ellipsis.IsValid() {
		return utcCalendarSite{}, false
	}
	loc := types.NewPointer(p.loc)
	sig, isSig := f.Type().(*types.Signature)
	if !utcCalendarIdentical(info.TypeOf(call.Args[7]), loc) ||
		!isSig || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 8 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), p.stamp) ||
		!types.Identical(sig.Params().At(7).Type(), loc) {
		return utcCalendarSite{}, false
	}
	limits := [7][2]int64{{1, 9999}, {1, 12}, {1, 31}, {0, 23}, {0, 59}, {0, 59}, {0, 999999999}}
	var out utcCalendarSite
	for i, bound := range limits {
		want := types.Type(types.Typ[types.Int])
		if i == 1 {
			want = p.month
		}
		value := info.Types[ast.Unparen(call.Args[i])].Value
		if value == nil || value.Kind() != constant.Int || !types.Identical(sig.Params().At(i).Type(), want) {
			return utcCalendarSite{}, false
		}
		n, ok := constant.Int64Val(value)
		if !ok || n < bound[0] || n > bound[1] {
			return utcCalendarSite{}, false
		}
		out.date[i] = int(n)
	}
	a := out.date
	t := time.Date(a[0], time.Month(a[1]), a[2], a[3], a[4], a[5], a[6], time.UTC)
	if y, m, d := t.Date(); y != a[0] || int(m) != a[1] || d != a[2] {
		return utcCalendarSite{}, false
	}
	out.wallSeconds, out.location = t.Unix(), call.Args[7]
	return out, true
}

func utcCalendarIdentical(want, got types.Type) bool {
	return want != nil && got != nil && types.Identical(want, got)
}

func (p *utcCalendarPlan) fixedSite(info *types.Info, call *ast.CallExpr) (*utcCalendarFixed, bool) {
	_, obj := p.packageSelector(info, call.Fun)
	fn, ok := obj.(*types.Func)
	if !ok || fn.Name() != "FixedZone" || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, false
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(s.Results().At(0).Type(), types.NewPointer(p.loc)) {
		return nil, false
	}
	name := info.Types[ast.Unparen(call.Args[0])].Value
	if name == nil || name.Kind() != constant.String {
		return nil, false
	}
	return &utcCalendarFixed{label: constant.StringVal(name), offset: call.Args[1]}, true
}

// An exact whole-second stock Duration cannot round on conversion through
// float64 in this interval. This does not implement general Duration.Seconds.
func (p *utcCalendarPlan) secondsSite(info *types.Info, x ast.Expr) (*ast.CallExpr, utcCalendarSite, bool) {
	conv, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(conv.Args) != 1 || conv.Ellipsis.IsValid() {
		return nil, utcCalendarSite{}, false
	}
	id, ok := ast.Unparen(conv.Fun).(*ast.Ident)
	if !ok || info.Uses[id] != types.Universe.Lookup("int") {
		return nil, utcCalendarSite{}, false
	}
	call, ok := ast.Unparen(conv.Args[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil, utcCalendarSite{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, utcCalendarSite{}, false
	}
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() ||
		len(m.Index()) != 1 || !types.Identical(m.Recv(), p.duration) {
		return nil, utcCalendarSite{}, false
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || f.Pkg() != p.stock || f.Name() != "Seconds" {
		return nil, utcCalendarSite{}, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), p.duration) ||
		sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nil, utcCalendarSite{}, false
	}
	v := info.Types[ast.Unparen(sel.X)].Value
	if v == nil || v.Kind() != constant.Int {
		return nil, utcCalendarSite{}, false
	}
	ns, ok := constant.Int64Val(v)
	const second = int64(1000000000)
	if !ok || ns%second != 0 || ns < -utcCalendarMaxOffset*second || ns > utcCalendarMaxOffset*second {
		return nil, utcCalendarSite{}, false
	}
	n := ns / second
	return conv, utcCalendarSite{seconds: &n, argument: sel.X}, true
}

func (p *utcCalendarPlan) methodSite(info *types.Info, call *ast.CallExpr) (utcCalendarSite, bool) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || call.Ellipsis.IsValid() {
		return utcCalendarSite{}, false
	}
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() ||
		len(m.Index()) != 1 || !types.Identical(m.Recv(), p.stamp) {
		return utcCalendarSite{}, false
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || f.Pkg() != p.stock {
		return utcCalendarSite{}, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), p.stamp) ||
		sig.Variadic() {
		return utcCalendarSite{}, false
	}
	if f.Name() != "Equal" || len(call.Args) != 1 || sig.Params().Len() != 1 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), p.stamp) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return utcCalendarSite{}, false
	}
	return utcCalendarSite{method: "equal", receiver: sel.X, argument: call.Args[0]}, true
}

func (c *Compiler) planClosedUTCCalendar() *utcCalendarPlan {
	if !c.stockWorkerTime || c.pkgs["time"] != nil || c.nativeEpoch != nil || c.localSwitchClock != nil {
		return nil
	}
	keys := c.keys()
	var stock *types.Package
	for _, k := range keys {
		for _, imp := range c.pkgs[k].Type.Imports() {
			if imp.Path() == "time" {
				if stock != nil && stock != imp {
					return nil
				}
				stock = imp
			}
		}
	}
	if stock == nil {
		return nil
	}
	p := &utcCalendarPlan{
		stock: stock, stamp: utcStockType(stock, "Time"), month: utcStockType(stock, "Month"),
		duration: utcStockType(stock, "Duration"), loc: utcStockType(stock, "Location"),
		imports: map[*ast.ImportSpec]bool{}, sites: map[*ast.CallExpr]utcCalendarSite{},
	}
	if p.stamp == nil || p.month == nil || p.duration == nil || p.loc == nil {
		return nil
	}

	stamp := func(t types.Type) bool { return utcCalendarIdentical(t, p.stamp) }
	locationType := types.NewPointer(p.loc)
	location := func(t types.Type) bool { return utcCalendarIdentical(t, locationType) }
	slots := map[*types.Var]bool{}
	zones := map[*types.Var]bool{}
	type secondsBinding struct {
		call *ast.CallExpr
		site utcCalendarSite
	}
	wholeSeconds := map[*types.Var]secondsBinding{}
	formals := map[*types.Func]map[int]bool{}
	edges := map[*ast.Ident]bool{}
	used := map[ast.Expr]bool{}
	source := map[*ast.CallExpr]utcCalendarSite{}
	nUsed := map[*types.Func]int{}
	valid := true

	for _, key := range keys {
		pkg := c.pkgs[key]
		info := pkg.Info
		for _, file := range pkg.Files {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if words := strings.Fields(comment.Text); len(words) != 0 && words[0] == "//go:linkname" {
						return nil
					}
				}
			}
			for _, im := range file.Imports {
				b := testImportObject(pkg, im)
				if b != nil && b.Imported() == stock {
					if b.Name() == "." || b.Name() == "_" {
						return nil
					}
					p.imports[im] = true
				}
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Name.IsExported() {
					continue
				}
				obj, ok := info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.Variadic() || sig.TypeParams().Len() != 0 {
					continue
				}
				next := 0
				for _, field := range fn.Type.Params.List {
					if !stamp(info.TypeOf(field.Type)) {
						next += max(1, len(field.Names))
						continue
					}
					id, raw := p.packageSelector(info, field.Type)
					if id == nil || raw != stock.Scope().Lookup("Time") || len(field.Names) == 0 {
						return nil
					}
					edges[id] = true
					if formals[obj] == nil {
						formals[obj] = make(map[int]bool)
					}
					for _, name := range field.Names {
						v, ok := info.Defs[name].(*types.Var)
						if !ok || name.Name == "_" || !stamp(v.Type()) {
							return nil
						}
						slots[v], formals[obj][next] = true, true
						next++
					}
				}
			}
			ast.Inspect(file, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.CallExpr:
					if s, ok := p.dateSite(info, n); ok {
						source[n] = s
					}
				case *ast.AssignStmt:
					if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
						id, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
						if ok && id.Name != "_" {
							v, ok := info.Defs[id].(*types.Var)
							if ok {
								if stamp(v.Type()) {
									slots[v] = true
								} else if location(v.Type()) {
									zones[v] = true
								} else if call, site, ok := p.secondsSite(info, n.Rhs[0]); ok {
									wholeSeconds[v] = secondsBinding{call, site}
								}
							}
						}
					}
				}
				return true
			})
		}
	}
	if len(source) == 0 {
		return nil
	}

	markConstants := func(info *types.Info, x ast.Expr, typ types.Type) {
		ast.Inspect(x, func(node ast.Node) bool {
			if expr, ok := node.(*ast.SelectorExpr); ok {
				id, obj := p.packageSelector(info, expr)
				if v, ok := obj.(*types.Const); ok && types.Identical(v.Type(), typ) {
					edges[id] = true
				}
			}
			return true
		})
	}
	markSeconds := func(info *types.Info, call *ast.CallExpr, s utcCalendarSite) {
		p.sites[call] = s
		markConstants(info, s.argument, p.duration)
	}
	offset := func(info *types.Info, arg ast.Expr) bool {
		arg = ast.Unparen(arg)
		if v := info.Types[arg].Value; v != nil && v.Kind() == constant.Int {
			n, ok := constant.Int64Val(v)
			return ok && -utcCalendarMaxOffset <= n && n <= utcCalendarMaxOffset
		}
		if id, ok := arg.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				if b, ok := wholeSeconds[v]; ok {
					markSeconds(info, b.call, b.site)
					edges[id] = true
					return true
				}
			}
		}
		if call, site, ok := p.secondsSite(info, arg); ok {
			markSeconds(info, call, site)
			return true
		}
		return false
	}
	consumeZone := func(info *types.Info, arg ast.Expr, directDate bool) bool {
		x := ast.Unparen(arg)
		switch n := x.(type) {
		case *ast.Ident:
			v, ok := info.ObjectOf(n).(*types.Var)
			if !ok || !zones[v] {
				return false
			}
		case *ast.SelectorExpr:
			id, obj := p.packageSelector(info, n)
			if !directDate || id == nil || obj != stock.Scope().Lookup("UTC") || !location(obj.Type()) {
				return false
			}
			edges[id] = true
		case *ast.CallExpr:
			z, ok := p.fixedSite(info, n)
			if !ok || !offset(info, z.offset) {
				return false
			}
			id, _ := p.packageSelector(info, n.Fun)
			edges[id] = true
			p.sites[n] = utcCalendarSite{fixed: z}
		default:
			return false
		}
		used[x] = true
		return true
	}

	// A Time value is built only by a pinned UTC/fixed constructor, or copied
	// from a lexical slot with checked initialization or direct arguments.
	// Its method expressions, dynamic escapes and external API edges are not
	// part of this ABI.
	consume := func(info *types.Info, x ast.Expr) bool {
		x = ast.Unparen(x)
		switch n := x.(type) {
		case *ast.Ident:
			v, ok := info.ObjectOf(n).(*types.Var)
			if !ok || !slots[v] {
				return false
			}
		case *ast.CallExpr:
			s, ok := source[n]
			if !ok || !consumeZone(info, s.location, true) {
				return false
			}
			p.sites[n] = s
			id, _ := p.packageSelector(info, n.Fun)
			edges[id] = true
			// Month imports here are covered only as compile-time values.
			markConstants(info, n.Args[1], p.month)
		default:
			return false
		}
		used[x] = true
		return true
	}

	for _, key := range keys {
		pkg := c.pkgs[key]
		info := pkg.Info
		for _, file := range pkg.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if !valid {
					return false
				}
				switch n := node.(type) {
				case *ast.FuncLit:
					// This small ABI has no function value or capture path
					// by which a zero or foreign-zone stamp can be injected.
					ast.Inspect(n.Body, func(k ast.Node) bool {
						if x, ok := k.(ast.Expr); ok && (stamp(info.TypeOf(x)) || location(info.TypeOf(x))) {
							valid = false
						}
						return valid
					})
					return false
				case *ast.AssignStmt:
					for _, x := range n.Lhs {
						id, ok := ast.Unparen(x).(*ast.Ident)
						if !ok {
							continue
						}
						v, ok := info.ObjectOf(id).(*types.Var)
						if !ok {
							continue
						}
						if stamp(v.Type()) {
							valid = valid && len(n.Lhs) == 1 && len(n.Rhs) == 1 && slots[v] &&
								(n.Tok == token.DEFINE || n.Tok == token.ASSIGN) && consume(info, n.Rhs[0])
							used[id] = true
						}
						if location(v.Type()) {
							valid = valid && len(n.Lhs) == 1 && len(n.Rhs) == 1 && zones[v] &&
								(n.Tok == token.DEFINE || n.Tok == token.ASSIGN) && consumeZone(info, n.Rhs[0], false)
							used[id] = true
						}
					}
				case *ast.CallExpr:
					if site, ok := p.methodSite(info, n); ok {
						valid = valid && consume(info, site.receiver)
						if site.argument != nil {
							valid = valid && consume(info, site.argument)
						}
						p.sites[n] = site
					}
					if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
						if fn, ok := info.Uses[id].(*types.Func); ok && len(formals[fn]) != 0 {
							edges[id] = true
							nUsed[fn]++
							for i := range formals[fn] {
								valid = valid && i < len(n.Args) && consume(info, n.Args[i])
							}
						}
					}
				}
				return valid
			})
		}
	}
	if !valid || len(p.sites) == 0 {
		return nil
	}
	// Every otherwise escaping value or noncanonical use of the opaque
	// stock package invalidates this ABI, before the import is admitted.
	for _, key := range keys {
		info := c.pkgs[key].Info
		for id, obj := range info.Uses {
			switch o := obj.(type) {
			case *types.PkgName:
				if o.Imported() == stock && !edges[id] {
					return nil
				}
			case *types.Func:
				if len(formals[o]) != 0 && !edges[id] {
					return nil
				}
			case *types.Var:
				if _, fromSeconds := wholeSeconds[o]; fromSeconds && !edges[id] {
					return nil
				}
			}
		}
		for x, v := range info.Types {
			if v.IsValue() && (stamp(v.Type) || location(v.Type)) && !used[ast.Unparen(x)] {
				return nil
			}
		}
	}
	for fn := range formals {
		if nUsed[fn] == 0 {
			return nil
		}
	}
	return p
}

func (c *Compiler) collectClosedUTCCalendar() {
	p := c.planClosedUTCCalendar()
	if p == nil || !c.literalNumericProfile() {
		return
	}
	root, err := c.literalNumericDriver("env", "GOROOT").Output()
	dir := strings.TrimSpace(string(root))
	if err != nil || !filepath.IsAbs(dir) {
		fail("utc-calendar-profile", "cannot locate the stock Go root")
	}
	for _, pin := range []struct{ name, digest string }{
		{"time.go", utcCalendarSourceSHA}, {"zoneinfo.go", utcCalendarZoneSourceSHA},
	} {
		src, err := os.ReadFile(filepath.Join(dir, "src", "time", pin.name))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != pin.digest {
			fail("utc-calendar-profile", "stock source differs: time/"+pin.name)
		}
	}
	c.closedUTCCalendar = p
}

func (e Emitter) closedUTCValueType(t types.Type) string {
	if e.c == nil {
		return ""
	}
	if p := e.c.closedUTCCalendar; p != nil && t != nil {
		if types.Identical(t, p.stamp) {
			return "crate::go_closed_calendar::Stamp"
		}
		if types.Identical(t, types.NewPointer(p.loc)) {
			return "crate::go_closed_calendar::Zone"
		}
	}
	return ""
}

func (e Emitter) closedUTCCalendarCall(call *ast.CallExpr) string {
	p := e.c.closedUTCCalendar
	if p == nil {
		return ""
	}
	s, ok := p.sites[call]
	if !ok {
		return ""
	}
	if s.seconds != nil {
		return strconv.FormatInt(*s.seconds, 10) + "i64"
	}
	if s.fixed != nil {
		return "crate::go_closed_calendar::Zone::fixed(" + rustByteLiteral(s.fixed.label) + ", " +
			e.eval(s.fixed.offset, types.Typ[types.Int]) + ")"
	}
	if s.receiver != nil {
		receiver := e.eval(s.receiver, p.stamp)
		arg := ""
		if s.argument != nil {
			arg = e.eval(s.argument, p.stamp)
		}
		return "(" + receiver + ")." + s.method + "(" + arg + ")"
	}
	loc := "crate::go_closed_calendar::Zone::utc()"
	if _, obj := p.packageSelector(e.p.Info, s.location); obj != p.stock.Scope().Lookup("UTC") {
		loc = e.eval(s.location, types.NewPointer(p.loc))
	}
	return "crate::go_closed_calendar::Stamp::new(" + strconv.FormatInt(s.wallSeconds, 10) + "i64, " +
		strconv.Itoa(s.date[6]) + "i64, " + loc + ")"
}

func (c *Compiler) emitClosedUTCCalendar(top *strings.Builder) {
	if c.closedUTCCalendar == nil {
		return
	}
	c.emitGo1263Licenses()
	top.WriteString("mod go_closed_calendar;\n")
	c.files["src/go_closed_calendar.rs"] = []byte(closedUTCCalendarRuntime)
	c.files["go2rust-closed-utc-calendar.json"] = []byte(
		"{\"scope\":\"closed by-value valid civil dates with UTC or an immutable fixed offset, instant Equal only\",\"go_source_sha256\":\"" +
			utcCalendarSourceSHA + "\",\"zoneinfo_source_sha256\":\"" + utcCalendarZoneSourceSHA + "\"}\n")
}

const closedUTCCalendarRuntime = `
#[derive(Clone, Copy)]
pub(crate) struct Zone {
    _name: &'static [u8],
    offset: i64,
}

impl Zone {
    pub(crate) fn utc() -> Self {
        Self { _name: b"UTC", offset: 0 }
    }

    pub(crate) fn fixed(name: &'static [u8], offset: i64) -> Self {
        Self { _name: name, offset }
    }
}

#[derive(Clone, Copy)]
pub(crate) struct Stamp {
    instant: i64,
    nanosecond: i64,
}

impl Stamp {
    pub(crate) fn new(wall: i64, nanosecond: i64, zone: Zone) -> Self {
        Self { instant: wall - zone.offset, nanosecond }
    }

    pub(crate) fn equal(self, other: Self) -> bool {
        self.instant == other.instant && self.nanosecond == other.nanosecond
    }
}
`
