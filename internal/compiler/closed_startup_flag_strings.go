package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"path/filepath"
)

type preparedFlagStringsBinding struct {
	pkg *Package
	file *ast.File
	spec *ast.ImportSpec
	prefix map[*ast.CallExpr]bool
	bytes map[*ast.CallExpr]byte
	repeat *checkedBoundedStringRepeat
}

// The flag parser needs byte offsets, not character positions. Only this
// exact direct stock operation and a checked byte literal use the native
// leaf, preserving negative results and arbitrary Go string bytes.
func nativeFlagStringIndexByte(p *Package, n *ast.CallExpr, fn *types.Func) (byte,bool) {
	if p==nil || n==nil || fn==nil || fn.Pkg()==nil || fn.Pkg().Path()!="strings" ||
		fn.Pkg().Scope().Lookup("IndexByte")!=fn || fn.Name()!="IndexByte" ||
		n.Ellipsis.IsValid() || len(n.Args)!=2 {
		return 0,false
	}
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()!=nil || !readOnlyReflectSignature(sig,
		[]types.Type{types.Typ[types.String],types.Typ[types.Byte]},[]types.Type{types.Typ[types.Int]}) {
		return 0,false
	}
	if v:=p.Info.Types[n.Args[1]].Value; v!=nil && v.Kind()==constant.Int {
		b,converted:=constant.Uint64Val(v)
		return byte(b),converted && b<=255
	}
	return 0,false
}

func planFlagStringsBinding(p *Package, file *ast.File, spec *ast.ImportSpec, reflect *joinedReflectRecordBinding) *preparedFlagStringsBinding {
	if p==nil || reflect==nil || reflect.pkg!=p || reflect.file!=file || file==nil || spec==nil ||
		reflect.writable==nil || reflect.writable.root==nil || reflect.metadata==nil {
		return nil
	}
	binding:=startupBuilderBinding(p,spec)
	if binding==nil || binding.Pkg()!=p.Type {
		return nil
	}
	found:=false
	for _,im:=range file.Imports {
		found=found || im==spec
	}
	if !found {
		return nil
	}
	parents:=parentNodes(file)
	out:=&preparedFlagStringsBinding{pkg:p,file:file,spec:spec,
		prefix:map[*ast.CallExpr]bool{}, bytes:map[*ast.CallExpr]byte{}}
	var builder *types.Var
	var owner *ast.FuncDecl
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
		d:=startupBuilderFrame(s,parents)
		if d==nil || d.Body==nil || d.Body.Lbrace>=s.Pos() || s.End()>d.Body.Rbrace {
			return nil
		}
		obj:=p.Info.Uses[s.Sel]
		if obj==nil || obj.Pkg()!=binding.Imported() || binding.Imported().Scope().Lookup(obj.Name())!=obj {
			return nil
		}
		switch declared:=obj.(type) {
		case *types.TypeName:
			init,_:=parents[reflectRecordOuter(s,parents)].(*ast.ValueSpec)
			if declared.Name()!="Builder" || init==nil || ast.Unparen(init.Type)!=s || len(init.Names)!=1 || len(init.Values)!=0 ||
				reflect.metadata.bodies[d]==nil || builder!=nil || owner!=nil && owner!=d {
				return nil
			}
			builder,_=p.Info.Defs[init.Names[0]].(*types.Var)
			if builder==nil || !types.Identical(builder.Type(),declared.Type()) {
				return nil
			}
			owner=d
		case *types.Func:
			call,_:=parents[reflectRecordOuter(s,parents)].(*ast.CallExpr)
			if call==nil || ast.Unparen(call.Fun)!=s {
				return nil
			}
			switch declared.Name() {
			case "HasPrefix":
				if d!=reflect.writable.root.decl || !startupScalarStringCall(p,call,declared) {
					return nil
				}
				out.prefix[call]=true
			case "IndexByte":
				b,ok:=nativeFlagStringIndexByte(p,call,declared)
				if d!=reflect.writable.root.decl || !ok {
					return nil
				}
				out.bytes[call]=b
			case "Repeat":
				if reflect.metadata.bodies[d]==nil || out.repeat!=nil || owner!=nil && owner!=d {
					return nil
				}
				out.repeat=proveBoundedReflectBuilderRepeat(p,reflect.metadata,d,call,binding)
				if out.repeat==nil {
					return nil
				}
				owner=d
			default:
				return nil
			}
		default:
			return nil
		}
		discharged++
	}
	if builder==nil || out.repeat==nil || out.repeat.builder!=builder {
		return nil
	}
	for _, use:=range p.Info.Uses {
		if use==binding {
			discharged--
		}
	}
	if discharged!=0 {
		return nil
	}
	return out
}

// The installed coordinator still needs both reflect owners and the
// legitimate init/profile boundary. This prospect does not mutate any
// plan or admit a peer binding.
func (c *Compiler) prepareFlagStringsBinding(p *Package, file *ast.File, index int, spec *ast.ImportSpec,
	reflect *joinedReflectRecordBinding) *preparedFlagStringsBinding {
	if c==nil || p==nil || file==nil || spec==nil || c.pkgs["strings"]!=nil || !c.stockStringByte || c.rustLayout!=nil ||
		c.stdlibCallAudit!=nil || c.heapProfileName!=heapMode || c.heapClasses=="" ||
		!filepath.IsAbs(c.heapGoRoot) || !c.explicitInitSelectedFile(p,index,file) ||
		!pinnedStartupScalarStringSources(c.heapGoRoot) {
		return nil
	}
	return planFlagStringsBinding(p,file,spec,reflect)
}

func (e Emitter) renderFlagIndexByte(q *preparedFlagStringsBinding, n *ast.CallExpr) string {
	if q==nil || q.pkg!=e.p || !e.production() {
		return ""
	}
	sep,ok:=q.bytes[n]
	if !ok {
		return ""
	}
	// Needle has no runtime effects. The host string still evaluates
	// once at its original call, preserving all byte offsets.
	// The ordinary go_string runtime is present in every crate.
	return "("+e.eval(n.Args[0],types.Typ[types.String])+").bytes().iter().position(|&b| b == "+
		fmt.Sprintf("0x%02xu8).map_or(-1i64, |i| i as i64)",sep)
}
