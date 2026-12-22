package compiler

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Only the test binary exposes this flag. Generated controls use an in-memory
// selected package graph, not an alternate catalog or a production CLI bypass.
var sealedControlOut = flag.String("sealed-nominal-test-output", "", "new local directory for the sealed nominal parity audit")

type nominalControl struct {
	name, declare, global, argument, other, prefix string
	classes                                        int // zero means the compiler must refuse before publishing anything.
}

func TestSealedNominalSwitchControls(t *testing.T) {
	inputs := []nominalControl{
		{name: "base", classes: 1},
		{name: "global-alias", declare: "type Twin = Key", global: "Twin", classes: 1},
		{name: "parameter-alias", declare: "type Twin = Key", argument: "store.Twin", classes: 1},
		{name: "global-defined", declare: "type Twin struct { n int }", global: "Twin", classes: 2},
		{name: "parameter-defined", declare: "type Twin struct { n int }", argument: "store.Twin", classes: 2},
		{name: "same-package-name-alias", other: "package store; import orig \"./store\"; type Key = orig.Key", argument: "other.Key", classes: 1},
		{name: "same-package-name-defined", other: "package store; type Key struct { n int }", argument: "other.Key", classes: 2},
		{name: "unregistered", declare: "type Extra box.Packet[int]"},
		{name: "mutable", prefix: "Seed=x;"},
		{name: "escape", declare: "func Sink(any) {}", prefix: "Sink(x);"},
		{name: "bound-case"},
		{name: "nonliteral"},
	}
	root := t.TempDir()
	if *sealedControlOut != "" {
		if err := os.Mkdir(*sealedControlOut, 0700); err != nil {
			t.Fatal(err)
		}
		root = *sealedControlOut
	}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			global, arg := tc.global, tc.argument
			if global == "" {
				global = "Key"
			}
			if arg == "" {
				arg = "store.Key"
			}
			imports := ""
			if tc.other != "" {
				imports = `import other "./other"`
			}
			src := map[string]string{
				"box": `package box; type Packet[T any] struct { data T }`,
				"store": `package store
import "./box"
type Key struct { n int }
` + tc.declare + `
var Seed any = box.Packet[` + global + `]{}
func Consume(x any){ ` + tc.prefix + `switch x.(type){case box.Packet[Key]: case int:panic("scalar:callee"); default:panic("default:callee")}}
`,
				"main": `package main
import "./box"
import "./store"
` + imports + `
func main(){switch store.Seed.(type){case box.Packet[store.Key]:case int:panic("scalar:global"); default:panic("default:global")}; store.Consume(box.Packet[` + arg + `]{})}
`,
			}
			if tc.other != "" {
				src["other"] = tc.other
			}
			if tc.name == "bound-case" {
				src["store"] = strings.Replace(src["store"], "switch x.(type){case box.Packet[Key]:", "switch z:=x.(type){case box.Packet[Key]: _=z;", 1)
			}
			if tc.name == "nonliteral" {
				src["main"] = strings.Replace(src["main"], "store.Consume(box.Packet[store.Key]{})", "var v box.Packet[store.Key]; store.Consume(v)", 1)
			}
			dir := filepath.Join(root, tc.name)
			graph := filepath.Join(dir, "inputs")
			if err := os.MkdirAll(graph, 0700); err != nil {
				t.Fatal(err)
			}
			c := &Compiler{root: dir, fs: token.NewFileSet(), workspaceOff: true, officialRundir: true, pkgs: map[string]*Package{}, files: map[string][]byte{}, officialRundirInputs: map[string][]byte{}}
			for k, raw := range src {
				path := filepath.Join(graph, k+".go")
				if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
					t.Fatal(err)
				}
				f, err := parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				id := "test/" + k
				if k == "main" {
					id = "main"
				}
				p := &Package{GoPackage: GoPackage{ImportPath: id, Name: f.Name.Name, Dir: graph, GoFiles: []string{k + ".go"}, DepOnly: k != "main", ImportMap: map[string]string{}}, Files: []*ast.File{f}}
				for _, i := range f.Imports {
					request := strings.Trim(i.Path.Value, "\"")
					path := "test/" + strings.TrimPrefix(request, "./")
					p.ImportMap[request] = path
					p.Imports = append(p.Imports, path)
				}
				c.pkgs[id] = p
				c.officialRundirInputs[path] = []byte(raw)
			}
			for _, id := range c.keys() {
				if _, err := c.Import(id); err != nil {
					t.Fatal(err)
				}
			}
			defer func() {
				r := recover()
				if tc.classes == 0 {
					if d, ok := r.(Reject); !ok || d.Code != "unsupported" {
						t.Fatalf("expected unsupported before emit publication; got %v", r)
					}
				} else if r != nil {
					panic(r)
				}
			}()
			c.emit()
			if tc.classes == 0 {
				t.Fatal("accepted negative control")
			}
			if p := c.sealedNominal; p == nil || len(p.classes) != tc.classes || len(p.sites) != 2 || len(p.switches) != 2 || len(p.globals) != 1 {
				t.Fatalf("wrong selected graph: %+v", p)
			}
			if err := c.publish(filepath.Join(dir, "generated"), "none"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
