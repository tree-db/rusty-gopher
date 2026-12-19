package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

type closedEnvPlan struct {
	main    *ast.FuncDecl
	imports map[*ast.ImportSpec]bool
	body    string
}

func envLiteralLookup(c *Compiler, p *Package, expr ast.Expr) (string, bool) {
	n, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || !workerStockCall(c, p, n, "os", "Getenv") || len(n.Args) != 1 {
		return "", false
	}
	return workerConstString(p, n.Args[0])
}

func envKeyRange(c *Compiler, p *Package, node *ast.RangeStmt) bool {
	e, ok := ast.Unparen(node.X).(*ast.CallExpr)
	if !ok || !workerStockCall(c, p, e, "os", "Environ") || len(e.Args) != 0 || node.Tok != token.DEFINE || len(node.Body.List) != 2 {
		return false
	}
	unused, ok := node.Key.(*ast.Ident)
	item := workerDef(p, node.Value)
	if !ok || unused.Name != "_" || item == nil {
		return false
	}
	a := urlLexDefine(node.Body.List[0], 1)
	if a == nil {
		return false
	}
	pair := workerDef(p, a.Lhs[0])
	split, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if pair == nil || !ok || !workerStockCall(c, p, split, "strings", "SplitN") || len(split.Args) != 3 || workerUse(p, split.Args[0]) != item {
		return false
	}
	sep, s := workerConstString(p, split.Args[1])
	n, z := workerConstInt(p, split.Args[2])
	if !s || sep != "=" || !z || n != 2 {
		return false
	}
	print := workerStmtCall(node.Body.List[1])
	if !workerStockCall(c, p, print, "fmt", "Println") || len(print.Args) != 1 {
		return false
	}
	ix, ok := ast.Unparen(print.Args[0]).(*ast.IndexExpr)
	if !ok || workerUse(p, ix.X) != pair {
		return false
	}
	k, z := workerConstInt(p, ix.Index)
	return z && k == 0
}

func (c *Compiler) lowerNativeEnv(cpkg *Package, fn *ast.FuncDecl) string {
	st := fn.Body.List
	if len(st) < 3 || len(st) > 32 {
		return ""
	}
	var b strings.Builder
	b.WriteString("pub fn g_main() {\nuse std::io::Write;\nlet mut env = crate::go_env_command::Environment::capture();\nlet mut out = std::io::stdout().lock();\n")
	sets, gets, ranges := 0, 0, 0
	for _, s := range st {
		if loop, ok := s.(*ast.RangeStmt); ok {
			if !envKeyRange(c, cpkg, loop) {
				return ""
			}
			ranges++
			b.WriteString("for key in env.keys() { let _=out.write_all(key); let _=out.write_all(b\"\\n\"); }\n")
			continue
		}
		n := workerStmtCall(s)
		if workerStockCall(c, cpkg, n, "os", "Setenv") && len(n.Args) == 2 {
			key, k := workerConstString(cpkg, n.Args[0])
			val, v := workerConstString(cpkg, n.Args[1])
			// Go runtime observes live GODEBUG writes independently of the command.
			if !k || !v || key == "" || key == "GODEBUG" || strings.ContainsAny(key, "=\x00") || strings.IndexByte(val, 0) >= 0 {
				return ""
			}
			sets++
			fmt.Fprintf(&b, "env.set(%s, %s);\n", rustByteLiteral(key), rustByteLiteral(val))
			continue
		}
		if !workerStockCall(c, cpkg, n, "fmt", "Println") {
			return ""
		}
		for i, a := range n.Args {
			if i != 0 {
				b.WriteString("let _=out.write_all(b\" \");\n")
			}
			if key, k := envLiteralLookup(c, cpkg, a); k {
				gets++
				fmt.Fprintf(&b, "let _=out.write_all(env.get(%s));\n", rustByteLiteral(key))
			} else if v, ok := workerConstString(cpkg, a); ok {
				fmt.Fprintf(&b, "let _=out.write_all(%s);\n", rustByteLiteral(v))
			} else {
				return ""
			}
		}
		b.WriteString("let _=out.write_all(b\"\\n\");\n")
	}
	if sets == 0 || gets == 0 || ranges == 0 {
		return ""
	}
	b.WriteString("let _=out.flush();\n}\n")
	return b.String()
}

