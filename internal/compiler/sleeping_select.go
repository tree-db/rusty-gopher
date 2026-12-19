package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type sleepingSelectProducer struct {
	delay int64
	value string
}

// A sole consumer receives one tagged rendezvous from each private
// unbuffered input. The channels have no other observations or activity.
// The tag retains source arm identity, and neither the receive order
// nor stdout is predetermined by the translator.
func (c *Compiler) collectSleepingSelect() {
	if c.timedWorker != nil || len(c.pkgs) != 1 || !c.standardFmtErrors || !c.stockWorkerTime {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		file := p.Files[0]
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return
		}
		for _, g := range file.Comments {
			for _, co := range g.List {
				if strings.HasPrefix(co.Text, "//go:") {
					return
				}
			}
		}
		imports := map[*ast.ImportSpec]bool{}
		var main *ast.FuncDecl
		for _, d := range file.Decls {
			switch n := d.(type) {
			case *ast.GenDecl:
				if n.Tok != token.IMPORT {
					return
				}
				for _, s := range n.Specs {
					im := s.(*ast.ImportSpec)
					path, err := strconv.Unquote(im.Path.Value)
					if err != nil || im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
						return
					}
					switch path {
					case "fmt":
					case "time":
						imports[im] = true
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
		if main == nil || len(main.Body.List) < 5 {
			return
		}
		st := main.Body.List
		alloc := map[*types.Var]int{}
		var producers []sleepingSelectProducer
		i := 0
		for ; i < len(st); i++ {
			d, ok := st[i].(*ast.AssignStmt)
			if !ok {
				break
			}
			if d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
				return
			}
			v := workerDef(p, d.Lhs[0])
			if v == nil {
				return
			}
			q := boundedChannelType(v.Type())
			if q == nil || q.Dir() != types.SendRecv || !types.Identical(q.Elem(), types.Typ[types.String]) {
				return
			}
			mk, ok := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
			if !ok || len(mk.Args) < 1 || len(mk.Args) > 2 || workerUse(p, mk.Fun) != types.Universe.Lookup("make") {
				return
			}
			if len(mk.Args) == 2 {
				n, ok := workerConstInt(p, mk.Args[1])
				if !ok || n != 0 {
					return
				}
			}
			alloc[v] = i
			producers = append(producers, sleepingSelectProducer{})
		}
		n := len(producers)
		if n < 2 || n > 4 || len(st) != 2*n+1 {
			return
		}
		for j := i; j < i+n; j++ {
			g, ok := st[j].(*ast.GoStmt)
			if !ok || len(g.Call.Args) != 0 || g.Call.Ellipsis.IsValid() {
				return
			}
			w, ok := ast.Unparen(g.Call.Fun).(*ast.FuncLit)
			if !ok || w.Type.Params.NumFields() != 0 || w.Type.Results.NumFields() != 0 || len(w.Body.List) != 2 {
				return
			}
			sleep := workerStmtCall(w.Body.List[0])
			if !workerStockCall(c, p, sleep, "time", "Sleep") || len(sleep.Args) != 1 {
				return
			}
			delay, ok := workerConstInt(p, sleep.Args[0])
			if !ok || delay <= 0 || delay > 2_000_000_000 {
				return
			}
			send, ok := w.Body.List[1].(*ast.SendStmt)
			if !ok {
				return
			}
			v, ok := workerUse(p, send.Chan).(*types.Var)
			if !ok {
				return
			}
			slot, found := alloc[v]
			if !found || producers[slot].delay != 0 {
				return
			}
			x, ok := workerConstString(p, send.Value)
			if !ok {
				return
			}
			producers[slot].delay, producers[slot].value = delay, x
		}
		rounds, ok := st[len(st)-1].(*ast.RangeStmt)
		if !ok || rounds.Key != nil || rounds.Value != nil || len(rounds.Body.List) != 1 {
			return
		}
		count, ok := workerConstInt(p, rounds.X)
		if !ok || count != int64(n) {
			return
		}
		sel, ok := rounds.Body.List[0].(*ast.SelectStmt)
		if !ok || len(sel.Body.List) != n {
			return
		}
		selected := map[int]bool{}
		bodies := make([]string, n)
		a := &boundedChannels{e: Emitter{c: c, p: p}}
		for _, s := range sel.Body.List {
			clause := s.(*ast.CommClause)
			receive, ok := clause.Comm.(*ast.AssignStmt)
			if !ok || receive.Tok != token.DEFINE || len(receive.Lhs) != 1 || len(receive.Rhs) != 1 {
				return
			}
			dest := workerDef(p, receive.Lhs[0])
			if dest == nil {
				return
			}
			x, ok := ast.Unparen(receive.Rhs[0]).(*ast.UnaryExpr)
			if !ok || x.Op != token.ARROW {
				return
			}
			v, ok := workerUse(p, x.X).(*types.Var)
			if !ok {
				return
			}
			slot, found := alloc[v]
			if !found || selected[slot] {
				return
			}
			selected[slot] = true
			bodies[slot] = fmt.Sprintf("let %s = crate::go_string::Str::new(&_g_packet);\n%s", boundedChannelVar(dest), a.purePrints(scopeWith(dest), clause.Body))
		}
		var code strings.Builder
		code.WriteString("pub fn g_main() { std::thread::scope(|_g_scope| {\nlet (_g_tx,_g_rx) = std::sync::mpsc::sync_channel::<(usize,Vec<u8>)>(0);\n")
		for id, producer := range producers {
			fmt.Fprintf(&code, "{ let _g_sender=_g_tx.clone(); _g_scope.spawn(move || {std::thread::sleep(std::time::Duration::from_nanos(%du64)); _g_sender.send((%dusize,(%s).to_vec())).expect(\"proved receiver\"); }); }\n", producer.delay, id, rustByteLiteral(producer.value))
		}
		code.WriteString("drop(_g_tx);\n")
		fmt.Fprintf(&code, "for _ in 0..%dusize { let (_g_tag,_g_packet)=_g_rx.recv().expect(\"proved senders\"); match _g_tag {\n", n)
		for id, body := range bodies {
			fmt.Fprintf(&code, "%d => {%s},\n", id, body)
		}
		code.WriteString("_ => unreachable!(),\n} } }); }\n")
		c.usesSleepingSelect = true
		c.timedWorker = &timedWorkerPlan{main: main, code: code.String(), imports: imports}
	}
}
