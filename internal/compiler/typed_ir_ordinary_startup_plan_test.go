package compiler

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Independent copy of the previous ordinary first-due renderer, for
// byte-equivalence only. This is never called by production and never
// executes selected Go or generated Rust.
func typedIRPriorOrdinaryStartupFragment(e irRustEmitter, root *strings.Builder, actions []typedIRStockStartupAction) error {
	done := make([]bool, len(actions))
	for _, action := range actions {
		if action == nil {
			return fmt.Errorf("missing prepared stock initialization action")
		}
		if err := action.revalidate(); err != nil {
			return err
		}
	}
	for _, id := range e.p.InitPackages {
		if id == 0 || int(id) >= len(e.p.Packages) || e.p.Packages[id].ID != id {
			return fmt.Errorf("invalid typed initialization package")
		}
		for j, action := range actions {
			if done[j] || !action.dueFor(id) {
				continue
			}
			code, err := action.startupCode(e)
			if err != nil {
				return err
			}
			if strings.TrimSpace(code) == "" || !strings.HasSuffix(code, "\n") {
				return fmt.Errorf("malformed prepared stock initialization statement")
			}
			root.WriteString(code)
			done[j] = true
		}
		if err := e.writeSourcePackageInitializer(root, id); err != nil {
			return err
		}
	}
	for _, emitted := range done {
		if !emitted {
			return fmt.Errorf("prepared stock initialization has no actual source dependency boundary")
		}
	}
	return nil
}

func TestTypedIROrdinaryPreparedStartupPlanSourceEquivalence(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, true)
	for _, fixture := range []struct {
		name, body string
		actions    int
	}{
		{"existing-sort-iter", "package worker\nimport \"sort\"\nvar bias=initBias()\nfunc initBias()int{return 11}\nfunc Result()int{a:=[]int{9,3,bias,7};sort.Ints(a);return a[0]+a[len(a)-1]}\n", 1},
		{"local-only", "package worker\nvar bias=initBias()\nfunc initBias()int{return 13}\nfunc Result()int{return bias+4}\n", 0},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{
				"go.mod":           "module example.test/ordinary-startup-plan\n\ngo 1.26.3\n",
				"main.go":          "package main\nimport \"example.test/ordinary-startup-plan/worker\"\nfunc main(){println(worker.Result())}\n",
				"worker/worker.go": fixture.body,
			}
			for name, body := range files {
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			before := typedIRFlagOrdinaryTree(t, dir)
			defer func() {
				if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
					t.Fatal("different actual source bytes")
				}
			}()
			p, err := loadTypedIR(dir, ".", "omit")
			if err != nil || p == nil {
				t.Fatal("actual ordinary source", err)
			}
			q, s, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil || q == nil {
				t.Fatal("actual ordinary prepared source", err)
			}
			var actions []typedIRStockStartupAction
			if s != nil {
				actions = s.initializationActions()
			}
			if len(actions) != fixture.actions || len(p.InitPackages) != 2 || len(p.Compiler.files) != 0 {
				t.Fatal("different actual ordinary startup roster")
			}
			var prior, actual strings.Builder
			e := irRustEmitter{p: p, interfaces: q}
			if err = typedIRPriorOrdinaryStartupFragment(e, &prior, actions); err != nil {
				t.Fatal("previous ordinary source fragment", err)
			}
			if err = e.writePackageInitializers(&actual); err != nil {
				t.Fatal("new ordinary source fragment", err)
			}
			if prior.String() != actual.String() {
				t.Fatal("different exact ordinary first-due source bytes", prior.String(), actual.String())
			}
			plan, err := prepareTypedIROrdinaryStartupPlan(p, q, actions)
			if err != nil || plan == nil || len(plan.bindings) != fixture.actions || len(plan.steps) != 2+fixture.actions {
				t.Fatal("different exact explicit startup plan", err)
			}
			if fixture.actions == 1 {
				if s == nil || s.iterStartup == nil || plan.bindings[0].action != s.iterStartup || plan.bindings[0].owner == nil ||
					plan.bindings[0].owner.Path() != "iter" || len(plan.bindings[0].due) != 2 ||
					plan.steps[0] != (typedIROrdinaryStartupStep{actionIndex: 0}) {
					t.Fatal("different actual existing represented iter action")
				}
				if s.sortInts == nil || s.sortInts.revalidate(s) != nil {
					t.Fatal("different actual existing ordered consumer")
				}
			}
			reject := func(r *typedIROrdinaryStartupPlan) {
				t.Helper()
				var failed strings.Builder
				if err := r.render(e, &failed); err == nil || failed.Len() != 0 {
					t.Fatal("copied startup plan acquired output", err)
				}
			}
			copied := *plan
			copied.steps = append([]typedIROrdinaryStartupStep(nil), plan.steps...)
			copied.steps[0], copied.steps[1] = copied.steps[1], copied.steps[0]
			reject(&copied)
			controls := 1
			if fixture.actions == 1 {
				copied = *plan
				copied.bindings = append([]typedIROrdinaryStartupActionBinding(nil), plan.bindings...)
				copied.bindings[0].owner = nil
				reject(&copied)
				controls++
				copied = *plan
				copied.bindings = append([]typedIROrdinaryStartupActionBinding(nil), plan.bindings...)
				copied.bindings[0].due = append([]IRPackageID(nil), copied.bindings[0].due[1:]...)
				reject(&copied)
				controls++
				copied = *plan
				copied.bindings = append(append([]typedIROrdinaryStartupActionBinding(nil), plan.bindings...), plan.bindings[0])
				reject(&copied)
				controls++
			}
			if err = emitTypedIR(p, q); err != nil {
				t.Fatal("actual ordinary source emission", err)
			}
			root := p.Compiler.files["src/main.rs"]
			exact := "fn main() {\n" + prior.String() + fmt.Sprintf("    %s();\n}\n", e.symbol(p.Entry))
			if bytes.Count(root, []byte(exact)) != 1 {
				t.Fatal("actual emitted startup differs from prior source fragment")
			}
			if fixture.actions == 1 && bytes.Count(root, []byte("crate::go_iter_startup::initialize();")) != 1 {
				t.Fatal("different actual existing iter target action")
			}
			t.Logf("ACTUAL_ORDINARY_STARTUP_PLAN_EQUIVALENCE case=%s actions=%d local=2 steps=%d copiedRefusals=%d bytes=%d priorIdentical=true actualSource=true noNewGrant=true", fixture.name, fixture.actions, len(plan.steps), controls, len(prior.String()))
		})
	}
}

