package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const regularDirectoryFeature = "closed native owned directories"

type ownedDirectoryLowerer struct {
	*regularReadLowerer
	entries              map[string]bool // true for created dirs; false for created files
	cwd, top             string
	entryType            types.Type
	visitor              *types.Func
	walkLabel, listLabel string // source labels prepended to each row
}

func directoryParts(path string) ([]string, bool) {
	if path == "" || len(path) > 1024 || strings.ContainsRune(path, 0) {
		return nil, false
	}
	parts := strings.Split(path, "/")
	if len(parts) > 8 {
		return nil, false
	}
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || len(p) > 128 {
			return nil, false
		}
	}
	return parts, true
}

func directoryJoin(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "/" + name
}

func (d *ownedDirectoryLowerer) localPath(x ast.Expr, dot bool) (raw, full string, ok bool) {
	raw, ok = regularReadLiteral(d.p, x)
	if !ok {
		return "", "", false
	}
	if raw == "." && dot {
		return raw, d.cwd, d.cwd != ""
	}
	if _, ok := directoryParts(raw); !ok {
		return "", "", false
	}
	return raw, directoryJoin(d.cwd, raw), true
}

func (d *ownedDirectoryLowerer) beneath(raw string) (string, bool) {
	key := directoryJoin(d.cwd, raw)
	return key, strings.HasPrefix(key, d.top+"/")
}

func (d *ownedDirectoryLowerer) file(out *strings.Builder, raw, data string, mode int64) bool {
	parts, ok := directoryParts(raw)
	if !ok || mode < 0 || mode > 0777 {
		return false
	}
	key, inside := d.beneath(raw)
	parent := d.cwd
	for i, part := range parts {
		if part == d.top { // initial root component is allowed only at cwd root
			if i != 0 || d.cwd != "" {
				return false
			}
		}
		if i < len(parts)-1 {
			parent = directoryJoin(parent, part)
		}
	}
	_, existed := d.entries[key]
	if !inside || !d.entries[parent] || existed || len(d.entries) >= 64 || strings.Count(key, "/") >= 8 {
		return false
	}
	d.entries[key] = false
	fmt.Fprintf(out, "_g_dirs.write_file(%s, %s, %d)?;\n", rustByteLiteral(raw), rustByteLiteral(data), mode)
	return true
}

func (d *ownedDirectoryLowerer) mkdir(out *strings.Builder, raw string, mode int64, all bool) bool {
	parts, ok := directoryParts(raw)
	if !ok || mode < 0 || mode > 0777 {
		return false
	}
	if _, ok := d.beneath(raw); !ok {
		return false
	}
	key := d.cwd
	for i, part := range parts {
		if part == d.top && (i != 0 || d.cwd != "") {
			return false
		}
		key = directoryJoin(key, part)
		dir, exists := d.entries[key]
		if exists && !dir {
			return false
		}
		last := i == len(parts)-1
		if !all && (last && exists || !last && !exists) {
			return false
		}
		if !exists {
			if len(d.entries) == 64 || strings.Count(key, "/") >= 8 {
				return false
			}
			d.entries[key] = true
		}
	}
	fmt.Fprintf(out, "_g_dirs.mkdir(%s, %d, %t)?;\n", rustByteLiteral(raw), mode, all)
	return true
}

func (d *ownedDirectoryLowerer) move(out *strings.Builder, arg ast.Expr) bool {
	raw, ok := regularReadLiteral(d.p, arg)
	if !ok || raw == "" {
		return false
	}
	if raw == ".." || strings.HasPrefix(raw, "../") {
		base := d.cwd
		for _, step := range strings.Split(raw, "/") {
			if step != ".." || base == "" {
				return false
			}
			if cut := strings.LastIndexByte(base, '/'); cut >= 0 {
				base = base[:cut]
			} else {
				base = ""
			}
		}
		d.cwd = base
	} else {
		_, abs, ok := d.localPath(arg, false)
		if !ok || !d.entries[abs] {
			return false
		}
		d.cwd = abs
	}
	fmt.Fprintf(out, "_g_dirs.chdir(%s)?;\n", rustByteLiteral(raw))
	return true
}

func (d *ownedDirectoryLowerer) checked(s ast.Stmt) *ast.CallExpr {
	call := workerStmtCall(s)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || workerUse(d.p, call.Fun) != d.check {
		return nil
	}
	return regularReadCall(call.Args[0])
}

