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
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode/utf8"
)

const jsonV1RecordFeature = "encoding/json.NewDecoder (live closed v1 string-record stream)"
const jsonV1NumberedFeature = "encoding/json.Decoder.UseNumber (live closed v1 recursive values)"

//go:embed runtime/json_v1_record_stream.rs
var jsonV1RecordRuntime []byte

//go:embed runtime/json_v1_numbered_stream_extension.rs
var jsonV1NumberedRuntime []byte

//go:embed runtime/json_v1_numbered_owned_pull.rs
var jsonV1NumberedOwnedPullRuntime []byte

type jsonV1RecordExample struct {
	input string
	names []string
	pieces []string
	printFields []int
	err *types.Var
	fatal *ast.ExprStmt
}

func (c *Compiler) collectJSONV1RecordExamples() {
	if !c.stdoutExampleSelection {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, _ := d.(*ast.FuncDecl)
				if fn == nil || fn.Body == nil {
					continue
				}
				f, _ := p.Info.Defs[fn.Name].(*types.Func)
				if _, ok := c.testExamples[f]; !ok {
					continue
				}
				e := Emitter{c:c, p:p, test:true}
				q := e.planJSONV1RecordExample(fn.Body)
				if q != nil {
					if c.jsonV1RecordExamples == nil {
						c.jsonV1RecordExamples = make(map[*types.Func]*jsonV1RecordExample)
					}
					c.jsonV1RecordExamples[f] = q
				}
			}
		}
	}
}

func jsonV1Decl(s ast.Stmt, kind token.Token) ast.Spec {
	st, _ := s.(*ast.DeclStmt)
	if st == nil {
		return nil
	}
	d, _ := st.Decl.(*ast.GenDecl)
	if d == nil || d.Tok != kind || len(d.Specs) != 1 {
		return nil
	}
	return d.Specs[0]
}

func jsonV1Define(s ast.Stmt) (*ast.Ident, *ast.CallExpr) {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if id == nil || call == nil || call.Ellipsis.IsValid() {
		return nil, nil
	}
	return id, call
}

func jsonV1StmtCall(s ast.Stmt) (*ast.ExprStmt, *ast.CallExpr) {
	x, _ := s.(*ast.ExprStmt)
	if x == nil {
		return nil, nil
	}
	call, _ := ast.Unparen(x.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() {
		return nil, nil
	}
	return x, call
}

func (e Emitter) jsonV1StockCall(call *ast.CallExpr, path, name string) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != path || f.Name() != name || f.Pkg().Scope().Lookup(name) != f {
		return nil
	}
	return f
}

func jsonV1PlainName(name string) bool {
	for i:=0; i<len(name); i++ {
		if name[i]>=128 {
			return false
		}
	}
	return token.IsExported(name)
}

