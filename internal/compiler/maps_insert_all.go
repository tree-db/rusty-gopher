package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const mapsInsertAllFeature = "maps.Insert with immediate maps.All on local map[string]int headers"

type mapInsertAllPlan struct {
	insert, all *ast.Ident
	source      ast.Expr
	dst, src    *types.Var
	header      *types.Map
}

// The producer may exist only inside the checked consumer at this site.
// Neither a stored/returned Seq2 value nor a user callback is represented.
func (c *Compiler) exactMapsInsertAll(p *Package, call *ast.CallExpr) *mapInsertAllPlan {
	insert := c.exactImportedGenericArity(p, call, "maps", "Insert", 2)
	if insert == nil {
		return nil
	}
	producer, ok := ast.Unparen(call.Args[1]).(*ast.CallExpr)
	if !ok {
		return nil
	}
	all := c.exactImportedGeneric(p, producer, "maps", "All")
	if all == nil {
		return nil
	}

	// Same plain lexical map header as the existing ordinary map consumer.
	dst := localMapDeleteHeader(p, call.Args[0])
	src := localMapDeleteHeader(p, producer.Args[0])
	if dst == nil || src == nil || !types.Identical(dst.Type(), src.Type()) {
		return nil
	}
	header := printStringIntMap(dst.Type())
	key, value := types.Typ[types.String], types.Typ[types.Int]
	for _, id := range []*ast.Ident{insert, all} {
		i := p.Info.Instances[id]
		if i.TypeArgs.Len() != 3 || !types.Identical(i.TypeArgs.At(0), header) ||
			!types.Identical(i.TypeArgs.At(1), key) || !types.Identical(i.TypeArgs.At(2), value) {
			return nil
		}
	}
	i, _ := p.Info.Instances[insert].Type.(*types.Signature)
	a, _ := p.Info.Instances[all].Type.(*types.Signature)
	if i == nil || a == nil || i.Recv() != nil || a.Recv() != nil || i.Variadic() || a.Variadic() ||
		i.Params().Len() != 2 || i.Results().Len() != 0 || a.Params().Len() != 1 || a.Results().Len() != 1 ||
		!types.Identical(i.Params().At(0).Type(), header) || !types.Identical(a.Params().At(0).Type(), header) {
		return nil
	}
	seq, ok := types.Unalias(a.Results().At(0).Type()).(*types.Named)
	if !ok || seq.Obj().Pkg() == nil || seq.Obj().Pkg().Path() != "iter" || seq.Obj().Name() != "Seq2" ||
		seq.TypeArgs().Len() != 2 || !types.Identical(seq.TypeArgs().At(0), key) ||
		!types.Identical(seq.TypeArgs().At(1), value) || !types.Identical(seq, i.Params().At(1).Type()) ||
		!types.Identical(seq, p.Info.TypeOf(producer)) {
		return nil
	}
	return &mapInsertAllPlan{insert: insert, all: all, source: producer.Args[0], dst: dst, src: src, header: header}
}

func (c *Compiler) collectMapsInsertAll() {
	if c.pkgs["maps"] != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			isTest := physical != nil && strings.HasSuffix(physical.Name(), "_test.go")
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				_, isExample := c.testExamples[fn]
				isExample = isExample && c.stdoutExampleSelection && isTest
				if !isExample && (isTest || p.ForTest != "" || c.testOnly[path]) {
					continue
				}
				inserted := map[*types.Var]bool{}
				for _, stmt := range f.Body.List {
					es, ok := stmt.(*ast.ExprStmt)
					if !ok {
						continue
					}
					call, ok := ast.Unparen(es.X).(*ast.CallExpr)
					if !ok {
						continue
					}
					if plan := c.exactMapsInsertAll(p, call); plan != nil {
						if c.mapsInsertAllCalls == nil {
							c.mapsInsertAllCalls = map[*ast.CallExpr]*mapInsertAllPlan{}
						}
						c.mapsInsertAllCalls[call] = plan
						inserted[plan.dst] = true
						continue
					}
					// Example capture is a separate narrow use of the
					// existing map formatter, not a condition of lowering.
					if isExample && len(call.Args) == 2 && !call.Ellipsis.IsValid() &&
						c.standardFmtErrors && c.pkgs["fmt"] == nil &&
						plainPrintlnIdentity(c.standardImportedFunc(p, call)) &&
						inserted[localMapDeleteHeader(p, call.Args[1])] {
						prefix := ast.Unparen(call.Args[0])
						v, typ := p.Info.Types[prefix].Value, p.Info.TypeOf(prefix)
						if v != nil && v.Kind() == constant.String && typ != nil &&
							types.Identical(types.Default(typ), types.Typ[types.String]) {
							if c.mapsInsertAllExamplePrints == nil {
								c.mapsInsertAllExamplePrints = map[*ast.CallExpr]bool{}
							}
							c.mapsInsertAllExamplePrints[call] = true
						}
					}
				}
			}
		}
	}
}

