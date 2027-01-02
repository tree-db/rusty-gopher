package compiler

import (
	"fmt"
	"go/types"
	"reflect"
	"strings"
)

// An ordinary startup plan schedules only the actual already prepared
// stock actions and local source owners. It is not an imported-package
// startup grant and says nothing about unrepresented stock effects.
// In particular, it does not require archive-task inspection for an
// ordinary source command or change the separate archived/capsule routes.
type typedIROrdinaryStartupActionBinding struct {
	action typedIRStockStartupAction
	owner  *types.Package
	due    []IRPackageID
}

type typedIROrdinaryStartupStep struct {
	source      IRPackageID // local source step; zero for a stock action
	actionIndex int         // -1 for local source step
}

type typedIROrdinaryStartupPlan struct {
	program  *IRProgram
	planner  *typedIRInterfacePlanner
	stock    *preparedTypedIRStock
	bindings []typedIROrdinaryStartupActionBinding
	steps    []typedIROrdinaryStartupStep
}

func typedIROrdinaryStartupSameAction(a, b typedIRStockStartupAction) bool {
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	return x.IsValid() && y.IsValid() && x.Kind() == reflect.Pointer && y.Kind() == reflect.Pointer &&
		!x.IsNil() && !y.IsNil() && x.Type() == y.Type() && x.Pointer() == y.Pointer()
}

// Rejoin an existing action's own canonical receipt. Some represented
// transitive owners, such as iter, need the same selected export importer
// completion rather than a synthetic local import or package-path waiver.
func typedIROrdinaryStartupActionOwner(p *IRProgram, q *typedIRInterfacePlanner, action typedIRStockStartupAction) (*types.Package, error) {
	if p == nil || p.Compiler == nil || p.Compiler.ext == nil || p.StockProfile == nil ||
		q == nil || q.program != p || q.stock == nil || !q.stock.matches(p, q) || action == nil {
		return nil, fmt.Errorf("missing actual prepared ordinary startup owner")
	}
	owner, err := action.startupOwner(p, q)
	if err != nil {
		return nil, err
	}
	if owner == nil || !owner.Complete() || p.packageIDs[owner] != 0 || !p.StockPaths[owner.Path()] {
		return nil, fmt.Errorf("different actual canonical ordinary startup owner")
	}
	path := owner.Path()
	selected, ok := p.StockProfile.packages[path]
	if !ok || selected.ImportPath != path || selected.Name != owner.Name() || !selected.Standard || !selected.Goroot ||
		selected.ForTest != "" || selected.Export == "" {
		return nil, fmt.Errorf("different actual selected ordinary startup owner: %s", path)
	}
	actual, err := q.actualStockPackage(path)
	if err != nil {
		return nil, err
	}
	if actual != nil && actual != owner {
		return nil, fmt.Errorf("conflicting actual ordinary startup owner: %s", path)
	}
	canonical, err := p.Compiler.ext.Import(path)
	if err != nil {
		return nil, err
	}
	if canonical != owner {
		return nil, fmt.Errorf("different canonical ordinary startup export: %s", path)
	}
	return owner, nil
}