func (d *ownedDirectoryLowerer) output(n *ast.CallExpr) (string, bool) {
	if !d.stock(n, "fmt", "Println") || !plainPrintlnIdentity(d.c.standardImportedFunc(d.p, n)) || len(n.Args) != 1 {
		return "", false
	}
	return regularReadLiteral(d.p, n.Args[0])
}

func (d *ownedDirectoryLowerer) printRow(n *ast.CallExpr, on *types.Var, field string, label *string, path *types.Var) bool {
	if !d.stock(n, "fmt", "Println") || !plainPrintlnIdentity(d.c.standardImportedFunc(d.p, n)) || len(n.Args) != 3 {
		return false
	}
	prefix, ok := regularReadLiteral(d.p, n.Args[0])
	if !ok || !d.entryMethod(n.Args[2], on, "IsDir", types.Typ[types.Bool]) {
		return false
	}
	if path != nil {
		if workerUse(d.p, n.Args[1]) != path {
			return false
		}
	} else if !d.entryMethod(n.Args[1], on, field, types.Typ[types.String]) {
		return false
	}
	*label = prefix
	return true
}

func (d *ownedDirectoryLowerer) entryMethod(x ast.Expr, on *types.Var, method string, result types.Type) bool {
	n := regularReadCall(x)
	if n == nil || len(n.Args) != 0 {
		return false
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s == nil || d.object(s.X, false) != on {
		return false
	}
	m := d.p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !types.Identical(m.Recv(), d.entryType) {
		return false
	}
	f, _ := m.Obj().(*types.Func)
	if f == nil || f.Pkg() != d.pkgs["io/fs"] || f.Name() != method {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), result)
}

func (d *ownedDirectoryLowerer) walkHelper(decl *ast.FuncDecl) bool {
	f, _ := d.p.Info.Defs[decl.Name].(*types.Func)
	if f == nil || decl.Recv != nil || decl.Body == nil || decl.Name.IsExported() || len(decl.Body.List) != 3 {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), d.entryType) ||
		!types.Identical(sig.Params().At(2).Type(), regularReadErrorType()) ||
		!types.Identical(sig.Results().At(0).Type(), regularReadErrorType()) {
		return false
	}
	path, entry, cause := sig.Params().At(0), sig.Params().At(1), sig.Params().At(2)
	guard, _ := decl.Body.List[0].(*ast.IfStmt)
	if guard == nil || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return false
	}
	cmp, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	ret, _ := guard.Body.List[0].(*ast.ReturnStmt)
	end, _ := decl.Body.List[2].(*ast.ReturnStmt)
	if cmp == nil || cmp.Op != token.NEQ ||
		!(workerUse(d.p, cmp.X) == cause && d.builtin(cmp.Y, "nil") ||
			workerUse(d.p, cmp.Y) == cause && d.builtin(cmp.X, "nil")) ||
		ret == nil || len(ret.Results) != 1 || workerUse(d.p, ret.Results[0]) != cause ||
		end == nil || len(end.Results) != 1 || !d.builtin(end.Results[0], "nil") ||
		!d.printRow(workerStmtCall(decl.Body.List[1]), entry, "", &d.walkLabel, path) {
		return false
	}
	d.visitor = f
	return true
}

func (d *ownedDirectoryLowerer) rangeList(s ast.Stmt, entries *types.Var) bool {
	r, _ := s.(*ast.RangeStmt)
	if r == nil || r.Tok != token.DEFINE || r.Key == nil || r.Value == nil || workerUse(d.p, r.X) != entries ||
		len(r.Body.List) != 1 {
		return false
	}
	k, _ := r.Key.(*ast.Ident)
	entry := d.object(r.Value, true)
	return k != nil && k.Name == "_" && entry != nil && types.Identical(entry.Type(), d.entryType) &&
		d.printRow(workerStmtCall(r.Body.List[0]), entry, "Name", &d.listLabel, nil)
}