func (e Emitter) planJSONV1RecordExample(body *ast.BlockStmt) *jsonV1RecordExample {
	list := body.List
	if len(list) == 4 {
		// A single closed local string constant may precede the record.
		v, _ := jsonV1Decl(list[0], token.CONST).(*ast.ValueSpec)
		if v == nil || len(v.Names) != 1 || len(v.Values) != 1 {
			return nil
		}
		k, _ := e.p.Info.Defs[v.Names[0]].(*types.Const)
		if k == nil || k.Val().Kind() != constant.String {
			return nil
		}
		list = list[1:]
	}
	if len(list) != 3 {
		return nil
	}
	decl, _ := jsonV1Decl(list[0], token.TYPE).(*ast.TypeSpec)
	if decl == nil || decl.Assign.IsValid() || decl.TypeParams != nil {
		return nil
	}
	owner, _ := e.p.Info.Defs[decl.Name].(*types.TypeName)
	if owner == nil {
		return nil
	}
	t, _ := owner.Type().(*types.Named)
	if t == nil || t.Obj() != owner {
		return nil
	}
	s, _ := t.Underlying().(*types.Struct)
	if s == nil || s.NumFields() == 0 || s.NumFields() > 16 {
		return nil
	}
	q := &jsonV1RecordExample{}
	fields := make(map[types.Object]int, s.NumFields())
	for i := 0; i < s.NumFields(); i++ {
		f := s.Field(i)
		if f.Embedded() || !jsonV1PlainName(f.Name()) || s.Tag(i) != "" ||
			!types.Identical(f.Type(), types.Typ[types.String]) {
			return nil
		}
		q.names = append(q.names, f.Name())
		fields[f] = i
	}
	binding, ctor := jsonV1Define(list[1])
	makeDecoder := e.jsonV1StockCall(ctor, "encoding/json", "NewDecoder")
	if makeDecoder == nil || len(ctor.Args) != 1 {
		return nil
	}
	v, _ := e.p.Info.Defs[binding].(*types.Var)
	sig := makeDecoder.Type().(*types.Signature)
	if v == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		e.readerKind(sig.Params().At(0).Type()) != streamReader || !types.Identical(v.Type(), sig.Results().At(0).Type()) {
		return nil
	}
	n, _ := makeDecoder.Pkg().Scope().Lookup("Decoder").(*types.TypeName)
	if n == nil || !types.Identical(v.Type(), types.NewPointer(n.Type())) {
		return nil
	}
	read, _ := ast.Unparen(ctor.Args[0]).(*ast.CallExpr)
	makeReader := e.jsonV1StockCall(read, "strings", "NewReader")
	if makeReader == nil || len(read.Args) != 1 || e.readerKind(e.p.Info.TypeOf(read)) != stringReader {
		return nil
	}
	c := e.p.Info.Types[read.Args[0]].Value
	if c == nil || c.Kind() != constant.String {
		return nil
	}
	q.input = constant.StringVal(c)
	if len(q.input) == 0 || len(q.input) > 16384 || !utf8.ValidString(q.input) {
		return nil
	}
	loop, _ := list[2].(*ast.ForStmt)
	if loop == nil || loop.Init != nil || loop.Cond != nil || loop.Post != nil || len(loop.Body.List) != 3 {
		return nil
	}
	zero, _ := jsonV1Decl(loop.Body.List[0], token.VAR).(*ast.ValueSpec)
	if zero == nil || len(zero.Names) != 1 || len(zero.Values) != 0 {
		return nil
	}
	slot, _ := e.p.Info.Defs[zero.Names[0]].(*types.Var)
	if slot == nil || !types.Identical(slot.Type(), t) {
		return nil
	}
	stmt, _ := loop.Body.List[1].(*ast.IfStmt)
	if stmt == nil || len(stmt.Body.List) != 1 {
		return nil
	}
	stop, _ := stmt.Body.List[0].(*ast.BranchStmt)
	if stop == nil || stop.Tok != token.BREAK || stop.Label != nil {
		return nil
	}
	err, call := jsonV1Define(stmt.Init)
	if call == nil || len(call.Args) != 1 {
		return nil
	}
	q.err, _ = e.p.Info.Defs[err].(*types.Var)
	if q.err == nil || !goError(q.err.Type()) ||
		!e.exactJSONV1Decode(call, v, slot, makeDecoder.Pkg()) {
		return nil
	}
	compare, _ := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if compare == nil || compare.Op != token.EQL || e.jsonV1Object(compare.X) != q.err ||
		!e.exactJSONV1EOF(compare.Y, sig.Params().At(0).Type()) {
		return nil
	}
	failIf, _ := stmt.Else.(*ast.IfStmt)
	if failIf == nil || failIf.Init != nil || failIf.Else != nil || len(failIf.Body.List) != 1 {
		return nil
	}
	neq, _ := ast.Unparen(failIf.Cond).(*ast.BinaryExpr)
	if neq == nil || neq.Op != token.NEQ || e.jsonV1Object(neq.X) != q.err || !e.nilLiteral(neq.Y) {
		return nil
	}
	fatal, failCall := jsonV1StmtCall(failIf.Body.List[0])
	if failCall == nil || !e.c.exampleFatalCalls[failCall] || len(failCall.Args) != 1 ||
		e.jsonV1Object(failCall.Args[0]) != q.err {
		return nil
	}
	q.fatal = fatal

	_, out := jsonV1StmtCall(loop.Body.List[2])
	if e.jsonV1StockCall(out, "fmt", "Printf") == nil || len(out.Args) < 2 {
		return nil
	}
	format := e.p.Info.Types[out.Args[0]].Value
	if format == nil || format.Kind() != constant.String {
		return nil
	}
	q.pieces = jsonV1FormatPieces(constant.StringVal(format), len(out.Args)-1)
	if q.pieces == nil {
		return nil
	}
	for _, arg := range out.Args[1:] {
		f, _ := ast.Unparen(arg).(*ast.SelectorExpr)
		if f == nil || e.jsonV1Object(f.X) != slot {
			return nil
		}
		sel := e.p.Info.Selections[f]
		if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
			return nil
		}
		i, exists := fields[sel.Obj()]
		if !exists || !types.Identical(e.p.Info.TypeOf(f), types.Typ[types.String]) {
			return nil
		}
		q.printFields = append(q.printFields, i)
	}
	// The compiler-native Go reference certifies admission only. The
	// decoded values are discarded and never baked into generated Rust.
	if !jsonV1ProveOrdinaryRecords(q.input, q.names) {
		return nil
	}
	return q
}

