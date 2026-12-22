package compiler

import "go/ast"

// An ownership plan for one exact pure source boundary. Nothing here
// marks the import or emits a Rust handle. The eventual activation must
// additionally install every checked role together with the matching
// runtime; a partial typed census is never itself enough.
type borrowedProcessBindingPlan struct {
	binding *sealedProcessOSBinding
	fields  map[*ast.SelectorExpr]borrowedProcessFieldUse
}

func (c *Compiler) planBorrowedProcessBinding(p *Package, file *ast.File, spec *ast.ImportSpec, other []processOSClaim) *borrowedProcessBindingPlan {
	if p == nil || file == nil || spec == nil {
		return nil
	}
	binding := testImportObject(p, spec)
	if binding == nil {
		return nil
	}
	uses := borrowedProcessFieldUses(p, file)
	fields := make(map[*ast.SelectorExpr]borrowedProcessFieldUse, len(uses))
	claims := append([]processOSClaim(nil), other...)
	for s, field := range uses {
		if field.qualifier != binding {
			continue
		}
		var role processOSRole
		switch field.role {
		case borrowedProcessStdin:
			role = processOSStdin
		case borrowedProcessStdout:
			role = processOSStdout
		case borrowedProcessStderr:
			role = processOSStderr
		default:
			return nil
		}
		claims = append(claims, processOSClaim{selector: s, role: role})
		fields[s] = field
	}
	if len(fields) == 0 {
		return nil
	}
	checked := c.sealProcessOSBinding(p, file, spec, claims)
	if checked == nil {
		return nil
	}
	return &borrowedProcessBindingPlan{binding: checked, fields: fields}
}