func (d *ownedDirectoryLowerer) fileHelper(s ast.Stmt) (*types.Var, string, int64) {
	owner, rhs := ownedDirectoryBinding(d.regularReadLowerer, s)
	lit, _ := ast.Unparen(rhs).(*ast.FuncLit)
	if owner == nil || lit == nil || lit.Type.Params.NumFields() != 1 || lit.Type.Results.NumFields() != 0 || len(lit.Body.List) != 2 {
		return nil, "", 0
	}
	sig, _ := d.p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || !types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) {
		return nil, "", 0
	}
	data, expr := ownedDirectoryBinding(d.regularReadLowerer, lit.Body.List[0])
	if data == nil {
		return nil, "", 0
	}
	w := regularWriteLowerer{regularReadLowerer: *d.regularReadLowerer}
	bytes, ok := w.byteLiteral(expr)
	call := d.checked(lit.Body.List[1])
	if !ok || !d.stock(call, "os", "WriteFile") || len(call.Args) != 3 ||
		workerUse(d.p, call.Args[0]) != sig.Params().At(0) || workerUse(d.p, call.Args[1]) != data {
		return nil, "", 0
	}
	mode, ok := regularReadInteger(d.p, call.Args[2])
	if !ok || mode < 0 || mode > 0777 {
		return nil, "", 0
	}
	return owner, bytes, mode
}

func ownedDirectoryBinding(l *regularReadLowerer, s ast.Stmt) (*types.Var, ast.Expr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Rhs) != 1 || len(a.Lhs) != 1 {
		return nil, nil
	}
	v := l.object(a.Lhs[0], true)
	if v == nil || v.Name() == "_" {
		return nil, nil
	}
	return v, a.Rhs[0]
}

