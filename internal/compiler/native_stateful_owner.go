package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const statefulOwnerFeature = "closed stateful owner with two private request/reply rendezvous lanes"

//go:embed runtime/native_stateful_owner.rs
var nativeStatefulOwnerRuntime []byte

type statefulOwnerRecord struct {
	decl              *ast.TypeSpec
	typ               *types.Named
	key, value, reply *types.Var
}

type statefulOwnerWorker struct {
	read, valueFirst                     bool
	workers, keyLimit, valueLimit, pause int64
	counter                              *types.Var
}

func statefulChannel(t, elem types.Type) bool {
	ch, ok := types.Unalias(t).(*types.Chan)
	return ok && ch.Dir() == types.SendRecv && types.Identical(ch.Elem(), elem)
}

func statefulRecord(p *Package, spec *ast.TypeSpec) *statefulOwnerRecord {
	if spec.Name.Name == "_" || spec.Name.IsExported() || spec.Assign.IsValid() || spec.TypeParams != nil {
		return nil
	}
	obj, ok := p.Info.Defs[spec.Name].(*types.TypeName)
	if !ok || obj.IsAlias() || obj.Pkg() != p.Type || p.Type.Scope().Lookup(obj.Name()) != obj {
		return nil
	}
	typ, ok := obj.Type().(*types.Named)
	if !ok {
		return nil
	}
	st, ok := typ.Underlying().(*types.Struct)
	if !ok || (st.NumFields() != 2 && st.NumFields() != 3) {
		return nil
	}
	r := &statefulOwnerRecord{decl: spec, typ: typ}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Embedded() || f.Name() == "_" || st.Tag(i) != "" {
			return nil
		}
		if i == 0 || st.NumFields() == 3 && i == 1 {
			if !types.Identical(f.Type(), types.Typ[types.Int]) {
				return nil
			}
			if i == 0 {
				r.key = f
			} else {
				r.value = f
			}
		} else {
			kind := types.Int
			if r.value != nil {
				kind = types.Bool
			}
			if !statefulChannel(f.Type(), types.Typ[kind]) {
				return nil
			}
			r.reply = f
		}
	}
	return r
}

func statefulAssignment(p *Package, s ast.Stmt) (*types.Var, ast.Expr) {
	a, ok := s.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	return workerDef(p, a.Lhs[0]), a.Rhs[0]
}

func statefulMake(p *Package, x ast.Expr, t types.Type, channel bool) bool {
	if x == nil {
		return false
	}
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || workerUse(p, n.Fun) != types.Universe.Lookup("make") ||
		len(n.Args) < 1 || len(n.Args) > 2 || !p.Info.Types[n.Args[0]].IsType() ||
		!types.Identical(p.Info.TypeOf(n.Args[0]), t) {
		return false
	}
	if len(n.Args) == 1 {
		return true
	}
	i, ok := workerConstInt(p, n.Args[1])
	return channel && ok && i == 0
}

func statefulReceive(x ast.Expr) ast.Expr {
	n, ok := ast.Unparen(x).(*ast.UnaryExpr)
	if !ok || n.Op != token.ARROW {
		return nil
	}
	return n.X
}

func statefulField(p *Package, x ast.Expr, owner, field *types.Var) bool {
	s, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || workerUse(p, s.X) != owner {
		return false
	}
	sel := p.Info.Selections[s]
	return sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 && sel.Obj() == field
}

func statefulInMap(p *Package, x ast.Expr, state, request, key *types.Var) bool {
	i, ok := ast.Unparen(x).(*ast.IndexExpr)
	return ok && workerUse(p, i.X) == state && statefulField(p, i.Index, request, key)
}

func statefulGo(s ast.Stmt) []ast.Stmt {
	g, ok := s.(*ast.GoStmt)
	if !ok || g.Call.Ellipsis.IsValid() || len(g.Call.Args) != 0 {
		return nil
	}
	f, ok := ast.Unparen(g.Call.Fun).(*ast.FuncLit)
	if !ok || f.Type.TypeParams != nil || f.Type.Params.NumFields() != 0 || f.Type.Results.NumFields() != 0 {
		return nil
	}
	return f.Body.List
}