func (e Emitter) jsonV1Object(x ast.Expr) types.Object {
	z, _ := ast.Unparen(x).(*ast.Ident)
	if z == nil {
		return nil
	}
	return e.p.Info.ObjectOf(z)
}

func (e Emitter) exactJSONV1Decode(call *ast.CallExpr, h, dst *types.Var, pkg *types.Package) bool {
	f, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if f == nil || e.jsonV1Object(f.X) != h {
		return false
	}
	selection := e.p.Info.Selections[f]
	if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
		!types.Identical(selection.Recv(), h.Type()) {
		return false
	}
	method, _ := selection.Obj().(*types.Func)
	if method == nil || method.Pkg() != pkg || method.Name() != "Decode" {
		return false
	}
	sig := method.Type().(*types.Signature)
	addr, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	return sig.Recv() != nil && types.Identical(sig.Recv().Type(), h.Type()) &&
		!sig.Variadic() && sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Universe.Lookup("any").Type()) && goError(sig.Results().At(0).Type()) &&
		addr != nil && addr.Op == token.AND && e.jsonV1Object(addr.X) == dst
}

func (e Emitter) exactJSONV1EOF(x ast.Expr, reader types.Type) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	r, _ := types.Unalias(reader).(*types.Named)
	if s == nil || r == nil {
		return false
	}
	b, _ := e.jsonV1Object(s.X).(*types.PkgName)
	if b == nil || r.Obj().Pkg() != b.Imported() || b.Imported().Path() != "io" {
		return false
	}
	w, _ := e.p.Info.Uses[s.Sel].(*types.Var)
	return w != nil && w == b.Imported().Scope().Lookup("EOF") && goError(w.Type())
}

func jsonV1FormatPieces(s string, n int) []string {
	var out []string
	var current strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			current.WriteByte(s[i])
			continue
		}
		i++
		if i >= len(s) {
			return nil
		}
		switch s[i] {
		case '%':
			current.WriteByte('%')
		case 's':
			out = append(out, current.String())
			current.Reset()
		default:
			return nil
		}
	}
	if len(out) != n {
		return nil
	}
	return append(out, current.String())
}

func jsonV1ProveOrdinaryRecords(source string, names []string) bool {
	fs := make([]reflect.StructField, len(names))
	for i, n := range names {
		fs[i] = reflect.StructField{Name:n, Type:reflect.TypeFor[string]()}
	}
	s := reflect.StructOf(fs)
	d := json.NewDecoder(strings.NewReader(source))
	for i := 0; i <= 64; i++ {
		err := d.Decode(reflect.New(s).Interface())
		if err == io.EOF {
			return i > 0
		}
		if err != nil {
			return false
		}
	}
	return false
}

