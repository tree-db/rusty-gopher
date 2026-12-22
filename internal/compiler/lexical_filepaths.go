package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path"
	"strings"
)

const (
	lexicalPathFeature = "Linux lexical filepath"
	lexicalPathProfile = "go1.26.3-linux-amd64-v1"
)

type lexicalPathKind string

const (
	lexJoin lexicalPathKind = "join"
	lexDir  lexicalPathKind = "dir"
	lexAbs  lexicalPathKind = "is_abs"
	lexExt  lexicalPathKind = "ext"
	lexRel  lexicalPathKind = "rel"
	lexTrim lexicalPathKind = "trim_suffix"
)

type lexicalRelGuardProof uint8

const (
	lexicalRelUnproved lexicalRelGuardProof = iota
	lexicalRelConstant
	lexicalRelBothRooted
)

type lexicalPathPlan struct {
	calls          map[*ast.CallExpr]lexicalPathKind
	relGuardPanics map[*ast.CallExpr]lexicalRelGuardProof
	used           map[lexicalPathKind]bool
}

func (c *Compiler) lexicalPathKind(p *Package, call *ast.CallExpr) lexicalPathKind {
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Scope().Lookup(f.Name()) != f {
		return ""
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 {
		return ""
	}
	var kind lexicalPathKind
	switch f.Pkg().Path() {
	case "path/filepath":
		if !c.standardLexicalFilepath {
			return ""
		}
		switch f.Name() {
		case "Join":
			kind = lexJoin
		case "Dir":
			kind = lexDir
		case "IsAbs":
			kind = lexAbs
		case "Ext":
			kind = lexExt
		case "Rel":
			kind = lexRel
		}
	case "strings":
		if c.stockStringByte && f.Name() == "TrimSuffix" {
			kind = lexTrim
		}
	}
	str, boolean := types.Typ[types.String], types.Typ[types.Bool]
	if kind == lexJoin {
		if s.Variadic() && s.Params().Len() == 1 && s.Results().Len() == 1 &&
			types.Identical(s.Params().At(0).Type(), types.NewSlice(str)) && types.Identical(s.Results().At(0).Type(), str) {
			return kind
		}
		return ""
	}
	if kind == "" || s.Variadic() {
		return ""
	}
	np, nr := 1, 1
	if kind == lexRel || kind == lexTrim {
		np = 2
	}
	if kind == lexRel {
		nr = 2
	}
	if s.Params().Len() != np || s.Results().Len() != nr {
		return ""
	}
	for i := 0; i < np; i++ {
		if !types.Identical(s.Params().At(i).Type(), str) {
			return ""
		}
	}
	result := str
	if kind == lexAbs {
		result = boolean
	}
	if !types.Identical(s.Results().At(0).Type(), result) || kind == lexRel && !goError(s.Results().At(1).Type()) {
		return ""
	}
	return kind
}

func (c *Compiler) collectLexicalPaths() {
	plan := &lexicalPathPlan{
		calls:          map[*ast.CallExpr]lexicalPathKind{},
		relGuardPanics: map[*ast.CallExpr]lexicalRelGuardProof{},
		used:           map[lexicalPathKind]bool{},
	}
	var first token.Pos
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if kind := c.lexicalPathKind(p, call); kind != "" {
					plan.calls[call] = kind
					if kind != lexTrim && !first.IsValid() {
						first = call.Pos()
					}
				}
				return true
			})
		}
	}
	if !first.IsValid() {
		return // TrimSuffix is confined to the checked lexical-path graph.
	}
	c.requireLexicalPathProfile(first)
	c.lexicalPaths = plan
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				b, ok := n.(*ast.BlockStmt)
				if !ok {
					return true
				}
				for i := 1; i < len(b.List); i++ {
					if panicCall, proof := plan.proveRelGuard(p, b.List[i-1], b.List[i]); panicCall != nil {
						plan.relGuardPanics[panicCall] = proof
					}
				}
				return true
			})
		}
	}
}

