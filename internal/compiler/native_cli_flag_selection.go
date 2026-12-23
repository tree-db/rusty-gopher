package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
)

// One shared options record has two distinct checked reflect routes: the
// parser gets live field lvalues; the original help formatter only gets
// read-only tags. Neither can be substituted for the other.
type preparedNativeCLIFlagSelection struct {
	compiler *Compiler
	position *preparedNativeCLIPositionalReflect
	binding *joinedReflectRecordBinding
	parser, formatter *ast.FuncDecl
	display *ast.CallExpr
	displayAddress *ast.UnaryExpr
}

func (c *Compiler) prepareNativeCLIFlagSelection(src *nativeCLIPositionalFlagSources) *preparedNativeCLIFlagSelection {
	if c == nil || src == nil || src.pkg == nil || src.pkg.Info == nil || src.pkg.Type == nil ||
		src.options == nil || src.call == nil || src.address == nil || src.run == nil || src.parse == nil || src.format == nil ||
		src.pkg.ForTest != "" || c.pkgs[src.pkg.ImportPath] != src.pkg || len(src.pkg.GoFiles) != len(src.pkg.Files) ||
		c.pkgs["reflect"] != nil || c.closedPackageInit != nil || c.rustLayout != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) {
		return nil
	}
	p := src.pkg
	run, parser, format := logicalDecl(p, src.run), logicalDecl(p, src.parse), logicalDecl(p, src.format)
	if run == nil || run.Body == nil || parser == nil || format == nil {
		return nil
	}
	read := planReadOnlyReflectPackage(p)
	root := planAddressableReflectRecord(p, parser)
	write := planAddressableReflectValues(root)
	fault := proveAddressableReflectFaults(write)
	if read == nil || len(read.bodies) != 1 || write == nil || fault == nil ||
		root.fn != src.parse || len(root.inputs) != 1 || read.bodies[format] == nil || len(read.calls) != 1 {
		return nil
	}
	var call *ast.CallExpr
	var addr *ast.UnaryExpr
	parents := parentNodes(run)
	for site, arg := range read.calls {
		if arg == nil || arg.function != read.bodies[format] || arg.record != root.typ ||
			site == nil || site.Ellipsis.IsValid() || len(site.Args) != 1 ||
			ast.Unparen(site.Args[0]) != arg.address || arg.address == nil || arg.address.Op != token.AND ||
			nativeInputUse(p, arg.address.X) != src.options || arg.address == src.address || site == src.call ||
			!nativeInputOwnNode(run.Body, site) || !nativeCLIPositionalTerminatingDisplay(parents, run.Body, site) ||
			!nativeCLIFlagHelpBranch(p, src.options, parents, site) ||
			call != nil {
			return nil
		}
		call, addr = site, arg.address
	}
	if call == nil || addr == nil {
		return nil
	}

	var shared *joinedReflectRecordBinding
	for i, file := range p.Files {
		if !c.explicitInitSelectedFile(p, i, file) {
			return nil
		}
		for _, im := range file.Imports {
			b := checkedInitImport(p, im)
			if b == nil || b.Imported() == nil || b.Imported().Path() != "reflect" {
				continue
			}
			if shared != nil {
				return nil
			}
			shared = planJoinedReflectRecordBinding(p, file, im, read, write)
			if shared == nil {
				return nil
			}
		}
	}
	position := prepareNativeCLIPositionalReflect(c, src, shared, fault)
	if position == nil || !pinnedReadOnlyReflectSources(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeCLIFlagSelection{c, position, shared, parser, format, call, addr}
}

func nativeCLIFlagHelpBranch(p *Package, owner *types.Var, parents map[ast.Node]ast.Node, site ast.Node) bool {
	st, _ := owner.Type().Underlying().(*types.Struct)
	if st == nil {
		return false
	}
	for n := parents[site]; n != nil; n = parents[n] {
		branch, _ := n.(*ast.IfStmt)
		if branch == nil {
			continue
		}
		sel, _ := ast.Unparen(branch.Cond).(*ast.SelectorExpr)
		if branch.Init != nil || sel == nil || nativeInputUse(p, sel.X) != owner {
			return false
		}
		s := p.Info.Selections[sel]
		if s == nil || s.Indirect() || s.Kind() != types.FieldVal || len(s.Index()) != 1 {
			return false
		}
		at := s.Index()[0]
		if at >= st.NumFields() || s.Obj() != st.Field(at) || !types.Identical(st.Field(at).Type(), types.Typ[types.Bool]) {
			return false
		}
		tag := reflect.StructTag(st.Tag(at))
		return tag.Get("long") == "help" && tag.Get("short") == "h"
	}
	return false
}

