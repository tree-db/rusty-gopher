package compiler

import "go/types"

// The selected command has one actual checked private retained callback
// registry in the original core. Discover it from the real nominal map
// element and complete initialization/read census, not its spelling or a
// list of expected builtin names.
func prepareNativeCommandRetainedRegistry(c *Compiler,core *Package,
	g *ordinaryRetainedOptionGraph,math *preparedNativeCommandMathImports,
) *nativeEagerRetainedRegistry {
	if c==nil||core==nil||core.Type==nil||core.Info==nil||g==nil||g.pkg!=core||
		g.record==nil||g.callback==nil||g.arity==nil||g.numeric==nil||g.env==nil||
		g.input==nil||g.iter==nil||g.module==nil||g.module.core!=core||
		math==nil||math.compiler!=c||math.numeric!=g.numeric||math.copysign==nil||
		math.copysign.family!=g.numeric.source||c.closedPackageInit!=nil {
		return nil
	}
	var result *nativeEagerRetainedRegistry
	for _,name:=range core.Type.Scope().Names(){
		v,_:=core.Type.Scope().Lookup(name).(*types.Var)
		if v==nil||v.Exported()||v.Parent()!=core.Type.Scope(){continue}
		m,_:=types.Unalias(v.Type()).(*types.Map)
		if m==nil||!types.Identical(m.Key(),types.Typ[types.String])||!types.Identical(m.Elem(),g.record){continue}
		q:=prepareNativeEagerRetainedRegistry(core,g,v)
		if q==nil||result!=nil{return nil} // reject a competing or incomplete physical global
		result=q
	}
	return result
}

// Keep the actual registry proposal attached to the private command
// transaction, without installing the retained graph or a compiler flag.
// The same option object will drive all actual callback and packet owners.
func(q *preparedNativeCommandIO) prepareRetainedRegistry(c *Compiler,g *ordinaryRetainedOptionGraph) *nativeEagerRetainedRegistry {
	if q==nil||c==nil||q.compiler!=c||q.math==nil||q.aux==nil||
		q.aux.observer==nil||g==nil||g.env!=q.aux.observer.option||
		q.coreWriterImports==nil||q.coreWriterImports.numbers==nil||
		q.retainedRegistry!=nil||c.closedPackageInit!=nil{return nil}
	r:=prepareNativeCommandRetainedRegistry(c,q.coreWriterImports.numbers.corePkg,g,q.math)
	if r==nil{return nil}
	q.retainedRegistry=r
	return r
}

// This is the actual selected registry and its exact original source
// task. A complete startup plan must schedule this one literal once;
// selecting a mere callback shape or dropping an init task does not
// authorize the original program.
func(q *preparedNativeCommandIO) retainedRegistrySource(c *Compiler,g *ordinaryRetainedOptionGraph) []*nativeEagerRetainedRegistry {
	if q==nil||c==nil||q.compiler!=c||q.retainedRegistry==nil||
		g==nil||q.retainedRegistry.graph!=g||q.retainedRegistry.pkg!=g.pkg{return nil}
	return []*nativeEagerRetainedRegistry{q.retainedRegistry}
}

func(q *preparedNativeCommandIO) matchesRetainedRegistry(c *Compiler,
	init *closedPackageInitPlan,g *ordinaryRetainedOptionGraph)bool{
	if q==nil||c==nil||q.compiler!=c||init==nil||init.stockTestOnly||
		g==nil||q.retainedRegistry==nil||q.retainedRegistry.graph!=g||
		q.retainedRegistry.pkg!=g.pkg||init.scalarInitTasks==nil {
		return false
	}
	r,t:=q.retainedRegistry,init.scalarInitTasks
	return init.globals[r.slot]&&t.retainedRegistries[r.slot]==r&&
		t.retainedInits[r.init]==r&&t.bodies[r.init].retained==r
}
