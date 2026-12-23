package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedUTCCalendarControl(t *testing.T, files ...string) (*Compiler, *Package) {
	t.Helper()
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, s := range files {
		f, err := parser.ParseFile(fset, "", s, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, f)
	}
	const path = "example.test/calendarflow"
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default()}
	typed, err := cfg.Check(path, fset, parsed, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: typed.Name()}, Type: typed, Info: info, Files: parsed}
	return &Compiler{fs: fset, stockWorkerTime: true, pkgs: map[string]*Package{path: p}}, p
}

func TestClosedUTCCalendarRequiresUnchangedClosedInputs(t *testing.T) {
	cases := []struct{ name, body string }{
		{"dynamic constructor", `func probe(year int) bool {
	a := time.Date(year, time.February, 1, 2, 3, 4, 0, time.UTC)
	b := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return a.Equal(b)
}`},
		{"external UTC assignment", `func probe() bool {
	time.UTC = time.FixedZone("fixed", 3600)
	a := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return a.Equal(a)
}`},
		{"value escape", `func probe() any {
	t := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return t
}`},
		{"ambient zone", `func probe() bool {
	a := time.Date(2000, 2, 1, 2, 3, 4, 0, time.Local)
	b := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return a.Equal(b)
}`},
		{"location identity", `func probe() bool {
	fixed := time.FixedZone("fixed", 3600)
	a := time.Date(2000, 2, 1, 2, 3, 4, 0, fixed)
	return a.Equal(a) && fixed == time.UTC
}`},
		{"unproved offset rebind", `func probe(offset int) bool {
	seconds := int(time.Hour.Seconds())
	seconds = offset
	fixed := time.FixedZone("fixed", seconds)
	a := time.Date(2000, 2, 1, 2, 3, 4, 0, fixed)
	b := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return a.Equal(b)
}`},
		{"unproved method surface", `func probe() int {
	t := time.Date(2000, 2, 1, 2, 3, 4, 0, time.UTC)
	return t.YearDay()
}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Compiler type-graph inspection only. None of these functions is invoked.
			c, _ := typedUTCCalendarControl(t, "package main\nimport \"time\"\n"+tc.body)
			if c.planClosedUTCCalendar() != nil {
				t.Fatal("unproved fixed-zone value or opaque stock use admitted")
			}
		})
	}
}

func TestClosedUTCCalendarCarriesFixedZoneInstants(t *testing.T) {
	c, pkg := typedUTCCalendarControl(t, `package main

import clock "time"

func probe() bool {
	seconds := int((8 * clock.Hour).Seconds())
	fixed := clock.FixedZone("Beijing Time", seconds)
	wall := clock.Date(2009, 1, 1, 20, 0, 0, 12, fixed)
	instant := clock.Date(2009, 1, 1, 12, 0, 0, 12, clock.UTC)
	return wall.Equal(instant)
}
`)
	plan := c.planClosedUTCCalendar()
	if plan == nil || len(plan.imports) != 1 || len(plan.sites) != 5 {
		t.Fatalf("no exact by-value fixed-zone instant plan: %+v", plan)
	}
	if c.plannedFrontendFeatureFor(plannedByteCapacity, nil) != nil {
		t.Fatal("a typed probe alone enabled capacity validation")
	}
	c.closedUTCCalendar = plan
	fence := c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
	if fence == nil || fence.label != "closed fixed-zone calendar" {
		t.Fatal("selected stock calendar lost the existing capacity guard")
	}
	e := Emitter{c: c, p: pkg}
	var wallSeconds, utcSeconds int64
	checks := 0
	for call, site := range plan.sites {
		got := e.closedUTCCalendarCall(call)
		switch {
		case site.seconds != nil:
			if got != "28800i64" {
				t.Fatalf("whole-second signed result: %s", got)
			}
			checks++
		case site.fixed != nil:
			if site.fixed.label != "Beijing Time" ||
				!strings.Contains(got, "Zone::fixed(" + rustByteLiteral("Beijing Time") + ", ") ||
				strings.Count(got, name("seconds")) != 1 {
				t.Fatalf("fixed label or live typed offset missing: %s", got)
			}
			checks++
		case site.method == "equal":
			if !strings.Contains(got, ").equal(") ||
				strings.Count(got, name("wall")) != 1 || strings.Count(got, name("instant")) != 1 {
				t.Fatalf("exact independent receiver/argument missing: %s", got)
			}
			checks++
		case site.location != nil:
			if site.date[6] != 12 || !strings.Contains(got, "12i64, ") {
				t.Fatalf("nanosecond operand missing: %s", got)
			}
			if site.date[3] == 20 {
				wallSeconds = site.wallSeconds
				if strings.Count(got, name("fixed")) != 1 {
					t.Fatalf("fixed wall date lost original zone: %s", got)
				}
			} else {
				utcSeconds = site.wallSeconds
				if !strings.Contains(got, "Zone::utc()") {
					t.Fatalf("canonical UTC date lost identity: %s", got)
				}
			}
			checks++
		}
	}
	if checks != 5 || wallSeconds-utcSeconds != 28800 {
		t.Fatalf("civil offset inputs collapsed: %d, %d, %d", checks, wallSeconds, utcSeconds)
	}
}

func TestSelectedExampleRetainsUnreadNilIntChannel(t *testing.T) {
	c, p := typedUTCCalendarControl(t, `package examples

import "time"

var spare chan int

func observe() bool {
	a := time.Date(2009, 1, 1, 12, 0, 0, 0, time.UTC)
	return a.Equal(a)
}
`)
	c.stdoutExampleSelection = true
	c.testOnly = map[string]bool{p.ImportPath: true}
	c.closedUTCCalendar = c.planClosedUTCCalendar()
	if c.closedUTCCalendar == nil {
		t.Fatal("typed admission lost the ordinary closed calendar control")
	}
	e := Emitter{c: c, p: p, test: true}
	spec := p.Files[0].Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
	if got := e.dormantExampleNilIntChannel(spec); !strings.Contains(got, "static g_spare: Option<()> = None;") {
		t.Fatalf("one typed unread channel must retain its nil zero value: %s", got)
	}
	ref := ast.NewIdent("spare")
	p.Info.Uses[ref] = p.Info.Defs[spec.Names[0]]
	if got := e.dormantExampleNilIntChannel(spec); got != "" {
		t.Fatal("one remaining typed use must not use the inert channel representation")
	}
	delete(p.Info.Uses, ref)
	c.stdoutExampleSelection = false
	if got := e.dormantExampleNilIntChannel(spec); got != "" {
		t.Fatal("normal package compilation must not activate the example-only retention")
	}
}
