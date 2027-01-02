package compiler

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func typedIRMixedFlagLogOriginalHelloInputs() map[string]string {
	return map[string]string{
		"go.mod":                  "module golang.org/x/example/hello\n\ngo 1.19\n\n",
		"hello.go":                "// Copyright 2023 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\n// Hello is a hello, world program, demonstrating\n// how to write a simple command-line program.\n//\n// Usage:\n//\n//\thello [options] [name]\n//\n// The options are:\n//\n//\t-g greeting\n//\t\tGreet with the given greeting, instead of \"Hello\".\n//\n//\t-r\n//\t\tGreet in reverse.\n//\n// By default, hello greets the world.\n// If a name is specified, hello greets that name instead.\npackage main\n\nimport (\n\t\"flag\"\n\t\"fmt\"\n\t\"log\"\n\t\"os\"\n\n\t\"golang.org/x/example/hello/reverse\"\n)\n\nfunc usage() {\n\tfmt.Fprintf(os.Stderr, \"usage: hello [options] [name]\\n\")\n\tflag.PrintDefaults()\n\tos.Exit(2)\n}\n\nvar (\n\tgreeting    = flag.String(\"g\", \"Hello\", \"Greet with `greeting`\")\n\treverseFlag = flag.Bool(\"r\", false, \"Greet in reverse\")\n)\n\nfunc main() {\n\t// Configure logging for a command-line program.\n\tlog.SetFlags(0)\n\tlog.SetPrefix(\"hello: \")\n\n\t// Parse flags.\n\tflag.Usage = usage\n\tflag.Parse()\n\n\t// Parse and validate arguments.\n\tname := \"world\"\n\targs := flag.Args()\n\tif len(args) >= 2 {\n\t\tusage()\n\t}\n\tif len(args) >= 1 {\n\t\tname = args[0]\n\t}\n\tif name == \"\" { // hello '' is an error\n\t\tlog.Fatalf(\"invalid name %q\", name)\n\t}\n\n\t// Run actual logic.\n\tif *reverseFlag {\n\t\tfmt.Printf(\"%s, %s!\\n\", reverse.String(*greeting), reverse.String(name))\n\t\treturn\n\t}\n\tfmt.Printf(\"%s, %s!\\n\", *greeting, name)\n}\n",
		"reverse/example_test.go": "// Copyright 2023 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage reverse_test\n\nimport (\n\t\"fmt\"\n\n\t\"golang.org/x/example/hello/reverse\"\n)\n\nfunc ExampleString() {\n\tfmt.Println(reverse.String(\"hello\"))\n\t// Output: olleh\n}\n",
		"reverse/reverse.go":      "// Copyright 2023 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\n// Package reverse can reverse things, particularly strings.\npackage reverse\n\n// String returns its argument string reversed rune-wise left to right.\nfunc String(s string) string {\n\tr := []rune(s)\n\tfor i, j := 0, len(r)-1; i < len(r)/2; i, j = i+1, j-1 {\n\t\tr[i], r[j] = r[j], r[i]\n\t}\n\treturn string(r)\n}\n",
		"reverse/reverse_test.go": "// Copyright 2023 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage reverse\n\nimport \"testing\"\n\nfunc TestString(t *testing.T) {\n\tfor _, c := range []struct {\n\t\tin, want string\n\t}{\n\t\t{\"Hello, world\", \"dlrow ,olleH\"},\n\t\t{\"Hello, 世界\", \"界世 ,olleH\"},\n\t\t{\"\", \"\"},\n\t} {\n\t\tgot := String(c.in)\n\t\tif got != c.want {\n\t\t\tt.Errorf(\"String(%q) == %q, want %q\", c.in, got, c.want)\n\t\t}\n\t}\n}\n",
	}
}

const typedIRMixedFlagLogNeutral = `package main
import ("flag"; "fmt"; "log"; "os")
var greeting=flag.String("g","hello","greeting")
func report(){
 fmt.Fprintf(os.Stderr,"usage\n")
 flag.PrintDefaults()
 os.Exit(2)
}
func main(){
 log.SetFlags(0)
 log.SetPrefix("command: ")
 flag.Usage=report
 flag.Parse()
 name:="world"
 if len(flag.Args())>0{name=flag.Args()[0]}
 if name==""{report()}
 if name=="bad"{log.Fatalf("invalid %q",name)}
 fmt.Printf("%s %s\n",*greeting,name)
}
`