// Rel's cleanup of the constructed relative path is version-sensitive.
// Qualify the same stock toolchain profile as the byte-exact Go oracle;
// operating-system path conventions alone do not prove that behavior.
func (c *Compiler) requireLexicalPathProfile(at token.Pos) {
	want := [][2]string{
		{"GOVERSION", "go1.26.3"}, {"GOOS", "linux"}, {"GOARCH", "amd64"},
		{"GOAMD64", "v1"}, {"GOEXPERIMENT", ""}, {"GOFLAGS", ""},
	}
	args := []string{"env", "-json"}
	for _, v := range want {
		args = append(args, v[0])
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var got map[string]string
	if err != nil || json.Unmarshal(raw, &got) != nil {
		c.bad(at, "unsupported", lexicalPathFeature+" requires profile "+lexicalPathProfile+"; cannot read Go environment")
	}
	for _, v := range want {
		if observed, found := got[v[0]]; !found || observed != v[1] {
			c.bad(at, "unsupported", fmt.Sprintf("%s requires profile %s; want %s=%q, got %q",
				lexicalPathFeature, lexicalPathProfile, v[0], v[1], observed))
		}
	}
}

// Use a semantic criterion independent of the generated Rust adapter: the
// cleaned paths agree in rootedness and after their common prefix the base
// must not require navigating out of an unknown parent directory.
func linuxRelConstantSucceeds(base, target string) bool {
	b, t := path.Clean(base), path.Clean(target)
	if b == t {
		return true
	}
	if strings.HasPrefix(b, "/") != strings.HasPrefix(t, "/") {
		return false
	}
	if b == "." {
		return true
	}
	b, t = strings.TrimPrefix(b, "/"), strings.TrimPrefix(t, "/")
	for b != "" && t != "" {
		bh, bt, _ := strings.Cut(b, "/")
		th, tt, _ := strings.Cut(t, "/")
		if bh != th {
			return bh != ".."
		}
		b, t = bt, tt
	}
	head, _, _ := strings.Cut(b, "/")
	return head != ".."
}

// definitelyRooted describes the exact typed value that reaches Rel, not
// a guess from a variable name or an unqualified selector. The ordinary
// Join and Dir lowerings still evaluate those operands at runtime.
func (q *lexicalPathPlan) definitelyRooted(p *Package, x ast.Expr, budget int) bool {
	if budget == 0 {
		return false
	}
	x = ast.Unparen(x)
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		return strings.HasPrefix(constant.StringVal(v), "/")
	}
	call, ok := x.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return false
	}
	switch q.calls[call] {
	case lexJoin:
		// Linux Join starts with the first non-empty argument. Only
		// proven empty arguments can be skipped when locating the root.
		for _, arg := range call.Args {
			v := p.Info.Types[ast.Unparen(arg)].Value
			if v != nil && v.Kind() == constant.String && constant.StringVal(v) == "" {
				continue
			}
			return q.definitelyRooted(p, arg, budget-1)
		}
	case lexDir:
		return len(call.Args) == 1 && q.definitelyRooted(p, call.Args[0], budget-1)
	}
	return false
}