func (c *Compiler) collectNativeEnvCommand() {
	if !c.stockProcessOS || !c.standardFmtErrors || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.Files) != 1 {
			return
		}
		f := p.Files[0]
		file := c.fs.File(f.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			return
		}
		for _, g := range f.Comments {
			for _, note := range g.List {
				if strings.HasPrefix(note.Text, "//go:") {
					return
				}
			}
		}
		plan := &closedEnvPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Name.Name != "main" || d.Recv != nil || d.Body == nil || plan.main != nil {
					return
				}
				plan.main = d
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					return
				}
				for _, a := range d.Specs {
					spec, ok := a.(*ast.ImportSpec)
					if !ok {
						return
					}
					binding := testImportObject(p, spec)
					if binding == nil || binding.Name() == "_" || binding.Name() == "." {
						return
					}
					path := binding.Imported().Path()
					if path != "fmt" && path != "strings" && path != "os" {
						return
					}
					plan.imports[spec] = true
				}
			default:
				return
			}
		}
		if plan.main == nil {
			return
		}
		plan.body = c.lowerNativeEnv(p, plan.main)
		if plan.body == "" {
			return
		}
		c.workerCaptureProfile(plan.main)
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", "closed environment command requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		c.nativeEnv = plan
	}
}

const nativeEnvRuntime = `
#[cfg(not(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu")))]
compile_error!("Go environment snapshot requires the qualified Linux x86_64 GNU target");

use std::{collections::BTreeMap, ffi::{c_char, CStr}};

extern "C" { static environ: *mut *mut c_char; }

pub(crate) struct Environment {
    records: Vec<Vec<u8>>,
    first: BTreeMap<Vec<u8>, usize>,
}

impl Environment {
    pub(crate) fn capture() -> Self {
        let mut result=Self {records:Vec::new(),first:BTreeMap::new()};
        // The generated command is closed and single-threaded. Copy the C
        // startup vector before any translated operation; never mutate it.
        // Only local translated os.* uses the resulting snapshot.
        unsafe {
            let mut cursor=environ;
            if cursor.is_null() {return result;}
            while !(*cursor).is_null() {
                let raw=CStr::from_ptr(*cursor).to_bytes();
                if !raw.is_empty() {
                    match raw.iter().position(|&b| b==b'=') {
                        Some(at) => {
                            let next=result.records.len();
                            if let std::collections::btree_map::Entry::Vacant(e)=result.first.entry(raw[..at].to_vec()) {
                                e.insert(next);
                                result.records.push(raw.to_vec());
                            }
                        },
                        None => result.records.push(raw.to_vec()),
                    }
                }
                cursor=cursor.add(1);
            }
        }
        result
    }

    pub(crate) fn set(&mut self, key:&[u8], val:&[u8]) {
        let mut raw=Vec::with_capacity(key.len()+1+val.len());
        raw.extend_from_slice(key); raw.push(b'='); raw.extend_from_slice(val);
        match self.first.get(key) {
            Some(&index)=>self.records[index]=raw,
            None=>{self.first.insert(key.to_vec(),self.records.len()); self.records.push(raw);}
        }
    }

    pub(crate) fn get(&self,key:&[u8])->&[u8] {
        if key.is_empty() {return b"";}
        self.first.get(key).map_or(b"", |&index| &self.records[index][key.len()+1..])
    }

    pub(crate) fn keys(&self)->impl Iterator<Item=&[u8]> {
        self.records.iter().map(|raw| {
            let end=raw.iter().position(|&b| b==b'=').unwrap_or(raw.len());
            &raw[..end]
        })
    }
}
`