func (base *regularReadLowerer) directoriesBody(main *ast.FuncDecl, helpers []*ast.FuncDecl) (string, *ast.FuncDecl, *ast.FuncDecl, bool) {
	l := *base
	if len(helpers) != 2 || len(l.pkgs) != 4 || l.pkgs["os"] == nil || l.pkgs["fmt"] == nil ||
		l.pkgs["path/filepath"] == nil || l.pkgs["io/fs"] == nil {
		return "", nil, nil, false
	}
	entry, _ := l.pkgs["io/fs"].Scope().Lookup("DirEntry").(*types.TypeName)
	if entry == nil || entry.IsAlias() {
		return "", nil, nil, false
	}
	var check, visit *ast.FuncDecl
	for _, h := range helpers {
		if sig := l.checkHelper(h); sig != nil && check == nil {
			l.check, check = sig, h
		} else if visit == nil {
			visit = h
		} else {
			return "", nil, nil, false
		}
	}
	if check == nil || visit == nil {
		return "", nil, nil, false
	}
	d := &ownedDirectoryLowerer{regularReadLowerer: &l, entries: map[string]bool{"": true}, entryType: entry.Type()}
	st := main.Body.List
	if len(st) < 6 || !d.walkHelper(visit) {
		return "", nil, nil, false
	}
	first, expr := ownedDirectoryBinding(&l, st[0])
	start := regularReadCall(expr)
	deferStmt, _ := st[2].(*ast.DeferStmt)
	if !l.confirms(st[1], first) || !l.stock(start, "os", "Mkdir") || len(start.Args) != 2 ||
		deferStmt == nil || !l.stock(deferStmt.Call, "os", "RemoveAll") || len(deferStmt.Call.Args) != 1 {
		return "", nil, nil, false
	}
	top, ok := regularReadLiteral(l.p, start.Args[0])
	parts, simple := directoryParts(top)
	deferred, ok2 := regularReadLiteral(l.p, deferStmt.Call.Args[0])
	mode, ok3 := regularReadInteger(l.p, start.Args[1])
	if !ok || !simple || len(parts) != 1 || !ok2 || deferred != top || !ok3 || mode < 0 || mode > 0777 {
		return "", nil, nil, false
	}
	d.top, d.entries[top] = top, true
	fileHelper, payload, fileMode := d.fileHelper(st[3])
	if fileHelper == nil {
		return "", nil, nil, false
	}
	var out strings.Builder
	out.WriteString("use crate::go_regular_read::{DirectoryScope, DirectoryFailure};\nlet mut _g_dirs = DirectoryScope::fresh();\nlet _g_result = (|| -> Result<(),DirectoryFailure> {\n")
	fmt.Fprintf(&out, "_g_dirs.mkdir(%s, %d, false)?;\n_g_dirs.defer_removal(%s);\n", rustByteLiteral(top), mode, rustByteLiteral(top))
	var pending *types.Var
	seen := map[*types.Var]bool{}
	lists, walks, files := 0, 0, 0
	for i := 4; i < len(st); i++ {
		switch n := st[i].(type) {
		case *ast.ExprStmt:
			call := regularReadCall(n.X)
			if line, ok := d.output(call); ok {
				fmt.Fprintf(&out, "_g_dirs.print(%s);\n", rustByteLiteral(line))
				continue
			}
			if pending != nil || call == nil {
				return "", nil, nil, false
			}
			switch {
			case workerUse(l.p, call.Fun) == fileHelper && len(call.Args) == 1:
				raw, ok := regularReadLiteral(l.p, call.Args[0])
				if !ok || !d.file(&out, raw, payload, fileMode) {
					return "", nil, nil, false
				}
			default:
				write := d.checked(n)
				if !l.stock(write, "os", "WriteFile") || len(write.Args) != 3 {
					return "", nil, nil, false
				}
				raw, ok := regularReadLiteral(l.p, write.Args[0])
				w := regularWriteLowerer{regularReadLowerer: l}
				data, ok2 := w.byteLiteral(write.Args[1])
				mode, ok3 := regularReadInteger(l.p, write.Args[2])
				if !ok || !ok2 || !ok3 || !d.file(&out, raw, data, mode) {
					return "", nil, nil, false
				}
			}
			files++
		case *ast.RangeStmt:
			if pending == nil || !d.rangeList(n, pending) {
				return "", nil, nil, false
			}
			fmt.Fprintf(&out, "_g_dirs.print_list(&_g_list, %s);\n", rustByteLiteral(d.listLabel))
			pending = nil
			lists++
		case *ast.AssignStmt:
			if pending != nil || i+1 >= len(st) || len(n.Rhs) != 1 || len(n.Lhs) < 1 || len(n.Lhs) > 2 ||
				(n.Tok != token.DEFINE && n.Tok != token.ASSIGN) {
				return "", nil, nil, false
			}
			call := regularReadCall(n.Rhs[0])
			w := regularWriteLowerer{regularReadLowerer: l}
			if !w.pairError(n, st[i+1], len(n.Lhs)-1) {
				return "", nil, nil, false
			}
			i++
			switch {
			case l.stock(call, "os", "ReadDir") && len(n.Lhs) == 2 && len(call.Args) == 1:
				v := l.object(n.Lhs[0], n.Tok == token.DEFINE)
				if v == nil || v.Name() == "_" || !types.Identical(v.Type(), types.NewSlice(d.entryType)) || n.Tok == token.ASSIGN && !seen[v] {
					return "", nil, nil, false
				}
				raw, k, ok := d.localPath(call.Args[0], true)
				if !ok || !d.entries[k] {
					return "", nil, nil, false
				}
				pending, seen[v] = v, true
				fmt.Fprintf(&out, "let _g_list = _g_dirs.read_dir(%s)?;\n", rustByteLiteral(raw))
			case len(n.Lhs) == 1 && (l.stock(call, "os", "MkdirAll") || l.stock(call, "os", "Mkdir")) && len(call.Args) == 2:
				raw, ok := regularReadLiteral(l.p, call.Args[0])
				mode, ok2 := regularReadInteger(l.p, call.Args[1])
				if !ok || !ok2 || !d.mkdir(&out, raw, mode, l.stock(call, "os", "MkdirAll")) {
					return "", nil, nil, false
				}
			case len(n.Lhs) == 1 && l.stock(call, "os", "Chdir") && len(call.Args) == 1:
				if !d.move(&out, call.Args[0]) {
					return "", nil, nil, false
				}
			case len(n.Lhs) == 1 && l.stock(call, "path/filepath", "WalkDir") && len(call.Args) == 2:
				raw, k, ok := d.localPath(call.Args[0], false)
				if d.cwd != "" || !ok || !d.entries[k] || workerUse(l.p, call.Args[1]) != d.visitor {
					return "", nil, nil, false
				}
				fmt.Fprintf(&out, "_g_dirs.walk_dir(%s, %s)?;\n", rustByteLiteral(raw), rustByteLiteral(d.walkLabel))
				walks++
			default:
				return "", nil, nil, false
			}
		default:
			return "", nil, nil, false
		}
	}
	if pending != nil || d.cwd != "" || lists == 0 || walks == 0 || files == 0 {
		return "", nil, nil, false
	}
	out.WriteString("Ok(())\n})();\n_g_dirs.finish(_g_result);\n")
	return out.String(), check, visit, true
}
