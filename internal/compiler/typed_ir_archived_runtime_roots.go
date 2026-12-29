package compiler

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
)

// The ordinary pinned executable Go driver has a linker-induced runtime
// root, not an extra source import. The linker computes runtime and main
// init-task orders independently; runtime executes first, then skips
// already-completed shared tasks in the main list. Keep those two orders
// separate rather than pre-seeding the main lexical ready queue.
const typedIRArchivedRuntimeRootSchema = "go2rust-ordinary-archive-runtime-roots/v1"

var typedIRArchivedRuntimeRootPins=map[string]string{
	"src/cmd/go/internal/load/pkg.go":"8ab6cf53b1674ef93d500b1ab07df3dc650fe003374ce14c31d992f899f4d339",
	"src/cmd/link/internal/ld/inittask.go":"4ae5eedc30bd3205ab0e4098980ad7cc02e47e2e5e28d0f32150345e856b8494",
	"src/runtime/proc.go":"b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6",
}

type typedIRArchivedRuntimeRoots struct{
	RuntimeRoot,MainRoot string
	RuntimeOrder,MainOrder,EffectiveOrder,ImplicitOnly []string
}

func typedIRArchivedReachable(start string,edges map[string][]string)(map[string]bool,error){
	seen:=map[string]bool{}
	stack:=[]string{start}
	for len(stack)!=0{
		n:=stack[len(stack)-1];stack=stack[:len(stack)-1]
		if seen[n]{continue}
		deps,ok:=edges[n]
		if !ok||n==""{return nil,fmt.Errorf("missing actual archived root dependency: %s",n)}
		seen[n]=true
		stack=append(stack,deps...)
	}
	return seen,nil
}

func typedIRArchivedExactDeps(row typedIRSelectedListPackage,closure map[string]bool)bool{
	if !closure[row.ImportPath]||len(row.Deps)!=len(closure)-1{return false}
	seen:=map[string]bool{}
	for _,dep:=range row.Deps{
		if dep==row.ImportPath||!closure[dep]||seen[dep]{return false}
		seen[dep]=true
	}
	return true
}

func typedIRArchivedLexicalOrder(members map[string]bool,edges map[string][]string)([]string,error){
	return typedIRArchivedStartupOrder(members,edges,nil)
}

func typedIRArchivedStartupOrder(members map[string]bool,edges map[string][]string, priorities map[string]string)([]string,error){
	if len(members)==0{return nil,fmt.Errorf("missing archived startup graph")}
	names:=typedIRArchivedMapKeys(members)
	if priorities == nil {
		sort.Strings(names)
	} else {
		sort.Slice(names, func(i, j int) bool {
			a, b := names[i], names[j]
			if priorities[a] != priorities[b] {
				return priorities[a] < priorities[b]
			}
			return a < b
		})
	}
	seen:=make(map[string]bool,len(names))
	order:=make([]string,0,len(names))
	for len(order)<len(names){
		found:=false
		for _,name:=range names{
			if seen[name]{continue}
			deps,ok:=edges[name]
			if !ok{return nil,fmt.Errorf("missing archived startup package: %s",name)}
			ready:=true
			for _,dep:=range deps{
				if !members[dep]{return nil,fmt.Errorf("incomplete archive root closure: %s -> %s",name,dep)}
				if !seen[dep]{ready=false;break}
			}
			if !ready{continue}
			seen[name]=true
			order=append(order,name)
			found=true
			break
		}
		if !found{return nil,fmt.Errorf("archived startup package cycle")}
	}
	return order,nil
}

func typedIRArchivedRuntimeRootPlan(rows map[string]typedIRSelectedListPackage,edges map[string][]string,main string)(*typedIRArchivedRuntimeRoots,error){
	return typedIRArchivedRuntimeRootPlanWithPriorities(rows,edges,main,nil)
}