// Source and physical nomination only, never invoke the original command.
func TestTypedIRPrivateMixedFlagLogNomination(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	simple := func(body string) map[string]string {
		return map[string]string{"go.mod": "module example.test/paired\n\ngo 1.26.3\n", "main.go": body}
	}
	earlier := simple(strings.Replace(typedIRMixedFlagLogNeutral, "import (", "import ( _ \"example.test/paired/other\";", 1))
	earlier["other/other.go"] = "package other\nvar V = value()\nfunc value()int{return 1}\n"
	cases := []struct {
		name     string
		files    map[string]string
		positive bool
		refusal  string
		prior    int
	}{
		{"neutral", simple(typedIRMixedFlagLogNeutral), true, "", 0},
		{"original-hello", typedIRMixedFlagLogOriginalHelloInputs(), true, "", 1},
		{"direct-args", simple(strings.Replace(typedIRMixedFlagLogNeutral, "name:=\"world\"", "name:=os.Args[0]", 1)), false, "zero direct Args", 0},
		{"earlier-initializer", earlier, false, "earlier local observable initializer", 0},
		{"dynamic-expression", simple(strings.Replace(typedIRMixedFlagLogNeutral, "\"invalid %q\",name", "\"invalid %q\",name+\"!\"", 1)), false, "scalar lexical operand", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for n, body := range c.files {
				dst := filepath.Join(dir, n)
				if e := os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(dst, []byte(body), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := typedIRFlagOrdinaryTree(t, dir)
			defer func() {
				if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
					t.Fatal("different exact original inputs")
				}
			}()
			p, e := loadTypedIR(dir, ".", "omit")
			if e != nil {
				t.Fatal(e)
			}
			b, e := prepareTypedIRReachableFunctions(p)
			if e != nil || b == nil || b.Graph == nil {
				t.Fatal("actual graph", e)
			}
			if e = lowerTypedIRInstances(p, b); e != nil {
				t.Fatal("actual lower", e)
			}
			r, e := prepareTypedIRMixedFlagLogNomination(p, b)
			if !c.positive {
				if e == nil || r != nil || !strings.Contains(e.Error(), c.refusal) {
					t.Fatal("different actual expected source refusal", e)
				}
				t.Logf("ACTUAL_MIXED_PAIRED_REFUSAL %s", e)
				return
			}
			if e != nil || r == nil || !r.matches(p, b) || len(r.prior) != c.prior || len(r.stock) != 66 || len(r.logSites) != 3 || len(r.dynamic) != 1 || r.exit.frame != r.stream.frame {
				t.Fatal("different actual independent paired nomination", e)
			}
			// A copied nomination object cannot substitute the exact owner receipt.
			copyReceipt := *r
			copyReceipt.self = &copyReceipt
			copyReceipt.stock = append([]string(nil), r.stock...)
			copyReceipt.stock[0] = "different"
			if copyReceipt.matches(p, b) {
				t.Fatal("forged selected closure receipt")
			}
			copyReceipt = *r
			copyReceipt.self = &copyReceipt
			copyReceipt.dynamic = append([]typedIRMixedFlagLogOperand(nil), r.dynamic...)
			copyReceipt.dynamic[0].symbol = 0
			if copyReceipt.matches(p, b) {
				t.Fatal("forged lexical slot receipt")
			}
			originalOrder := p.InitPackages
			p.InitPackages = append(append([]IRPackageID(nil), originalOrder...), r.entry.Package)
			if r.matches(p, b) {
				t.Fatal("duplicated actual init owner")
			}
			p.InitPackages = originalOrder
			site := r.logSites[len(r.logSites)-1]
			load := r.dynamic[0].load
			changed := false
			for j, op := range site.frame.Blocks[site.block].Instrs {
				if reflect.DeepEqual(op, load) {
					old := site.frame.Blocks[site.block].Instrs[j]
					site.frame.Blocks[site.block].Instrs[j].Places = []IRPlaceID{0}
					if r.matches(p, b) {
						t.Fatal("detached actual lexical load")
					}
					site.frame.Blocks[site.block].Instrs[j] = old
					changed = true
					break
				}
			}
			if !changed || !r.matches(p, b) || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
				t.Fatal("different restored source receipt or unexpected output")
			}
			t.Logf("ACTUAL_MIXED_PAIRED_NOMINATION prior=%d stock=%d direct_exit=1 stream=1 log=%d dynamic=%d copied=4", len(r.prior), len(r.stock), len(r.logSites), len(r.dynamic))
		})
	}
}