func (e Emitter) emitJSONV1RecordExample(plan *jsonV1RecordExample, ex testExample) string {
	e.example = true
	e.markStreamIO(stringReader)
	e.c.usesJSONV1Records = true
	err := e.object(plan.err, plan.err.Name())
	fatal := e.exampleFatal(plan.fatal)
	if fatal == "" {
		e.reject(plan.fatal, "Go JSON v1 record stream lost the original fatal arm")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "let _g_json_input = crate::go_io::new_string_reader(crate::go_string::Str::new(%s));\n", rustByteLiteral(plan.input))
	b.WriteString("let mut _g_json_dec = crate::go_json_v1_stream::RecordDecoder::new(_g_json_input.as_reader());\nloop {\n")
	fmt.Fprintf(&b, "let %s = match _g_json_dec.next_record(&[", err)
	for _, field := range plan.names {
		fmt.Fprintf(&b, "%s,", rustByteLiteral(field))
	}
	b.WriteString("]) {\nOk(Some(_g_json_row)) => {\n")
	for i, chunk := range plan.pieces {
		fmt.Fprintf(&b, "crate::go_example::append(%s);\n", rustByteLiteral(chunk))
		if i < len(plan.printFields) {
			fmt.Fprintf(&b, "crate::go_example::append(_g_json_row[%d].bytes());\n", plan.printFields[i])
		}
	}
	b.WriteString("continue;\n},\nOk(None) => break,\nErr(err) => err,\n};\n")
	b.WriteString(fatal)
	b.WriteString("}\n")
	return wrapGoExampleBody(b.String(), ex)
}

func (c *Compiler) emitJSONV1RecordRuntime(top *strings.Builder) {
	logical := c.liveLogicalInput
	numbered := len(c.jsonV1NumberedSites) != 0
	if !c.usesJSONV1Records && !numbered && logical == nil {
		return
	}
	feature := jsonV1RecordFeature
	if numbered { feature = jsonV1NumberedFeature }
	if logical != nil {
		feature = "encoding/json v1 UseNumber, Decode and Token/More (closed live File/Tee)"
	}
	if !c.literalNumericProfile() {
		fail("stdlib-profile", feature+" requires stock Go1.26.3 linux/amd64 v1 without GOEXPERIMENT or GOFLAGS")
	}
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath(jsonV1RecordFeature)))
	pins := make(map[string]string)
	for _, pin := range [...]struct{ path, sha string }{
		{"encoding/json/stream.go", "bb26b2442db6a686fc7f823ea9cc89babe26ac988ec7d8caf4a157aeb60d92f2"},
		{"encoding/json/scanner.go", "2b16dd215274dfa8e0806b53cca144684d5b9c8a02319cf5ce10120c50e6eef2"},
		{"encoding/json/decode.go", "a91535f18f9a2c8380448b1c84c4c2017dbe3d530a10faf8babf03494042da48"},
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
	} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pin.sha {
			fail("stdlib-profile", jsonV1RecordFeature+" requires the pinned "+pin.path)
		}
		pins[pin.path] = pin.sha
	}
	stamp, err := json.Marshal(struct {
		Feature string `json:"feature"`
		Sources map[string]string `json:"go_source_sha256"`
	}{feature, pins})
	if err != nil { fail("stdlib-profile", err.Error()) }
	c.files["go2rust-json-v1-records-profile.json"] = append(stamp, '\n')
	if logical != nil {
		top.WriteString("mod go_json_v1_stream;\n")
		c.files["src/go_json_v1_stream.rs"] = logical.jsonRuntime()
		return
	}
	if numbered {
		top.WriteString("mod go_json_v1_stream;\n")
		runtime := c.jsonV1NumberedRuntimeForSource(top, append(append([]byte(nil), jsonV1RecordRuntime...), jsonV1NumberedRuntime...))
		if len(c.jsonV1PullNodes) != 0 { runtime = append(runtime, jsonV1NumberedOwnedPullRuntime...) }
		c.files["src/go_json_v1_stream.rs"] = c.jsonV1LiveRefillRuntime(runtime)
	} else {
		top.WriteString("#[cfg(test)] mod go_json_v1_stream;\n")
		c.files["src/go_json_v1_stream.rs"] = jsonV1RecordRuntime
	}
}