// Every already shipped startup-action family receives a same-transaction
// fragment equality comparison. Actual source-emission tests for those
// providers separately cover their existing runtime/module receipts.
func TestTypedIROrdinaryPreparedStartupExistingActionEquivalence(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, true)
	one := func(t *testing.T, files map[string]string) *IRProgram {
		dir := t.TempDir()
		for name, body := range files {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		p, err := loadTypedIR(dir, ".", "omit")
		if err != nil || p == nil {
			t.Fatal("actual selected action source", err)
		}
		return p
	}
	for _, row := range []struct {
		name    string
		owners  []string
		program func(*testing.T) *IRProgram
	}{
		{"flag", []string{"flag", "iter"}, func(t *testing.T) *IRProgram {
			root := filepath.Join(t.TempDir(), "source")
			typedIRFlagOrdinaryFixture(t, root, typedIRFlagOrdinaryMain)
			p, err := loadTypedIR(root, ".", "omit")
			if err != nil || p == nil {
				t.Fatal(err)
			}
			return p
		}},
		{"log", []string{"iter", "log"}, func(t *testing.T) *IRProgram {
			return one(t, map[string]string{"go.mod": typedIROrdinaryLogMeasuredModule, "main.go": typedIROrdinaryLogMeasuredMain})
		}},
		{"file", []string{"iter", "os"}, func(t *testing.T) *IRProgram {
			return readableStraightActualSource(t, typedIRInheritedFileNeutralOne)
		}},
		{"sync", []string{"sync"}, func(t *testing.T) *IRProgram {
			return readableStraightActualSource(t, typedIRWaitGroupFreshSource)
		}},
		{"paired", []string{"flag", "iter", "log"}, func(t *testing.T) *IRProgram {
			body := strings.Replace(typedIRMixedFlagLogNeutral, "name:=\"world\"\n if len(flag.Args())>0{name=flag.Args()[0]}", "args:=flag.Args()\n name:=\"world\"\n if len(args)>0{name=args[0]}", 1)
			return one(t, map[string]string{"go.mod": "module example.test/paired\n\ngo 1.26.3\n", "main.go": body})
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			p := row.program(t)
			q, s, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil || q == nil || s == nil {
				t.Fatal("actual selected startup action transaction", err)
			}
			actions := s.initializationActions()
			if len(actions) != len(row.owners) || len(p.Compiler.files) != 0 {
				t.Fatal("different existing action roster")
			}
			e := irRustEmitter{p: p, interfaces: q}
			var old, new strings.Builder
			if err = typedIRPriorOrdinaryStartupFragment(e, &old, actions); err != nil {
				t.Fatal("previous startup fragment", err)
			}
			if err = e.writePackageInitializers(&new); err != nil {
				t.Fatal("planned startup fragment", err)
			}
			if old.String() != new.String() {
				t.Fatal("different exact prior ordinary action/local source bytes")
			}
			plan, err := prepareTypedIROrdinaryStartupPlan(p, q, actions)
			if err != nil {
				t.Fatal(err)
			}
			owners := []string{}
			for _, binding := range plan.bindings {
				if binding.owner == nil || len(binding.due) == 0 {
					t.Fatal("missing exact action binding")
				}
				owners = append(owners, binding.owner.Path())
			}
			sort.Strings(owners)
			if !reflect.DeepEqual(owners, row.owners) || len(p.Compiler.files) != 0 {
				t.Fatal("different selected action owner roster", owners)
			}
			t.Logf("ACTUAL_ORDINARY_EXISTING_ACTION_PLAN_EQUIVALENCE case=%s owners=%v actions=%d bytes=%d priorIdentical=true noTarget=true", row.name, owners, len(actions), old.Len())
		})
	}
}