func (q *lexicalPathPlan) proveRelGuard(p *Package, previous, guard ast.Stmt) (*ast.CallExpr, lexicalRelGuardProof) {
	a, ok := previous.(*ast.AssignStmt)
	if !ok || (a.Tok != token.DEFINE && a.Tok != token.ASSIGN) || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil, lexicalRelUnproved
	}
	rel, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if !ok || q.calls[rel] != lexRel || rel.Ellipsis.IsValid() || len(rel.Args) != 2 {
		return nil, lexicalRelUnproved
	}
	id, ok := ast.Unparen(a.Lhs[1]).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, lexicalRelUnproved
	}
	errVar, _ := p.Info.ObjectOf(id).(*types.Var)
	if errVar == nil || errVar.Parent() == p.Type.Scope() || !goError(errVar.Type()) {
		return nil, lexicalRelUnproved
	}
	matchErr := func(x ast.Expr) bool {
		n, ok := ast.Unparen(x).(*ast.Ident)
		return ok && p.Info.Uses[n] == errVar
	}
	g, ok := guard.(*ast.IfStmt)
	if !ok || g.Init != nil || g.Else != nil || len(g.Body.List) != 1 {
		return nil, lexicalRelUnproved
	}
	cond, ok := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ {
		return nil, lexicalRelUnproved
	}
	e := Emitter{p: p}
	if !(matchErr(cond.X) && e.nilLiteral(cond.Y) || matchErr(cond.Y) && e.nilLiteral(cond.X)) {
		return nil, lexicalRelUnproved
	}
	stmt, ok := g.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil, lexicalRelUnproved
	}
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 || !matchErr(call.Args[0]) {
		return nil, lexicalRelUnproved
	}
	builtin, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || p.Info.Uses[builtin] != types.Universe.Lookup("panic") {
		return nil, lexicalRelUnproved
	}
	b := p.Info.Types[rel.Args[0]].Value
	t := p.Info.Types[rel.Args[1]].Value
	if b != nil && t != nil && b.Kind() == constant.String && t.Kind() == constant.String &&
		linuxRelConstantSucceeds(constant.StringVal(b), constant.StringVal(t)) {
		return call, lexicalRelConstant
	}
	// The pinned Linux Clean retains every absolute root and eliminates
	// leading dot-dot elements. On two such paths, neither stock Rel
	// error can occur, regardless of their actual leaf components.
	if q.definitelyRooted(p, rel.Args[0], 32) && q.definitelyRooted(p, rel.Args[1], 32) {
		return call, lexicalRelBothRooted
	}
	return nil, lexicalRelUnproved
}

func (e Emitter) lexicalPathGuardPanic(call *ast.CallExpr) string {
	if plan := e.c.lexicalPaths; plan != nil {
		switch plan.relGuardPanics[call] {
		case lexicalRelConstant:
			return "unreachable!(\"proved nil error after constant Linux filepath.Rel\")"
		case lexicalRelBothRooted:
			return "unreachable!(\"proved nil error after Linux filepath.Rel of two rooted paths\")"
		}
	}
	return ""
}

func (e Emitter) lexicalPathCall(n *ast.CallExpr) string {
	p := e.c.lexicalPaths
	if p == nil || p.calls[n] == "" {
		return ""
	}
	kind := p.calls[n]
	if n.Ellipsis.IsValid() {
		e.reject(n, lexicalPathFeature+" requires ordinary string arguments, not an ellipsis")
	}
	for _, arg := range n.Args {
		if !goStr(e.p.Info.TypeOf(arg)) {
			e.reject(arg, lexicalPathFeature+" requires ordinary string arguments, not a tuple")
		}
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, lexicalPathFeature+" arguments mix calls with potentially trapping operands")
	}
	p.used[kind] = true
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = e.eval(a, types.Typ[types.String])
	}
	argv := strings.Join(args, ", ")
	if kind == lexJoin {
		argv = "&[" + argv + "]"
	}
	return "crate::go_lexical_paths::" + string(kind) + "(" + argv + ")"
}

func (c *Compiler) emitLexicalPaths(top *strings.Builder) {
	p := c.lexicalPaths
	if p == nil || len(p.used) == 0 {
		return
	}
	errType, errNew := rustError, "Some(std::rc::Rc::new(msg))"
	if c.usesErrorValues() {
		errType, errNew = "crate::go_error::GoError", "crate::go_error::new_text(msg)"
	}
	top.WriteString("mod go_lexical_paths;\n")
	c.files["src/go_lexical_paths.rs"] = []byte(strings.NewReplacer("LEXICAL_ERROR_TYPE", errType, "LEXICAL_NEW_ERROR", errNew).Replace(lexicalPathRuntime))
	ops := []string{}
	for _, op := range []lexicalPathKind{lexJoin, lexDir, lexAbs, lexExt, lexRel, lexTrim} {
		if p.used[op] {
			ops = append(ops, string(op))
		}
	}
	var constantGuards, rootedGuards int
	for _, proof := range p.relGuardPanics {
		switch proof {
		case lexicalRelConstant:
			constantGuards++
		case lexicalRelBothRooted:
			rootedGuards++
		}
	}
	stamp := struct {
		Profile      string   `json:"profile"`
		Behavior     string   `json:"behavior"`
		Ops          []string `json:"operations"`
		Guards       int      `json:"constant_rel_nil_error_guards"`
		RootedGuards int      `json:"rooted_rel_nil_error_guards,omitempty"`
	}{lexicalPathProfile, "byte paths; no filesystem; no reachable panic(error)", ops, constantGuards, rootedGuards}
	raw, err := json.Marshal(stamp)
	if err != nil {
		fail("lexical-filepath-manifest", err.Error())
	}
	c.files["go2rust-lexical-filepath.json"] = append(raw, '\n')
}