// The caller has already executed the existing common action
// revalidators before choosing the ordinary or archived route. This
// function independently rejoins the same actual registry pointer set
// and each action's authenticated owner, then computes the former
// first-due schedule without rendering any Rust or changing ownership.
func prepareTypedIROrdinaryStartupPlan(p *IRProgram, q *typedIRInterfacePlanner, actions []typedIRStockStartupAction) (*typedIROrdinaryStartupPlan, error) {
	if p == nil || p.archiveSource != nil || p.dependencyCapsuleInput != nil {
		return nil, fmt.Errorf("different ordinary startup plan route")
	}
	plan := &typedIROrdinaryStartupPlan{program: p, planner: q}
	var actual []typedIRStockStartupAction
	if q != nil && q.stock != nil {
		plan.stock = q.stock
		if !plan.stock.matches(p, q) {
			return nil, fmt.Errorf("different prepared stock initialization owner")
		}
		actual = plan.stock.initializationActions()
	}
	if len(actual) != len(actions) {
		return nil, fmt.Errorf("different actual prepared ordinary startup action set")
	}
	ownerSet := map[*types.Package]bool{}
	for i, action := range actions {
		if !typedIROrdinaryStartupSameAction(actual[i], action) {
			return nil, fmt.Errorf("different exact prepared ordinary startup action")
		}
		owner, err := typedIROrdinaryStartupActionOwner(p, q, action)
		if err != nil {
			return nil, err
		}
		if ownerSet[owner] {
			return nil, fmt.Errorf("duplicate actual ordinary startup owner: %s", owner.Path())
		}
		ownerSet[owner] = true
		plan.bindings = append(plan.bindings, typedIROrdinaryStartupActionBinding{action: action, owner: owner})
	}
	done := make([]bool, len(actions))
	seen := map[IRPackageID]bool{}
	for _, id := range p.InitPackages {
		if id == 0 || int(id) >= len(p.Packages) || p.Packages[id].ID != id || seen[id] {
			return nil, fmt.Errorf("invalid typed initialization package")
		}
		seen[id] = true
		for j, action := range actions {
			if !action.dueFor(id) {
				continue
			}
			plan.bindings[j].due = append(plan.bindings[j].due, id)
			if done[j] {
				continue
			}
			plan.steps = append(plan.steps, typedIROrdinaryStartupStep{actionIndex: j})
			done[j] = true
		}
		plan.steps = append(plan.steps, typedIROrdinaryStartupStep{source: id, actionIndex: -1})
	}
	for _, emitted := range done {
		if !emitted {
			return nil, fmt.Errorf("prepared stock initialization has no actual source dependency boundary")
		}
	}
	return plan, nil
}

// The plan lifetime is one selected emission transaction. Reconstruct
// the exact pointer/owner/due/step census before rendering, without
// interpreting unresolved stock graph nodes as having no effects.
func (r *typedIROrdinaryStartupPlan) rejoin(e irRustEmitter) error {
	if r == nil || r.program != e.p || r.planner != e.interfaces {
		return fmt.Errorf("different actual ordinary startup plan transaction")
	}
	if (e.interfaces == nil && r.stock != nil) || (e.interfaces != nil && r.stock != e.interfaces.stock) {
		return fmt.Errorf("different actual ordinary startup stock transaction")
	}
	actions := make([]typedIRStockStartupAction, 0, len(r.bindings))
	for _, binding := range r.bindings {
		actions = append(actions, binding.action)
	}
	now, err := prepareTypedIROrdinaryStartupPlan(e.p, e.interfaces, actions)
	if err != nil {
		return err
	}
	if now.stock != r.stock || len(now.bindings) != len(r.bindings) || !reflect.DeepEqual(now.steps, r.steps) {
		return fmt.Errorf("different actual ordinary startup plan steps")
	}
	for j, binding := range r.bindings {
		want := now.bindings[j]
		if !typedIROrdinaryStartupSameAction(binding.action, want.action) || binding.owner != want.owner ||
			!reflect.DeepEqual(binding.due, want.due) {
			return fmt.Errorf("different actual ordinary startup action binding")
		}
	}
	return nil
}

func (r *typedIROrdinaryStartupPlan) render(e irRustEmitter, root *strings.Builder) error {
	if root == nil {
		return fmt.Errorf("missing ordinary startup output")
	}
	if err := r.rejoin(e); err != nil {
		return err
	}
	for _, step := range r.steps {
		if step.source != 0 {
			// Use the unchanged local source initializer renderer.
			if err := e.writeSourcePackageInitializer(root, step.source); err != nil {
				return err
			}
			continue
		}
		code, err := r.bindings[step.actionIndex].action.startupCode(e)
		if err != nil {
			return err
		}
		if strings.TrimSpace(code) == "" || !strings.HasSuffix(code, "\n") {
			return fmt.Errorf("malformed prepared stock initialization statement")
		}
		root.WriteString(code)
	}
	return nil
}
