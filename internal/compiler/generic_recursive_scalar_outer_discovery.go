package compiler

import (
	"go/ast"
	"go/types"
)

// Locate the producer roles by actual typed bodies and selected callee
// objects. This deliberately does not look for an API by name, and never
// constructs replacements for a provider that did not pass its own body
// checker. An extra, missing, or ambiguous body denies the whole plan.
func (q *recursiveScalarOuterLayout) discoverRecursiveOuterProducer(p *Package, file *ast.File,
	ctor *ast.FuncDecl, inner *Package, family *recursiveScalarBodyFamily,
	innerCtor *ast.FuncDecl, supplier *recursiveScalarFactoryBinding, innerRust string) (*recursiveOuterProducer, recursiveOuterProducerRoles) {
	var r recursiveOuterProducerRoles
	if q == nil || p == nil || file == nil || ctor == nil || inner == nil || family == nil ||
		innerCtor == nil || supplier == nil {
		return nil, r
	}
	r.ctor = ctor
	sameCtor := false
	var methods []*ast.FuncDecl
	for _, d := range file.Decls {
		f, _ := d.(*ast.FuncDecl)
		if f == nil {
			continue
		}
		if f.Recv != nil {
			methods = append(methods, f)
		} else if f == ctor {
			sameCtor = true
		} else if r.of != nil {
			return nil, recursiveOuterProducerRoles{}
		} else {
			r.of = f
		}
	}
	if !sameCtor || len(methods) != q.named.NumMethods() || r.of == nil {
		return nil, recursiveOuterProducerRoles{}
	}
	pick := func(check func(*ast.FuncDecl) bool) *ast.FuncDecl {
		var found *ast.FuncDecl
		for _, d := range methods {
			if check(d) {
				if found != nil {
					return nil
				}
				found = d
			}
		}
		return found
	}
	r.len = pick(func(d *ast.FuncDecl) bool { return q.rustCounterGetter(p, d) != "" })
	r.empty = pick(func(d *ast.FuncDecl) bool { return q.rustNodeNilGetter(p, family, d) != "" })
	r.clear = pick(func(d *ast.FuncDecl) bool { return q.rustResetCounterThenFactory(p, d, supplier) != "" })
	r.tryPeek = pick(func(d *ast.FuncDecl) bool { return q.rustTryReadPair(p, family, d, r.empty) != "" })
	r.peek = pick(func(d *ast.FuncDecl) bool { return q.planGuardedScalarRead(p, family, d, r.empty) != nil })
	if r.len == nil || r.empty == nil || r.clear == nil || r.tryPeek == nil || r.peek == nil {
		return nil, recursiveOuterProducerRoles{}
	}

	// Bind candidate methods in original physical source order. Match
	// their exact typed selections in the eventual receiver statements.
	// Only matching pairs are accepted; identical signatures are not
	// proof of which operation the caller actually uses.
	var pushOne, remove *recursiveOuterDirectMethod
	var walk *recursiveScalarCallableMethod
	innerSym := name(innerCtor.Name.Name) + "_int"
	innerOwned := family.owner.named
	nodeOwned := family.node.runtime.named
	for _, file := range inner.Files {
		for _, raw := range file.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Recv == nil {
				continue
			}
			f, _ := inner.Info.Defs[d.Name].(*types.Func)
			if f == nil {
				return nil, recursiveOuterProducerRoles{}
			}
			if bindRecursiveScalarMethod(innerOwned, f, []*types.Named{innerOwned, nodeOwned}) != nil {
				push := preparedRecursiveOuterDirectMethod(inner, family, innerCtor, innerSym, f, innerRust)
				if push != nil {
					for _, md := range methods {
						if q.rustForwardThenCount(p, md, push) != "" {
							if pushOne != nil {
								return nil, recursiveOuterProducerRoles{}
							}
							pushOne, r.enqueue = push, md
						}
					}
				}
				take := preparedRecursiveOuterNodeMethod(inner, family, innerCtor, innerSym, f, innerRust)
				if take != nil {
					for _, md := range methods {
						if q.rustTryTakePair(p, family, md, r.empty, take) != "" {
							if remove != nil {
								return nil, recursiveOuterProducerRoles{}
							}
							remove, r.tryDequeue = take, md
						}
					}
				}
			}
			nodeRust := "crate::" + packageName(inner.ImportPath) + "::" + family.nodeSymbol
			trace := preparedRecursiveScalarCallableMethod(inner, family, innerCtor, innerSym, f, nodeRust)
			if trace != nil {
				for _, md := range methods {
					if q.rustDirectCallableForward(p, family, md, trace) != "" {
						if walk != nil {
							return nil, recursiveOuterProducerRoles{}
						}
						walk, r.each = trace, md
					}
				}
			}
		}
	}
	if pushOne == nil || remove == nil || walk == nil {
		return nil, recursiveOuterProducerRoles{}
	}
	r.dequeue = pick(func(d *ast.FuncDecl) bool {
		return q.planGuardedScalarTake(p, family, d, r.tryDequeue, r.empty, remove) != nil
	})
	dequeue := q.planGuardedScalarTake(p, family, r.dequeue, r.tryDequeue, r.empty, remove)
	r.dequeueAll = pick(func(d *ast.FuncDecl) bool { return q.planCountedDrain(p, d, dequeue) != nil })
	r.peekAll = pick(func(d *ast.FuncDecl) bool { return q.planCountedSnapshot(p, family, d, walk) != nil })
	r.copy = pick(func(d *ast.FuncDecl) bool {
		return q.planRetainedCopy(p, family, d, ctor, r.each, r.enqueue, name(ctor.Name.Name)+"_int",
			supplier, walk, pushOne) != nil
	})
	if dequeue == nil || r.dequeueAll == nil || r.peekAll == nil || r.copy == nil {
		return nil, recursiveOuterProducerRoles{}
	}
	prepared := q.prepareRecursiveOuterProducer(p, file, family, r, innerRust, supplier, pushOne, remove, walk)
	return prepared, r
}