func statefulForever(s ast.Stmt) []ast.Stmt {
	l, ok := s.(*ast.ForStmt)
	if !ok || l.Init != nil || l.Cond != nil || l.Post != nil {
		return nil
	}
	return l.Body.List
}

func statefulOwnerLoop(p *Package, s ast.Stmt, lanes map[*types.Var]*statefulOwnerRecord) bool {
	body := statefulGo(s)
	if len(body) != 2 {
		return false
	}
	d, ok := body[0].(*ast.DeclStmt)
	if !ok {
		return false
	}
	g, ok := d.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return false
	}
	v, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(v.Names) != 1 || len(v.Values) != 1 {
		return false
	}
	state := workerDef(p, v.Names[0])
	mapType := types.NewMap(types.Typ[types.Int], types.Typ[types.Int])
	if state == nil || !types.Identical(state.Type(), mapType) || !statefulMake(p, v.Values[0], mapType, false) {
		return false
	}
	steps := statefulForever(body[1])
	if len(steps) != 1 {
		return false
	}
	selectStmt, ok := steps[0].(*ast.SelectStmt)
	if !ok || len(selectStmt.Body.List) != 2 {
		return false
	}
	seen := map[*types.Var]bool{}
	for _, m := range selectStmt.Body.List {
		a := m.(*ast.CommClause)
		req, rhs := statefulAssignment(p, a.Comm)
		if req == nil {
			return false
		}
		lane, _ := workerUse(p, statefulReceive(rhs)).(*types.Var)
		rec := lanes[lane]
		if rec == nil || seen[lane] || !types.Identical(req.Type(), rec.typ) {
			return false
		}
		seen[lane] = true
		switch {
		case rec.value == nil && len(a.Body) == 1:
			reply, ok := a.Body[0].(*ast.SendStmt)
			if !ok || !statefulField(p, reply.Chan, req, rec.reply) || !statefulInMap(p, reply.Value, state, req, rec.key) {
				return false
			}
		case rec.value != nil && len(a.Body) == 2:
			put, ok := a.Body[0].(*ast.AssignStmt)
			if !ok || put.Tok != token.ASSIGN || len(put.Lhs) != 1 || len(put.Rhs) != 1 ||
				!statefulInMap(p, put.Lhs[0], state, req, rec.key) || !statefulField(p, put.Rhs[0], req, rec.value) {
				return false
			}
			reply, ok := a.Body[1].(*ast.SendStmt)
			if !ok || !statefulField(p, reply.Chan, req, rec.reply) || workerUse(p, reply.Value) != types.Universe.Lookup("true") {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func statefulSleep(c *Compiler, p *Package, s ast.Stmt, min, max int64) (int64, bool) {
	n := workerStmtCall(s)
	if !workerStockCall(c, p, n, "time", "Sleep") || len(n.Args) != 1 {
		return 0, false
	}
	v, ok := workerConstInt(p, n.Args[0])
	return v, ok && v >= min && v <= max
}

func statefulRandomLimit(c *Compiler, p *Package, x ast.Expr) (int64, bool) {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !workerStockCall(c, p, n, "math/rand", "Intn") || len(n.Args) != 1 {
		return 0, false
	}
	f := c.standardImportedFunc(p, n)
	if !exactRandomSignature(f, f.Pkg(), nil, types.Typ[types.Int], types.Typ[types.Int]) {
		return 0, false
	}
	v, ok := workerConstInt(p, n.Args[0])
	return v, ok && v > 0 && v <= 4096
}

func statefulProducer(c *Compiler, p *Package, s ast.Stmt, lanes map[*types.Var]*statefulOwnerRecord, counters [2]*types.Var) (statefulOwnerWorker, bool) {
	var w statefulOwnerWorker
	count, body := atomLoop(p, s, 128)
	if count == 0 || body == nil || len(body.List) != 1 {
		return w, false
	}
	thread := statefulGo(body.List[0])
	if len(thread) != 1 {
		return w, false
	}
	steps := statefulForever(thread[0])
	if len(steps) != 5 {
		return w, false
	}
	req, rhs := statefulAssignment(p, steps[0])
	send, ok := steps[1].(*ast.SendStmt)
	if req == nil || !ok || workerUse(p, send.Value) != req {
		return w, false
	}
	lane, _ := workerUse(p, send.Chan).(*types.Var)
	rec := lanes[lane]
	if rec == nil || !types.Identical(req.Type(), rec.typ) {
		return w, false
	}
	lit, ok := ast.Unparen(rhs).(*ast.CompositeLit)
	if !ok || lit.Type == nil || !types.Identical(p.Info.TypeOf(lit), rec.typ) {
		return w, false
	}
	want := 3
	if rec.value == nil {
		want = 2
	}
	if len(lit.Elts) != want {
		return w, false
	}
	seen := map[*types.Var]bool{}
	for _, item := range lit.Elts {
		pair, ok := item.(*ast.KeyValueExpr)
		if !ok {
			return w, false
		}
		field, _ := workerUse(p, pair.Key).(*types.Var)
		if field == nil || seen[field] {
			return w, false
		}
		seen[field] = true
		switch field {
		case rec.key:
			if w.keyLimit, ok = statefulRandomLimit(c, p, pair.Value); !ok {
				return w, false
			}
		case rec.value:
			w.valueFirst = !seen[rec.key]
			if w.valueLimit, ok = statefulRandomLimit(c, p, pair.Value); !ok {
				return w, false
			}
		case rec.reply:
			if !statefulMake(p, pair.Value, rec.reply.Type(), true) {
				return w, false
			}
		default:
			return w, false
		}
	}
	take, ok := steps[2].(*ast.ExprStmt)
	if !ok || !statefulField(p, statefulReceive(take.X), req, rec.reply) {
		return w, false
	}
	add := workerStmtCall(steps[3])
	for _, counter := range counters {
		if atomMethod(p, add, counter, "Add", 1) {
			w.counter = counter
		}
	}
	if w.counter == nil {
		return w, false
	}
	if n, ok := workerConstInt(p, add.Args[0]); !ok || n != 1 {
		return w, false
	}
	w.pause, ok = statefulSleep(c, p, steps[4], 100_000, 2_000_000_000)
	w.read, w.workers = rec.value == nil, int64(count)
	return w, ok
}

func (c *Compiler) statefulCommand(p *Package, main *ast.FuncDecl, records []*statefulOwnerRecord) string {
	st := main.Body.List
	if len(st) != 10 {
		return ""
	}
	counters := [2]*types.Var{atomVar(p, st[0], "sync/atomic", "Uint64"), atomVar(p, st[1], "sync/atomic", "Uint64")}
	if counters[0] == nil || counters[1] == nil || counters[0] == counters[1] {
		return ""
	}
	lanes := map[*types.Var]*statefulOwnerRecord{}
	used := map[*statefulOwnerRecord]bool{}
	for _, step := range st[2:4] {
		ch, rhs := statefulAssignment(p, step)
		if ch == nil || !statefulMake(p, rhs, ch.Type(), true) {
			return ""
		}
		found := false
		for _, r := range records {
			if !used[r] && statefulChannel(ch.Type(), r.typ) {
				used[r], found = true, true
				lanes[ch] = r
			}
		}
		if !found {
			return ""
		}
	}
	if len(lanes) != 2 || !statefulOwnerLoop(p, st[4], lanes) {
		return ""
	}
	a, ok := statefulProducer(c, p, st[5], lanes, counters)
	b, ok2 := statefulProducer(c, p, st[6], lanes, counters)
	if !ok || !ok2 || a.read == b.read || a.counter == b.counter || a.workers+b.workers > 128 {
		return ""
	}
	delay, ok := statefulSleep(c, p, st[7], 1_000_000, 2_000_000_000)
	if !ok {
		return ""
	}
	var code strings.Builder
	code.WriteString("pub fn g_main() {\nuse crate::go_stateful_owner::Command;\nlet command = Command::start();\n")
	for _, w := range []statefulOwnerWorker{a, b} {
		if w.read {
			fmt.Fprintf(&code, "command.start_readers(%d, %d, %d);\n", w.workers, w.keyLimit, w.pause)
		} else {
			fmt.Fprintf(&code, "command.start_writers(%d, %d, %d, %d, %t);\n", w.workers, w.keyLimit, w.valueLimit, w.pause, w.valueFirst)
		}
	}
	fmt.Fprintf(&code, "std::thread::sleep(std::time::Duration::from_nanos(%d));\n", delay)
	printed := map[*types.Var]bool{}
	for _, step := range st[8:] {
		call := workerStmtCall(step)
		if !workerStockCall(c, p, call, "fmt", "Println") || len(call.Args) != 2 {
			return ""
		}
		label, ok := workerConstString(p, call.Args[0])
		load, ok2 := ast.Unparen(call.Args[1]).(*ast.CallExpr)
		if !ok || len(label) > 128 || !ok2 {
			return ""
		}
		found := false
		for _, w := range []statefulOwnerWorker{a, b} {
			if !printed[w.counter] && atomMethod(p, load, w.counter, "Load", 0) {
				found, printed[w.counter] = true, true
				fmt.Fprintf(&code, "command.print_count(%s, %t);\n", rustByteLiteral(label), w.read)
			}
		}
		if !found {
			return ""
		}
	}
	code.WriteString("}\n")
	return code.String()
}

func (c *Compiler) collectNativeStatefulOwner() {
	if c.timedWorker != nil || len(c.pkgs) != 1 || !c.stockWorkerTime || !c.stockAtomic ||
		!c.standardFmtErrors || !c.standardLegacyRand {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		phys := c.fs.File(file.Pos())
		if phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
			return
		}
		for _, g := range file.Comments {
			for _, comment := range g.List {
				if strings.HasPrefix(comment.Text, "//go:") {
					return
				}
			}
		}
		var main *ast.FuncDecl
		var records []*statefulOwnerRecord
		imports := map[*ast.ImportSpec]bool{}
		paths := map[string]bool{}
		for _, d := range file.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				for _, item := range n.Specs {
					switch spec := item.(type) {
					case *ast.TypeSpec:
						r := statefulRecord(p, spec)
						if r == nil || len(records) == 2 {
							return
						}
						records = append(records, r)
					case *ast.ImportSpec:
						im := testImportObject(p, spec)
						if im == nil || im.Name() == "_" || im.Name() == "." {
							return
						}
						path := im.Imported().Path()
						if paths[path] || c.pkgs[path] != nil {
							return
						}
						switch path {
						case "fmt", "math/rand", "sync/atomic", "time":
							paths[path], imports[spec] = true, true
						default:
							return
						}
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if main != nil || n.Name.Name != "main" || n.Recv != nil || n.Type.TypeParams != nil || n.Body == nil {
					return
				}
				main = n
			default:
				return
			}
		}
		if main == nil || len(imports) != 4 || len(records) != 2 || (records[0].value == nil) == (records[1].value == nil) {
			return
		}
		code := c.statefulCommand(p, main, records)
		if code == "" {
			return
		}
		c.workerStockProfile(main, statefulOwnerFeature+" requires stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG")
		c.recordNativeStatefulOwner()
		c.timedWorker = &timedWorkerPlan{main: main, code: code, imports: imports}
		c.nativeStatefulTypes = map[*ast.TypeSpec]bool{records[0].decl: true, records[1].decl: true}
	}
}

func (c *Compiler) recordNativeStatefulOwner() {
	rawRoot, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSpace(string(rawRoot))
	if err != nil || !filepath.IsAbs(root) {
		fail("stateful-owner-profile", "cannot locate stock Go root")
	}
	pins := map[string]string{
		"fmt/print.go":        "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"math/rand/rand.go":   "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39",
		"sync/atomic/type.go": "448abbf2d0dfe655fc8d096d2aed2fa37e43b10558c2132f1d0b17c8e4de69b9",
		"time/sleep.go":       "9ee80a355252f5b71e9066175eea7a7c67e75724a483ab45258d6e5b5f023507",
	}
	for _, path := range []string{"fmt/print.go", "math/rand/rand.go", "sync/atomic/type.go", "time/sleep.go"} {
		data, err := os.ReadFile(filepath.Join(root, "src", path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != pins[path] {
			fail("stateful-owner-profile", "toolchain source differs: "+path)
		}
	}
	data, _ := json.MarshalIndent(struct {
		Profile     string            `json:"profile"`
		Random      string            `json:"random_projection"`
		Termination string            `json:"termination"`
		Pins        map[string]string `json:"go_source_sha256"`
	}{statefulOwnerFeature, "private bounded values; native entropy-seeded sampling, not the Go global stream", "main returns after two loads/prints without joining or draining", pins}, "", "  ")
	c.files["go2rust-stateful-owner-profile.json"] = append(data, '\n')
}
