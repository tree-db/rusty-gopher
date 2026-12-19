package compiler

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

//go:embed testdata/fixed-cpu-pool/*.go.in testdata/fixed-cpu-pool/mutants.json
var cpuPoolFixtures embed.FS

func checkedCPUPoolPackage(t *testing.T, fs *token.FileSet, i types.Importer, text string) *Package {
	t.Helper()
	file, err := parser.ParseFile(fs, "worker.go", text, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: i, GoVersion: "go1.26"}
	typed, err := cfg.Check("fixture.test/boundedcpupool", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{Type: typed, Info: info, Files: []*ast.File{file},
		GoPackage: GoPackage{Name: typed.Name(), ImportPath: typed.Path()}}
}

func cpuPoolTestFile(t *testing.T, name string) string {
	t.Helper()
	b, err := cpuPoolFixtures.ReadFile("testdata/fixed-cpu-pool/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func cpuPoolTestReplace(t *testing.T, text, old, new string) string {
	t.Helper()
	if strings.Count(text, old) != 1 {
		t.Fatalf("expected one mutation anchor, %q", old)
	}
	return strings.Replace(text, old, new, 1)
}

func TestBindFixedCPUPoolWholeSource(t *testing.T) {
	fs := token.NewFileSet()
	imp := importer.ForCompiler(fs, "source", nil)
	cc := &Compiler{stockSync: true}
	original := cpuPoolTestFile(t, "recurrence.go.in")
	parity := cpuPoolTestFile(t, "parity.go.in")
	cases := []struct {
		name, goText, runName    string
		workers, jobs, cIn, cOut int
	}{
		{"recurrence", original, "Run", 2, 3, 3, 3},
		{"parity", parity, "Run", 2, 3, 3, 3},
		// A proof based on spellings or literal source text instead of
		// types/objects would fail these equivalent shapes.
		{"renamed", strings.NewReplacer(
			"func Run()", "func Gather()",
			"work(", "accumulate(",
			"worker(", "walk(",
			"import \"sync\"", "import stdsync \"sync\"",
			"sync.WaitGroup", "stdsync.WaitGroup",
			"batch*jobsPerBatch + k", "(k + (jobsPerBatch * batch))",
			"result{id: id, value: work(uint64(id))}", "result{value: accumulate(uint64(id)), id: id}",
		).Replace(parity), "Gather", 2, 3, 3, 3},
		{"spare-and-new-workers", strings.NewReplacer(
			"workers      = 2", "workers      = 3",
			"make(chan int, jobsPerBatch)", "make(chan int, jobsPerBatch+1)",
			"make(chan result, jobsPerBatch)", "make(chan result, jobsPerBatch+2)",
		).Replace(original), "Run", 3, 3, 4, 5},
		{"idle", cpuPoolTestReplace(t, original, "jobsPerBatch = 3", "jobsPerBatch = 0"), "Run", 2, 0, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := checkedCPUPoolPackage(t, fs, imp, tc.goText)
			got, ok := bindFixedCPUPool(cc, p)
			if !ok || got.run == nil || got.run.Name() != tc.runName || got.batches != 2 ||
				got.workers != tc.workers || got.jobs != tc.jobs || got.capIn != tc.cIn || got.capOut != tc.cOut ||
				got.worker == nil || got.work.function == nil || got.work.maxSteps == 0 || got.output == nil {
				t.Fatalf("unexpected proof (accepted=%v): %+v", ok, got)
			}
		})
	}
	p := checkedCPUPoolPackage(t, fs, imp, original)
	if _, ok := bindFixedCPUPool(&Compiler{}, p); ok {
		t.Fatal("accepted without verified standard sync")
	}
}

func TestBindFixedCPUPoolRejectsActualSourceMutations(t *testing.T) {
	fs := token.NewFileSet()
	imp := importer.ForCompiler(fs, "source", nil)
	cc := &Compiler{stockSync: true}
	var recipes struct {
		Base    string
		Hash    string `json:"base_sha256"`
		Mutants []struct {
			Case, Old, New string
			Hash           string `json:"mutated_sha256"`
		}
	}
	if err := json.Unmarshal([]byte(cpuPoolTestFile(t, "mutants.json")), &recipes); err != nil {
		t.Fatal(err)
	}
	original := cpuPoolTestFile(t, recipes.Base)
	if fmt.Sprintf("%x", sha256.Sum256([]byte(original))) != recipes.Hash || len(recipes.Mutants) != 12 {
		t.Fatal("binder negatives lost exact source provenance")
	}
	for _, it := range recipes.Mutants {
		t.Run(it.Case, func(t *testing.T) {
			text := cpuPoolTestReplace(t, original, it.Old, it.New)
			if fmt.Sprintf("%x", sha256.Sum256([]byte(text))) != it.Hash {
				t.Fatal("negative source drift")
			}
			p := checkedCPUPoolPackage(t, fs, imp, text)
			if _, ok := bindFixedCPUPool(cc, p); ok {
				t.Fatal("admitted an invalid typed worker/queue shape")
			}
		})
	}
	for _, row := range []struct{ name, old, new string }{
		{"no join", "\twg.Wait()\n", ""},
		{"wrong affine ID scale", "batch*jobsPerBatch + k", "batch*(jobsPerBatch-1) + k"},
		{"wrong drain count", "for range jobsPerBatch {", "for range jobsPerBatch - 1 {"},
		{"wrong result key", "result{id: id,", "result{id: id+1,"},
		{"go directive", "func work(seed", "//go:noinline\nfunc work(seed"},
		{"bidirectional job handle", "jobs <-chan int", "jobs chan int"},
		{"shadowed close", "\tclose(jobs)", "\tclose := func(chan int) {}\n\tclose(jobs)"},
		{"no workers", "workers      = 2", "workers      = 0"},
		{"public constant", "const (", "const Public = 2\nconst ("},

		{"large source expression", "return x | 1", "return x | (0" + strings.Repeat(" | 0", 520) + ")"},
		{"large static shift expression", "x >> 1", "x >> (1" + strings.Repeat(" + 0", 520) + ")"},
	} {
		t.Run(row.name, func(t *testing.T) {
			p := checkedCPUPoolPackage(t, fs, imp, cpuPoolTestReplace(t, original, row.old, row.new))
			if _, ok := bindFixedCPUPool(cc, p); ok {
				t.Fatal("proved an invalid protocol")
			}
		})
	}
}

func TestFixedCPUPoolScopeCostAndAPI(t *testing.T) {
	fs := token.NewFileSet()
	imp := importer.ForCompiler(fs, "source", nil)
	c := &Compiler{stockSync: true}
	original := cpuPoolTestFile(t, "recurrence.go.in")
	name := strings.NewReplacer(
		"type result struct", "type Exported struct",
		"results chan<- result", "results chan<- Exported",
		"results <- result{", "results <- Exported{",
		"make(chan result,", "make(chan Exported,",
	).Replace(original)
	p := checkedCPUPoolPackage(t, fs, imp, name)
	if _, ok := bindFixedCPUPool(c, p); ok {
		t.Fatal("accepted a public type the pool adapter would suppress")
	}

	// Each native job remains bounded, but the product over all IDs isn't.
	many := strings.NewReplacer("jobsPerBatch = 3", "jobsPerBatch = 128",
		"range 7 {", "range 1024 {").Replace(original)
	p = checkedCPUPoolPackage(t, fs, imp, many)
	var work *ast.FuncDecl
	for _, d := range p.Files[0].Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "work" {
			work = fn
		}
	}
	if work == nil {
		t.Fatal("missing pure helper")
	}
	job, ok := proveBoundedCPUJob(p.Info, work)
	if !ok || job.maxSteps <= maxCPUPoolWork/256 {
		t.Fatalf("expected a separately admissible job exceeding the aggregate limit: %+v", job)
	}
	if _, ok := bindFixedCPUPool(c, p); ok {
		t.Fatal("accepted job-count times work above the pool budget")
	}
	const perJob = maxCPUPoolWork / 1024
	if !cpuPoolWorkFits(perJob, 8, 128) || cpuPoolWorkFits(perJob+1, 8, 128) {
		t.Fatal("aggregate CPU budget inclusive boundary drift")
	}
}

func TestFixedCPUPoolEmitterClosesBeforeFailedLaunchUnwind(t *testing.T) {
	// Source-only control: don't exhaust resources or force real OS failure.
	fs := token.NewFileSet()
	imp := importer.ForCompiler(fs, "source", nil)
	c := &Compiler{stockSync: true}
	p := checkedCPUPoolPackage(t, fs, imp, cpuPoolTestFile(t, "recurrence.go.in"))
	plan, ok := bindFixedCPUPool(c, p)
	if !ok {
		t.Fatal("positive worker source did not bind")
	}
	code := (fixedCPUPoolEmission{plan}).render(c)
	const spawn = "std::thread::Builder::new().spawn_scoped(_g_scope, move || {"
	const cleanup = "if let Err(_g_err) = _g_spawn {\n                _g_jobs.close();\n                panic!("
	a, b, c0 := strings.Index(code, spawn), strings.Index(code, cleanup), strings.Index(code, "for _g_batch")
	if a < 0 || b <= a || c0 <= b || strings.Count(code, "_g_jobs.close();") != 2 {
		t.Fatalf("spawn-before-submit cleanup path missing from the ordinary emitted function:\n%s", code)
	}
}
