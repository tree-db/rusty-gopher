package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const ordinaryAnyRustType = "crate::go_closed_any::ScalarAny"

type ordinaryAnyArm struct {
	clause   *ast.CaseClause
	binding  *types.Var
	patterns []string
	unbox    bool
}
type ordinaryAnySwitch struct {
	source      ast.Expr
	arms        []ordinaryAnyArm
	collections bool
}

func planOrdinaryAnySwitch(info *types.Info, s *ast.TypeSwitchStmt) *ordinaryAnySwitch {
	return planOrdinaryAnySwitchShape(info, s, false)
}

func planOrdinaryAnySwitchShape(info *types.Info, s *ast.TypeSwitchStmt, allowCollections bool) *ordinaryAnySwitch {
	return planOrdinaryAnySwitchPayloads(info, s, allowCollections, ordinaryAnyPayloadRoles{})
}

func planOrdinaryAnySwitchPayloads(info *types.Info, s *ast.TypeSwitchStmt, allowCollections bool, roles ordinaryAnyPayloadRoles) *ordinaryAnySwitch {
	var expression ast.Expr
	binds := false
	switch a := s.Assign.(type) {
	case *ast.ExprStmt:
		expression = a.X
	case *ast.AssignStmt:
		if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil
		}
		binds, expression = true, a.Rhs[0]
	default:
		return nil
	}
	assertion, _ := ast.Unparen(expression).(*ast.TypeAssertExpr)
	if assertion == nil || assertion.Type != nil || !exactRecursiveEmptyInterface(info.TypeOf(assertion.X)) {
		return nil
	}
	plan := &ordinaryAnySwitch{source: assertion.X}
	for _, item := range s.Body.List {
		clause := item.(*ast.CaseClause)
		arm := ordinaryAnyArm{clause: clause}
		if binds {
			arm.binding, _ = info.Implicits[clause].(*types.Var)
			if arm.binding == nil {
				return nil
			}
		}
		for _, x := range clause.List {
			if _, nilCase := info.Types[x].Type.(*types.Basic); nilCase && info.Types[x].IsNil() {
				arm.patterns = append(arm.patterns, ordinaryAnyRustType+"::Nil")
				continue
			}
			tag := recursiveAnyScalarTag(info.TypeOf(x))
			if allowCollections && roles.pull != nil && roles.pull.cases[clause] && roles.pull.typeIs(info.TypeOf(x)) {
				tag = "OwnedPull"
				plan.collections = true
			}
			if allowCollections && roles.vmCallArm == clause && ordinaryVMCallArray(info.TypeOf(x)) {
				tag = "VMCall"
				plan.collections = true
			}
			if tag == "" && allowCollections {
				tag = ordinaryAnyDataTag(info.TypeOf(x))
				if tag == "" {
					tag = roles.tag(info.TypeOf(x))
				}
				plan.collections = plan.collections || tag != ""
			}
			if tag == "" || !info.Types[x].IsType() {
				return nil
			}
			if arm.binding != nil && len(clause.List) == 1 {
				if !types.Identical(arm.binding.Type(), info.TypeOf(x)) {
					return nil
				}
				arm.patterns = append(arm.patterns, ordinaryAnyRustType+"::"+tag+"(_g_case_value)")
				arm.unbox = true
			} else {
				arm.patterns = append(arm.patterns, ordinaryAnyRustType+"::"+tag+"(_)")
			}
		}
		plan.arms = append(plan.arms, arm)
	}
	return plan
}

// Phase-one opt-in is by typed ordinary switch, not by source path,
// function name, or a recursive-record compatibility profile.
func (c *Compiler) collectOrdinaryAnyPackages() {
	if p := c.sealedNominal; p != nil {
		c.ordinaryAnyPackages = p.packages
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			if strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Body == nil {
					continue
				}
				for _, stmt := range f.Body.List {
					sw, _ := stmt.(*ast.TypeSwitchStmt)
					if sw == nil {
						continue
					}
					plan := planOrdinaryAnySwitch(p.Info, sw)
					if plan == nil && f.Type.TypeParams == nil && !c.recursiveScalarAny && c.closedPackageInit == nil && c.stdlibCallAudit == nil {
						plan = planOrdinaryAnySwitchShape(p.Info, sw, true)
						if plan != nil && plan.collections {
							if c.ordinaryAnyCollectionPackages == nil {
								c.ordinaryAnyCollectionPackages = map[*types.Package]bool{}
							}
							c.ordinaryAnyCollectionPackages[p.Type] = true
						}
					}
					if plan == nil {
						continue
					}
					if c.ordinaryAnyPackages == nil {
						c.ordinaryAnyPackages = make(map[*types.Package]bool)
					}
					c.ordinaryAnyPackages[p.Type] = true
				}
			}
		}
	}
}