const lexicalPathRuntime = `
use crate::go_string::Str;

fn rooted(path: &[u8]) -> bool { path.first() == Some(&b'/') }

fn append_part(out: &mut Vec<u8>, part: &[u8]) {
    if !out.is_empty() && out.as_slice() != b"/" { out.push(b'/'); }
    out.extend_from_slice(part);
}

// Linux paths are byte sequences. No UTF-8 decoding, path-join platform
// overrides, filesystem lookup, or normalization through std::path.
fn clean(path: &[u8]) -> Vec<u8> {
    let absolute = rooted(path);
    let mut parts: Vec<&[u8]> = Vec::new();
    for p in path.split(|&b| b == b'/') {
        if p.is_empty() || p == b"." { continue; }
        if p == b".." {
            if parts.last().is_some_and(|&last| last != b"..") {
                parts.pop();
                continue;
            }
            if absolute { continue; }
        }
        parts.push(p);
    }
    let mut out = if absolute { vec![b'/'] } else { Vec::new() };
    for p in parts { append_part(&mut out, p); }
    if out.is_empty() { out.push(b'.'); }
    out
}

pub(crate) fn join(args: &[Str]) -> Str {
    let mut joined = Vec::new();
    for a in args {
        let b = a.bytes();
        if !b.is_empty() {
            append_part(&mut joined, b);
        }
    }
    if joined.is_empty() { Str::default() } else { Str::new(&clean(&joined)) }
}

pub(crate) fn dir(p: Str) -> Str {
    let b = p.bytes();
    let prefix = b.iter().rposition(|&c| c == b'/').map_or(&b[..0], |i| &b[..=i]);
    Str::new(&clean(prefix))
}

pub(crate) fn is_abs(p: Str) -> bool { rooted(p.bytes()) }

pub(crate) fn ext(p: Str) -> Str {
    let b = p.bytes();
    let last = b.iter().rposition(|&x| x == b'/' || x == b'.');
    match last {
        Some(i) if b[i] == b'.' => Str::new(&b[i..]),
        _ => Str::default(),
    }
}

pub(crate) fn trim_suffix(s: Str, suffix: Str) -> Str {
    match s.bytes().strip_suffix(suffix.bytes()) {
        Some(prefix) if prefix.len() != s.bytes().len() => Str::new(prefix),
        _ => s,
    }
}

fn parts(b: &[u8]) -> impl Iterator<Item=&[u8]> {
    b.split(|&x| x == b'/').filter(|p| !p.is_empty())
}

pub(crate) fn rel(base: Str, target: Str) -> (Str, LEXICAL_ERROR_TYPE) {
    let b = clean(base.bytes());
    let t = clean(target.bytes());
    if b == t { return (Str::new(b"."), Default::default()); }
    let bp: Vec<&[u8]> = if b.as_slice() == b"." { Vec::new() } else { parts(&b).collect() };
    let tp: Vec<&[u8]> = parts(&t).collect();
    let common = bp.iter().zip(&tp).take_while(|(a, b)| a == b).count();
    if rooted(&b) != rooted(&t) || bp.get(common).is_some_and(|&p| p == b"..") {
        let mut msg = b"Rel: can't make ".to_vec();
        msg.extend_from_slice(target.bytes());
        msg.extend_from_slice(b" relative to ");
        msg.extend_from_slice(base.bytes());
        let msg = Str::new(&msg);
        return (Str::default(), LEXICAL_NEW_ERROR);
    }
    let climb = bp.len() - common;
    let mut out = Vec::new();
    for _ in 0..climb { append_part(&mut out, b".."); }
    for p in &tp[common..] { append_part(&mut out, p); }
    if climb == 0 {
        (Str::new(&out), Default::default())
    } else {
        (Str::new(&clean(&out)), Default::default())
    }
}
`