// Purely an identity check for the exact mixed physical reflect binding
// and the already-checked live parse/help plans, not a package-name license.
func (q *preparedNativeCLIFlagSelection) owns(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	return q != nil && c == q.compiler && q.binding != nil && q.position != nil &&
		q.binding.pkg == p && q.binding.file == f && q.binding.imported == im
}

type nativeCLIFlagSelectionRender struct {
	source *preparedNativeCLIFlagSelection
	start *closedPackageInitPlan
	io *preparedNativeCommandIOCommit
}

// It must be the same live compiler token being installed for the original
// startup, not the metadata-only C proof. The Any slot must already have
// the real representation used by the normalized argument producer.
func (q *preparedNativeCLIFlagSelection) afterStartup(c *Compiler, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit, installed *joinedReflectRecordBinding, faults *addressableReflectFaultPlan,
) *nativeCLIFlagSelectionRender {
	if q == nil || q.binding == nil || q.position == nil || c == nil || c != q.compiler || io == nil || io.init != init || io.prepare == nil ||
		io.prepare.compiler != c || io.prepare.aux == nil || io.prepare.aux.pkg != q.binding.pkg ||
		io.process == nil || io.process.argv == nil || io.process.argv != io.prepare.argv ||
		io.decoder == nil || io.decoder != c.liveLogicalInput ||
		c.processInput == nil || c.processInput != io.process.argv.input ||
		!q.position.afterStartup(c, init, installed, faults) {
		return nil
	}
	return &nativeCLIFlagSelectionRender{q, init, io}
}

func (r *nativeCLIFlagSelectionRender) matches(e Emitter) bool {
	return r != nil && r.io != nil && r.start != nil && r.source != nil &&
		r.source.binding != nil && e.c != nil && e.c == r.source.compiler &&
		e.p == r.source.binding.pkg && e.c.closedPackageInit == r.start && e.c.liveLogicalInput == r.io.decoder &&
		e.production() && e.genericName == ""
}

func (r *nativeCLIFlagSelectionRender) formatMetadata(e Emitter, d *ast.FuncDecl) *readOnlyReflectFunction {
	if !r.matches(e) || d != r.source.formatter {
		return nil
	}
	return r.source.binding.metadata.bodies[d]
}

func (r *nativeCLIFlagSelectionRender) formatArgument(e Emitter, call *ast.CallExpr) *readOnlyReflectMetadataArg {
	if !r.matches(e) || call == nil || call != r.source.display || len(call.Args) != 1 ||
		ast.Unparen(call.Args[0]) != r.source.displayAddress {
		return nil
	}
	return r.source.binding.metadata.calls[call]
}

func (r *nativeCLIFlagSelectionRender) parserArgument(e Emitter, call *ast.CallExpr) string {
	if !r.matches(e) || call != r.source.position.source.call {
		return ""
	}
	return e.renderJoinedReflectRecordArgument(r.source.binding, call)
}

func (r *nativeCLIFlagSelectionRender) parserFormal(e Emitter, d *ast.FuncDecl, formal *types.Var) string {
	if !r.matches(e) || d != r.source.parser || formal != r.source.binding.writable.root.param {
		return ""
	}
	return "(crate::go_reflect_record::Record, crate::go_reflect_metadata::Record)"
}

func (r *nativeCLIFlagSelectionRender) parserRole(e Emitter, d *ast.FuncDecl, t types.Type) string {
	if !r.matches(e) || d != r.source.parser {
		return ""
	}
	if t == nil {
		return ""
	}
	switch r.source.binding.writable.role(t) {
	case "value":
		return "crate::go_reflect_record::Value"
	case "type":
		return "crate::go_reflect_record::Type"
	case "field", "tag":
		// The only checked StructField observation is its .Tag projection.
		return "crate::go_reflect_metadata::Tag"
	case "kind":
		return "u64"
	}
	return ""
}

// Operand evaluation is still the original caller's job, in the checked
// order. These only render the actual operation after that evaluation.
func (r *nativeCLIFlagSelectionRender) renderParserCall(e Emitter, d *ast.FuncDecl,
	n *ast.CallExpr, receiver string, args []string,
) addressableReflectCallRendering {
	if !r.matches(e) || d != r.source.parser || n == nil || !r.source.position.faults.checked[n] {
		return addressableReflectCallRendering{}
	}
	for _, arg := range args {
		if arg == "" {
			return addressableReflectCallRendering{}
		}
	}
	return renderAddressableReflectCall(r.source.binding.writable, n, receiver, args)
}

func (r *nativeCLIFlagSelectionRender) projectsOnlyTag(e Emitter, d *ast.FuncDecl, s *ast.SelectorExpr) bool {
	return r.matches(e) && d == r.source.parser && r.source.binding.writable.tags[s]
}