func (e Emitter) emitMapInsertAllStatement(stmt *ast.ExprStmt) string {
	call, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
	if !ok {
		return ""
	}
	if plan := e.c.mapsInsertAllCalls[call]; plan != nil {
		if e.genericName != "" || !e.production() && !e.example {
			e.reject(stmt, mapsInsertAllFeature+" requires an ordinary checked statement")
		}
		e.mapType(plan.header, call)
		e.c.usesMapsInsertAll = true
		// Both checked operands are lexical header loads. Go evaluates
		// the destination and producer input before starting the range.
		return "{ let _g_insert_dst = " + e.eval(call.Args[0], plan.header) +
			"; let _g_insert_src = " + e.eval(plan.source, plan.header) +
			"; _g_insert_dst.insert_all_from(&_g_insert_src); }\n"
	}
	if e.example && e.c.mapsInsertAllExamplePrints[call] {
		e.c.usesMapDisplay = true
		return "{ let _g_insert_prefix = " + e.eval(call.Args[0], types.Typ[types.String]) +
			"; let _g_insert_print_map = " + e.eval(call.Args[1], nil) +
			"; let mut _g_insert_output = _g_insert_prefix.bytes().to_vec(); _g_insert_output.push(b' ');" +
			" _g_insert_print_map.append_print_map(&mut _g_insert_output); _g_insert_output.push(b'\\n');" +
			" crate::go_example::append(&_g_insert_output); }\n"
	}
	return ""
}

var mapsInsertAllSources = [][2]string{
	{"src/maps/iter.go", "a803b5b1b09aa2dcedf90db32270f9cec310bc7cf8f141f87c2e6567db0c4208"},
	{"src/iter/iter.go", "ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"},
}

func (c *Compiler) recordMapsInsertAllProfile() {
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	data, err := cmd.Output()
	env := map[string]string{}
	const profile = "go1.26.3-linux-amd64-v1"
	if err != nil || json.Unmarshal(data, &env) != nil || env["GOROOT"] == "" || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" ||
		env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != "" {
		fail("maps-insert-all-profile", mapsInsertAllFeature+" requires pinned "+profile)
	}
	pins := map[string]string{}
	for _, pair := range mapsInsertAllSources {
		raw, err := os.ReadFile(filepath.Join(env["GOROOT"], pair[0]))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pair[1] {
			fail("maps-insert-all-profile", "toolchain source differs: "+pair[0])
		}
		pins[pair[0]] = pair[1]
	}
	record, err := json.MarshalIndent(struct {
		Profile string            `json:"go_profile"`
		Sources map[string]string `json:"go_source_sha256"`
	}{profile, pins}, "", "  ")
	if err != nil {
		fail("maps-insert-all-profile", "cannot record source proof")
	}
	c.files["go2rust-maps-insert-all-profile.json"] = append(record, '\n')
	c.emitGo1263Licenses()
}

const mapsInsertAllRuntime = `
// Adapted from Go 1.26.3 maps.Insert/maps.All (src/maps/iter.go).
// Copyright 2024 The Go Authors. All rights reserved. See LICENSE-Go.
impl Map<crate::go_string::Str, i64> {
    pub(crate) fn insert_all_from(&self, src: &Self) {
        let Some(source) = &src.0 else { return; };
        if self.0.as_ref().is_some_and(|target| Rc::ptr_eq(target, source)) {
            // A reflexive key is visited once and is written back with
            // its existing value; neither iterator boundary is observed.
            return;
        }
        // Distinct backings, with no callback able to observe visit
        // order or change source entries. Each key is written at most once.
        for (key, value) in source.borrow().iter() {
            self.put(key.clone(), *value);
        }
    }
}
`
