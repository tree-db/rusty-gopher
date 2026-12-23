package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
)

type preparedBinaryOperatorStrings struct {
	compiler *Compiler
	root string
	binding *types.PkgName
	pkg *Package
	file *ast.File
	spec *ast.ImportSpec
	binary *ordinaryBinaryAnyPlan
	repeat *checkedBoundedStringRepeat
	splits map[*ast.CallExpr]*ast.FuncLit
}

func originalBinarySplitLiteral(p *Package, call *ast.CallExpr, parents map[ast.Node]ast.Node,
	binary *ordinaryBinaryAnyPlan) *ast.FuncLit {
	if p==nil || binary==nil || binary.pkg!=p {
		return nil
	}
	for n:=parents[call]; n!=nil; n=parents[n] {
		switch q:=n.(type) {
		case *ast.GoStmt,*ast.DeferStmt,*ast.FuncDecl:
			return nil
		case *ast.FuncLit:
			host:=reflectRecordOuter(q,parents)
			outer,_:=parents[host].(*ast.CallExpr)
			if outer==nil || !ordinaryBinaryAnySyncCall(parents,outer) {
				return nil
			}
			head,_:=ast.Unparen(outer.Fun).(*ast.Ident)
			if head==nil || p.Info.Uses[head]!=binary.fn {
				return nil
			}
			for i,a:=range binary.calls[outer] {
				if a.lit==q && i+2<len(outer.Args) && ast.Unparen(outer.Args[i+2])==q {
					return q
				}
			}
			return nil
		}
	}
	return nil
}

// A guarded Repeat and the already checked, purely synchronous binary
// string closure may jointly own one strings binding. Do not use their
// proof for a different file or for arbitrary literal/indirect invocation.
func (c *Compiler) planBinaryOperatorStrings(p *Package, file *ast.File, im *ast.ImportSpec,
	binary *ordinaryBinaryAnyPlan) *preparedBinaryOperatorStrings {
	if c==nil || p==nil || p.Info==nil || file==nil || im==nil || binary==nil || binary.pkg!=p || p.ForTest!="" {
		return nil
	}
	binding:=startupBuilderBinding(p,im)
	if binding==nil || binding.Pkg()!=p.Type {
		return nil
	}
	member,hasSpec:=false,false
	for _,f:=range p.Files { member=member || f==file }
	for _,i:=range file.Imports { hasSpec=hasSpec || i==im }
	if !member || !hasSpec {
		return nil
	}
	out:=&preparedBinaryOperatorStrings{pkg:p,file:file,spec:im,binary:binary,splits:map[*ast.CallExpr]*ast.FuncLit{}}
	parents:=parentNodes(file)
	discharged:=0
	for n:=range ast.Preorder(file) {
		id,_:=n.(*ast.Ident)
		if id==nil || p.Info.Uses[id]!=binding {
			continue
		}
		s,_:=parents[reflectRecordOuter(id,parents)].(*ast.SelectorExpr)
		if s==nil || ast.Unparen(s.X)!=id || p.Info.Selections[s]!=nil {
			return nil
		}
		f,_:=p.Info.Uses[s.Sel].(*types.Func)
		call,_:=parents[reflectRecordOuter(s,parents)].(*ast.CallExpr)
		if call==nil || ast.Unparen(call.Fun)!=s || call.Ellipsis.IsValid() || len(call.Args)!=2 ||
			f==nil || f.Pkg()!=binding.Imported() || f.Pkg().Scope().Lookup(f.Name())!=f {
			return nil
		}
		switch f.Name() {
		case "Repeat":
			if out.repeat!=nil {
				return nil
			}
			e:=Emitter{c:c,p:p}
			out.repeat=e.proveBoundedFloatStringRepeat(startupBuilderFrame(call,parents),call,binding)
			if out.repeat==nil {
				return nil
			}
		case "Split":
			if stringPartitionFor(f)!=stringSplit {
				return nil
			}
			lit:=originalBinarySplitLiteral(p,call,parents,binary)
			if lit==nil {
				return nil
			}
			sig,_:=p.Info.TypeOf(lit).(*types.Signature)
			if sig==nil || sig.Params().Len()!=2 ||
				!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String]) ||
				!types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]) {
				return nil
			}
			out.splits[call]=lit
		default:
			return nil
		}
		discharged++
	}
	for _,use:=range p.Info.Uses {
		if use==binding { discharged-- }
	}
	if discharged!=0 || out.repeat==nil || len(out.splits)==0 {
		return nil
	}
	return out
}

func (c *Compiler) prepareBinaryOperatorStrings(p *Package, file *ast.File, index int, im *ast.ImportSpec,
	binary *ordinaryBinaryAnyPlan) *preparedBinaryOperatorStrings {
	if c==nil || p==nil || file==nil || im==nil || c.pkgs["strings"]!=nil || !c.stockStringByte ||
		c.rustLayout!=nil || c.stdlibCallAudit!=nil || c.heapProfileName!=heapMode || c.heapClasses=="" ||
		!filepath.IsAbs(c.heapGoRoot) || !c.explicitInitSelectedFile(p,index,file) ||
		!pinnedStartupScalarStringSources(c.heapGoRoot) {
		return nil
	}
	q:=c.planBinaryOperatorStrings(p,file,im,binary)
	if q!=nil{q.compiler,q.root,q.binding=c,c.heapGoRoot,checkedInitImport(p,im)}
	return q
}