func typedIRArchivedRuntimeRootPlanWithPriorities(rows map[string]typedIRSelectedListPackage,edges map[string][]string,main string,priorities map[string]string)(*typedIRArchivedRuntimeRoots,error){
	r:=rows["runtime"]
	entry:=rows[main]
	if r.ImportPath!="runtime"||r.Name!="runtime"||!r.Standard||!r.Goroot||!r.DepOnly||
		r.ForTest!=""||r.Module!=nil||entry.ImportPath!=main||entry.Name!="main"||entry.DepOnly||
		main=="runtime"||len(rows)==0{
		return nil,fmt.Errorf("missing actual canonical archived executable runtime and main roots")
	}
	runtimeReach,err:=typedIRArchivedReachable("runtime",edges)
	if err!=nil{return nil,err}
	mainReach,err:=typedIRArchivedReachable(main,edges)
	if err!=nil{return nil,err}
	union:=make(map[string]bool,len(rows))
	for path:=range runtimeReach{
		row:=rows[path]
		if row.ImportPath!=path||!row.Standard||!row.Goroot||!row.DepOnly||
			row.ForTest!=""||row.Module!=nil||len(row.ImportMap)!=0{
			return nil,fmt.Errorf("noncanonical selected runtime root dependency: %s",path)
		}
		union[path]=true
	}
	for path:=range mainReach{union[path]=true}
	if len(union)!=len(rows){return nil,fmt.Errorf("different actual reachable archived executable root graph")}
	if !typedIRArchivedExactDeps(r,runtimeReach)||!typedIRArchivedExactDeps(entry,union){
		return nil,fmt.Errorf("different actual Go-list runtime or linker-inclusive main Deps closure")
	}
	runtimeOrder,err:=typedIRArchivedStartupOrder(runtimeReach,edges,priorities)
	if err!=nil{return nil,err}
	mainOrder,err:=typedIRArchivedStartupOrder(mainReach,edges,priorities)
	if err!=nil{return nil,err}
	p:=&typedIRArchivedRuntimeRoots{RuntimeRoot:"runtime",MainRoot:main,
		RuntimeOrder:runtimeOrder,MainOrder:mainOrder,EffectiveOrder:slices.Clone(runtimeOrder),
		ImplicitOnly:[]string{}}
	for _,path:=range runtimeOrder{
		if !mainReach[path]{p.ImplicitOnly=append(p.ImplicitOnly,path)}
	}
	for _,path:=range mainOrder{
		if !runtimeReach[path]{p.EffectiveOrder=append(p.EffectiveOrder,path)}
	}
	if len(p.EffectiveOrder)!=len(rows){return nil,fmt.Errorf("incomplete effective archived executable root schedule")}
	return p,nil
}

func typedIRAuthenticateArchivedRuntimeRoots(profile typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage,roots *typedIRArchivedRuntimeRoots)error{
	if !typedIRDependencyCapsuleProfile(profile)||roots==nil||len(roots.RuntimeOrder)==0{
		return fmt.Errorf("missing controlled ordinary executable runtime-root profile")
	}
	root,err:=filepath.EvalSymlinks(profile.GOROOT)
	if err!=nil||!filepath.IsAbs(root)||root!=profile.GOROOT{
		return fmt.Errorf("different actual runtime-root SDK")
	}
	for _,path:=range roots.RuntimeOrder{
		row:=rows[path]
		want:=filepath.Join(root,"src",filepath.FromSlash(path))
		physical,err:=filepath.EvalSymlinks(row.Dir)
		if err!=nil||row.Dir!=want||physical!=want{
			return fmt.Errorf("different actual selected runtime-root stock owner: %s",path)
		}
	}
	for name,digest:=range typedIRArchivedRuntimeRootPins{
		raw,err:=externalSourceReadCache(root,name,512<<10)
		if err!=nil||externalSHA(raw)!=digest{
			return fmt.Errorf("different pinned Go executable runtime-root driver/source: %s",name)
		}
	}
	// The exact checked SDK load/pkg.go LinkerDeps adds runtime with
	// addImport(dep,false), not a printed source Imports edge. The fixed
	// ordinary Linux/amd64 profile forbids the other linker roots. The
	// pinned linker builds separate runtime and main task orders; runtime
	// proc.go runs runtime_inittasks before the main module task list.
	return nil
}