func (e Emitter) ordinaryAnyType(t types.Type) bool {
	return !e.c.recursiveScalarAny && e.c.ordinaryAnyPackages[e.p.Type] && exactRecursiveEmptyInterface(t)
}

func (e Emitter) ordinaryAnyBox(x ast.Expr, want types.Type) string {
	if !e.ordinaryAnyType(want) {
		return ""
	}
	if e.nilLiteral(x) {
		return ordinaryAnyRustType + "::Nil"
	}
	if code := e.ordinaryVMCallPacketBox(x); code != "" {
		return code
	}
	if p := e.c.sealedNominal; p != nil {
		if lit, ok := ast.Unparen(x).(*ast.CompositeLit); ok && p.sites[lit] != "" {
			return ordinaryAnyRustType + "::" + p.sites[lit] + "(" + e.eval(lit, e.p.Info.TypeOf(lit)) + ")"
		}
	}
	source := e.actualType(e.p.Info.TypeOf(x))
	if e.ordinaryAnyType(source) {
		return ""
	}
	if source != nil {
		source = types.Default(source)
		if code := e.ordinaryIteratorErrorBox(x, source); code != "" {
			return code
		}
		if code := e.ordinaryWordRecordBox(x, source); code != "" {
			return code
		}
		if tag := e.ordinaryAnyDataPayloadTag(source); tag != "" && e.ordinaryAnyCollections() {
			return ordinaryAnyRustType + "::" + tag + "(" + e.eval(x, source) + ")"
		}
		if tag := recursiveAnyScalarTag(source); tag != "" {
			return ordinaryAnyRustType + "::" + tag + "(" + e.eval(x, types.Unalias(source)) + ")"
		}
	}
	e.reject(x, "ordinary closed any requires an exact supported builtin scalar or nil")
	return ""
}

func (e Emitter) ordinaryAnyTypeSwitch(s *ast.TypeSwitchStmt, ret types.Type) string {
	var plan *ordinaryAnySwitch
	if p := e.c.sealedNominal; p != nil {
		plan = p.switches[s]
	} else {
		roles := e.c.ordinaryAnyPayloadRoles(e.p.Type)
		roles.pull = e.ownedPullPlan()
		if q := e.ordinaryVMCallSitePlan(); q != nil {
			roles.vmCallArm = q.proof.arm
		}
		plan = planOrdinaryAnySwitchPayloads(e.p.Info, s, e.ordinaryAnyCollections(), roles)
	}
	if plan == nil || !e.ordinaryAnyType(e.p.Info.TypeOf(plan.source)) {
		return ""
	}
	label := fmt.Sprintf("'go_type_switch_%d", s.Pos())
	child := e
	child.loopExit = "break " + label
	var out strings.Builder
	out.WriteString(label + ": {\n")
	if s.Init != nil {
		out.WriteString(e.stmt(s.Init, ret))
	}
	out.WriteString("let _g_switch_value = " + e.eval(plan.source, nil) + ";\nmatch &_g_switch_value {\n")
	var fallback *ordinaryAnyArm
	writeBody := func(arm *ordinaryAnyArm, guarded *ast.TypeAssertExpr) {
		out.WriteString(" => {\n")
		if v := arm.binding; v != nil && v.Name() != "_" {
			if e.slots[v] {
				e.reject(arm.clause, "ordinary closed any case binding cannot be address-taken")
			}
			value := "_g_switch_value.clone()"
			if arm.unbox {
				value = "(*_g_case_value).clone()"
			}
			fmt.Fprintf(&out, "let mut %s = %s;\n", e.object(v, v.Name()), value)
		}
		armEmitter := child
		if guarded != nil {
			armEmitter.ordinaryAnyGuardedAssertion = guarded
		}
		out.WriteString(armEmitter.seq(arm.clause.Body, ret) + "},\n")
	}
	for i := range plan.arms {
		arm := &plan.arms[i]
		if len(arm.patterns) == 0 {
			fallback = arm
			continue
		}
		guarded := e.ordinaryAnyGuardedReturn(plan, arm)
		if guarded != nil {
			out.WriteString(ordinaryAnyRustType + "::" + recursiveAnyScalarTag(e.p.Info.TypeOf(guarded.Type)) + "(_g_case_value)")
		} else {
			out.WriteString(strings.Join(arm.patterns, " | "))
		}
		writeBody(arm, guarded)
	}
	out.WriteString("_")
	if fallback == nil {
		out.WriteString(" => {},\n")
	} else {
		writeBody(fallback, nil)
	}
	out.WriteString("}\n}\n")
	return out.String()
}
