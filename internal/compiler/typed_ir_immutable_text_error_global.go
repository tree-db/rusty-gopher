package compiler

// Provisional value-family evidence for an actual generated package
// error slot initialized by the canonical errors.New call. This
// helper is pure: it can run in the early formatting/interface
// inventory (before a prepared stock provider exists). It selects
// no stock operation, method identity, dynamic family or startup.
// A final explicit capsule must separately bind the actual checked
// New source/operation, completed native startup order and whole
// provider/manual no-mutation observer scope before using this
// candidate to emit a native error family.

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRImmutableTextErrorSourceReference struct {
    identifier *ast.Ident
    expression ast.Expr
    span IRSpan
}
type typedIRImmutableTextErrorLoad struct {
    function *IRFunction
    block IRBlockID
    index int
    place IRPlaceID
    result IRValueID
    source typedIRImmutableTextErrorSourceReference
    instruction IRInstr
}
type typedIRImmutableTextErrorManualStartupSite struct {
    function *IRFunction
    block IRBlockID
    index int
    instruction IRInstr
}
type typedIRImmutableTextErrorGlobalRoot struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    source *Package
    variable *types.Var
    symbol IRSymbolID
    constructor *types.Func
    site *typedIRCheckedExternalFunctionSite
    init typedIRSelectedTextErrorInitStore
    declaration *ast.ValueSpec
    declarationFile IRFileID
    references []typedIRImmutableTextErrorSourceReference
    loads []typedIRImmutableTextErrorLoad
    // Actual complete generated local startup call graph. Candidate
    // reads are forbidden anywhere in that graph in this first scope;
    // the original exact root Store remains an ordinary initializer.
    startup []*IRFunction
    // These are explicitly STILL UNRESOLVED by this early proof.
    // Each actual external call and manual initializer needs a final
    // authenticated source/provider/effect observer contract. Source
    // shape alone is not evidence that it cannot inspect local state.
    externalStartup []*typedIRCheckedExternalFunctionSite
    manualStartup []typedIRImmutableTextErrorManualStartupSite
}

func typedIRImmutableTextErrorType(p *IRProgram,id IRTypeID)bool{
    return p!=nil&&id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&
        types.Identical(p.Types[id].Go,types.Universe.Lookup("error").Type())
}

// Only an actual direct original checked reference to this package
// variable can be read. The entire selected source census also
// refuses direct writes or address taking, including in a body that
// does not happen to be rooted. No inference from an exported name
// or from the initial expression's type alone.
func(r *typedIRImmutableTextErrorGlobalRoot) sourceCensus()(map[IRSpan]typedIRImmutableTextErrorSourceReference,error){
    p:=r.program
    refs:=map[IRSpan]typedIRImmutableTextErrorSourceReference{}
    declarations:=0
    for j:=1;j<len(p.Packages);j++{
        pkg:=&p.Packages[j]
        if pkg.ID!=IRPackageID(j)||pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil{
            return nil,fmt.Errorf("missing actual selected source in immutable error root census")
        }
        seen:=map[*ast.Ident]bool{}
        for _,id:=range pkg.Files{
            if id==0||int(id)>=len(p.Files){return nil,fmt.Errorf("missing actual original error root source file")}
            file:=p.Files[id]
            if file.ID!=id||file.Package!=pkg.ID||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=id{
                return nil,fmt.Errorf("different actual retained error root source file")
            }
            parents:=map[ast.Node]ast.Node{}
            var stack []ast.Node
            ast.Inspect(file.AST,func(n ast.Node)bool{
                if n==nil{stack=stack[:len(stack)-1];return true}
                if len(stack)!=0{parents[n]=stack[len(stack)-1]}
                stack=append(stack,n);return true
            })
            // Reconstruct the exact original physical declaration,
            // not just the synthetic initializer row.
            if pkg.Source==r.source{
                for _,d:=range file.AST.Decls{
                    gen,ok:=d.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
                    for _,raw:=range gen.Specs{
                        spec,ok:=raw.(*ast.ValueSpec);if !ok{continue}
                        for _,name:=range spec.Names{if pkg.Source.Info.Defs[name]==r.variable{
                            if len(spec.Names)!=1||len(spec.Values)!=1||spec.Values[0]!=r.init.initializer.Rhs||
                                name.Pos()!=r.variable.Pos()||p.SpanNode(spec.Values[0]).File!=id{
                                return nil,fmt.Errorf("different actual original text-error global declaration")
                            }
                            declarations++;r.declaration=spec;r.declarationFile=id
                        }}
                    }
                }
            }
            var scanErr error
            ast.Inspect(file.AST,func(n ast.Node)bool{
                if scanErr!=nil{return false}
                ident,ok:=n.(*ast.Ident)
                if !ok||pkg.Source.Info.Uses[ident]!=r.variable{return true}
                if seen[ident]{scanErr=fmt.Errorf("duplicate actual text-error source reference");return false}
                seen[ident]=true
                var expr ast.Expr=ident
                if selector,ok:=parents[ident].(*ast.SelectorExpr);ok&&selector.Sel==ident{
                    // Qualified exported package variable, not a
                    // field projection or synthetic receiver.
                    if pkg.Source.Info.Selections[selector]!=nil{
                        scanErr=fmt.Errorf("different actual text-error global selector");return false
                    }
                    expr=selector
                }
                outer:=expr
                for {
                    paren,ok:=parents[outer].(*ast.ParenExpr)
                    if !ok||paren.X!=outer{break};outer=paren
                }
                switch parent:=parents[outer].(type){
                case *ast.UnaryExpr:
                    if parent.Op==token.AND&&parent.X==outer{
                        scanErr=fmt.Errorf("actual original text-error global address observed");return false
                    }
                case *ast.AssignStmt:
                    for _,lhs:=range parent.Lhs{if lhs==outer{
                        scanErr=fmt.Errorf("actual original text-error global assigned after declaration");return false
                    }}
                case *ast.RangeStmt:
                    if parent.Key==outer||parent.Value==outer{
                        scanErr=fmt.Errorf("actual original text-error global range destination");return false
                    }
                case *ast.IncDecStmt:
                    if parent.X==outer{scanErr=fmt.Errorf("actual original text-error global mutation");return false}
                }
                span:=p.SpanNode(expr)
                if span.File!=id||span.Start<0||span.End<=span.Start||span.End>len(file.Source)||
                    !types.Identical(pkg.Source.Info.TypeOf(expr),r.variable.Type()){
                    scanErr=fmt.Errorf("different actual selected text-error source use span or type");return false
                }
                entry:=typedIRImmutableTextErrorSourceReference{ident,expr,span}
                if _,duplicate:=refs[span];duplicate{scanErr=fmt.Errorf("duplicate actual text-error source span");return false}
                refs[span]=entry;r.references=append(r.references,entry)
                return true
            })
            if scanErr!=nil{return nil,scanErr}
        }
        for ident,obj:=range pkg.Source.Info.Uses{
            if obj==r.variable&&!seen[ident]{return nil,fmt.Errorf("unowned actual selected text-error source reference")}
        }
    }
    if declarations!=1||r.declaration==nil||r.declarationFile==0{return nil,fmt.Errorf("missing original text-error global declaration")}
    return refs,nil
}

// Prove actual whole retained storage use, independently from
// lexical source. Interface value loads copy the immutable error
// object's header, never expose the global Place itself. Any raw
// address, extra Store, capture or other storage use refuses.
func(r *typedIRImmutableTextErrorGlobalRoot) irCensus(refs map[IRSpan]typedIRImmutableTextErrorSourceReference)error{
    return r.irCensusWithLoadRequirement(refs,true)
}

// The ordinary resource root may be referenced only in the original
// replaced checked body. Its generated original sole Store is still
// independently verified; never manufacture an unused IRLoad.
func(r *typedIRImmutableTextErrorGlobalRoot) irCensusWithLoadRequirement(refs map[IRSpan]typedIRImmutableTextErrorSourceReference,requireLoad bool)error{
    p:=r.program
    nstores:=0
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f||len(f.Places)==0||len(f.Values)==0||len(f.Blocks)==0{
            return fmt.Errorf("missing actual retained error root function")
        }
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
            for _,id:=range group{if id==r.symbol{return fmt.Errorf("actual text-error global has a hidden root or capture slot")}}
        }
        places:=map[IRPlaceID]bool{}
        seen:=map[IRPlaceID]bool{}
        for j:=1;j<len(f.Places);j++{
            place:=f.Places[j]
            if place.ID!=IRPlaceID(j)||place.Parent>=place.ID{return fmt.Errorf("different actual text-error Place identity")}
            if places[place.Parent]{return fmt.Errorf("actual text-error global Place projection")}
            if place.Symbol!=r.symbol{continue}
            if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||
                len(place.Field)!=0||place.Type!=p.Symbols[r.symbol].Type{
                return fmt.Errorf("different actual immutable text-error global Place")
            }
            places[place.ID]=true
        }
        for j:=1;j<len(f.Blocks);j++{
            block:=f.Blocks[j]
            if block.ID!=IRBlockID(j){return fmt.Errorf("different actual retained error root block")}
            for index,i:=range block.Instrs{
                if i.Symbol==r.symbol{return fmt.Errorf("actual text-error global has an unclassified symbolic operation")}
                for _,id:=range i.Places{
                    if !places[id]{continue}
                    if seen[id]||len(i.Places)!=1{return fmt.Errorf("unproved actual text-error global Place consumer")}
                    seen[id]=true
                    if i.Op==IRStore{
                        if f!=r.site.caller||block.ID!=r.init.block||index!=r.init.storeIndex||
                            id!=r.init.place||len(i.Inputs)!=1||i.Inputs[0]!=r.init.value||len(i.Results)!=0||
                            !reflect.DeepEqual(i,IRInstr{Op:IRStore,Inputs:i.Inputs,Places:i.Places,Span:p.SpanNode(r.init.initializer.Rhs)}){
                            return fmt.Errorf("additional actual text-error global Store")
                        }
                        nstores++;continue
                    }
                    if i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Results)!=1||i.Type!=p.Symbols[r.symbol].Type||
                        !reflect.DeepEqual(i,IRInstr{Op:IRLoad,Results:i.Results,Places:i.Places,Type:i.Type,Span:i.Span}){
                        return fmt.Errorf("actual text-error global has an unproved storage operation")
                    }
                    result:=i.Results[0]
                    place:=f.Places[id]
                    source,found:=refs[place.Span]
                    if !found||source.span!=i.Span||result==0||int(result)>=len(f.Values)||
                        f.Values[result].ID!=result||f.Values[result].Type!=i.Type||
                        !typedIRSelectedStockUniqueProducer(f,result,block.ID,index){
                        return fmt.Errorf("different actual original text-error global load")
                    }
                    // The physical span must also belong to this
                    // actual lexical instance/closure or synthetic
                    // InitOwner, not merely another equal-span row.
                    actual,parent:=typedIRMethodSiteSourceOwner(r.bindings,f,source.expression)
                    if actual==nil||actual!=p.SourcePackage(f.Package)||parent==nil||parent!=r.bindings.Graph.Instance(f.Instance){
                        return fmt.Errorf("different actual lexical text-error global load owner")
                    }
                    r.loads=append(r.loads,typedIRImmutableTextErrorLoad{f,block.ID,index,id,result,source,
                        typedIRMethodSiteCloneInstruction(i)})
                }
            }
        }
        if len(seen)!=len(places){return fmt.Errorf("unproved unused actual text-error global Place")}
    }
    if nstores!=1||(requireLoad&&len(r.loads)==0){return fmt.Errorf("different actual text-error global Store/load census")}
    return nil
}

// Conservative first startup domain: no candidate reads in any
// actual generated local initializer or its transitively called
// local direct functions. The exact real root Store is initialized
// before command execution by a separate final native/source
// projection. No lexical guess about cross-package init order.
// Unknown callback/indirect/interface/defer/range-function edges
// fail closed. Actual external direct calls with scalar-only sampled
// inputs and actual manual initializer instructions are retained as
// outstanding provider/observer obligations, NEVER inferred inert.
func(r *typedIRImmutableTextErrorGlobalRoot) startupCensus()error{
    p,b:=r.program,r.bindings
    reads:=map[*IRFunction]bool{}
    for _,load:=range r.loads{reads[load.function]=true}
    seen:=map[*IRFunction]bool{};active:=map[*IRFunction]bool{}
    var visit func(*IRFunction)error
    visit=func(f *IRFunction)error{
        if f==nil||p.Function(f.Symbol)!=f||f.ManualAdapter!=0||f.Closure!=0||active[f]{
            return fmt.Errorf("unproved actual local error-root startup callback edge")
        }
        if seen[f]{return nil}
        if reads[f]{return fmt.Errorf("actual text-error global read in original package initialization closure")}
        active[f]=true;defer delete(active,f)
        r.startup=append(r.startup,f)
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            switch i.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRFuncRef,IRUnary,IRBinary,IRConvert,
                IRTuple,IRExtract,IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,
                IRBox,IRTypeAssert,IRComposite,IRMakeClosure,IRMapLookup,IRDelete,IRClear,IRIsNil,
                IRRangeInit,IRRangeNext:
                if i.Callee!=0{return fmt.Errorf("unproved actual local error-root startup data operation")}
            case IRCall:
                if i.Callee!=0||i.Instance==0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
                    b.functions[i.Instance]!=i.Symbol{return fmt.Errorf("unproved actual local error-root startup call")}
                target:=b.Graph.Instance(i.Instance)
                if target==nil{return fmt.Errorf("missing actual error-root startup instance")}
                if target.External{
                    origin,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
                    if !ok||origin==nil||target.Origin!=origin.Origin(){
                        return fmt.Errorf("different actual external startup operation identity")
                    }
                    receipt,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block.ID,index,origin.Origin())
                    if err!=nil{return err}
                    // The first actual retained startup sites sample
                    // only ordinary scalar inputs. An external call
                    // can still have hidden effects: final proof below
                    // does not grant this shape observer authority.
                    for k:=0;k<receipt.signature.Params().Len();k++{
                        basic,ok:=receipt.signature.Params().At(k).Type().Underlying().(*types.Basic)
                        if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)==0||
                            basic.Kind()==types.UnsafePointer||basic.Kind()==types.Uintptr{
                            return fmt.Errorf("unproved external startup input for immutable text-error root")
                        }
                    }
                    r.externalStartup=append(r.externalStartup,receipt)
                }else{
                    fn:=p.Function(i.Symbol)
                    if fn==nil||fn.Instance!=i.Instance||fn.InitOwner{return fmt.Errorf("different actual local startup call owner")}
                    if err:=visit(fn);err!=nil{return err}
                }
            case IRManualInit:
                if !f.InitOwner||p.manualPlan==nil||i.Callee!=0{return fmt.Errorf("unproved actual manual initializer startup edge")}
                r.manualStartup=append(r.manualStartup,typedIRImmutableTextErrorManualStartupSite{
                    f,block.ID,index,typedIRMethodSiteCloneInstruction(i)})
            default:return fmt.Errorf("unproved actual initialization execution in immutable text-error scope")
            }
        }}
        seen[f]=true;return nil
    }
    if len(p.InitPackages)!=len(p.Packages)-1{return fmt.Errorf("missing actual local initializer census")}
    packages:=map[IRPackageID]bool{}
    for _,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||packages[id]||p.Packages[id].ID!=id{return fmt.Errorf("different actual local initializer owner")}
        packages[id]=true
        pkg:=p.Packages[id]
        if pkg.InitFunction!=0{
            f:=p.Function(pkg.InitFunction)
            if f==nil||f.Package!=id||!f.InitOwner{return fmt.Errorf("different actual local variable initializer")}
            if err:=visit(f);err!=nil{return err}
        }
        for _,symbol:=range pkg.InitFuncs{
            f:=p.Function(symbol)
            if f==nil||f.Package!=id||f.InitOwner{return fmt.Errorf("different actual explicit local initializer")}
            if err:=visit(f);err!=nil{return err}
        }
    }
    if !seen[r.site.caller]{return fmt.Errorf("actual text-error global original Store not in local startup")}
    return nil
}

// Provisional early lookup for an exact actual lowered error load.
// A non-candidate or a different initializer cannot become a native
// text-error family merely by sharing the builtin error interface.
func prepareTypedIRImmutableTextErrorGlobalLoad(q *typedIRInterfacePlanner,f *IRFunction,
    load IRInstr,value IRValueID)(*typedIRImmutableTextErrorGlobalRoot,bool,error){
    return prepareTypedIRTextErrorGlobalLoadMode(q,f,load,value,false)
}

func prepareTypedIRTextErrorGlobalLoadMode(q *typedIRInterfacePlanner,f *IRFunction,
    load IRInstr,value IRValueID,orderedInit bool)(*typedIRImmutableTextErrorGlobalRoot,bool,error){
    if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||
        q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances)||
        f==nil||q.program.Function(f.Symbol)!=f{return nil,false,fmt.Errorf("missing actual current error-root family graph")}
    p,b:=q.program,q.familyBindings
    if load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||load.Results[0]!=value||
        !typedIRImmutableTextErrorType(p,load.Type){return nil,false,nil}
    id:=load.Places[0]
    if id==0||int(id)>=len(f.Places){return nil,false,fmt.Errorf("missing actual error-root load Place")}
    place:=f.Places[id]
    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return nil,false,nil}
    row:=p.Symbols[place.Symbol]
    v,ok:=row.Object.(*types.Var)
    if !ok||!row.Global||row.External||row.Kind!=IRSymbolVar||!typedIRImmutableTextErrorType(p,row.Type){return nil,false,nil}
    if row.ID!=place.Symbol||p.symbolIDs[v]!=row.ID||place.ID!=id||place.Type!=row.Type||
        row.Package==0||int(row.Package)>=len(p.Packages){return nil,false,fmt.Errorf("different actual error-root global owner")}
    source:=p.SourcePackage(row.Package)
    pkg:=&p.Packages[row.Package]
    if source==nil||pkg.Source!=source||source.Type==nil||source.Info==nil||v.Pkg()!=source.Type||
        v.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(v.Name())!=v||
        len(pkg.InitOrder)!=len(source.Info.InitOrder){return nil,false,fmt.Errorf("different original error-root package identity")}
    var init *types.Initializer
    for j,x:=range pkg.InitOrder{
        if x==nil||x!=source.Info.InitOrder[j]||x.Rhs==nil{return nil,false,fmt.Errorf("different original error-root InitOrder")}
        for _,lhs:=range x.Lhs{if lhs==v{
            if init!=nil{return nil,false,fmt.Errorf("duplicate original error-root initializer")}
            init=x
        }}
    }
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]!=v{return nil,false,nil}
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok{return nil,false,nil}
    var obj types.Object
    switch x:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:obj=source.Info.Uses[x]
    case *ast.SelectorExpr:if source.Info.Selections[x]==nil{obj=source.Info.Uses[x.Sel]}
    }
    candidate,ok:=obj.(*types.Func)
    if !ok||candidate==nil||candidate.Pkg()==nil||candidate.Pkg().Path()!="errors"||candidate.Name()!="New"{
        return nil,false,nil // not even a candidate for the actual canonical constructor check
    }
    errorsPkg,err:=q.actualStockPackage("errors");if err!=nil{return nil,false,err}
    if errorsPkg==nil||errorsPkg.Path()!="errors"||!p.StockPaths[errorsPkg.Path()]||
        p.packageIDs[errorsPkg]!=0||!errorsPkg.Complete(){return nil,false,nil}
    ctor,ok:=errorsPkg.Scope().Lookup("New").(*types.Func)
    if !ok||ctor==nil||ctor.Origin()!=ctor||ctor.Pkg()!=errorsPkg||ctor.Parent()!=errorsPkg.Scope(){
        return nil,false,fmt.Errorf("different canonical selected text-error declaration")
    }
    sig,ok:=ctor.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Universe.Lookup("error").Type()}){
        return nil,false,fmt.Errorf("different canonical text-error constructor signature")
    }
    if candidate!=ctor{return nil,false,fmt.Errorf("different actual canonical text-error constructor object")}
    owner:=p.Function(pkg.InitFunction)
    if owner==nil||owner.Package!=pkg.ID||!owner.InitOwner{return nil,false,fmt.Errorf("missing actual original error-root InitOwner")}
    var rootSite *typedIRCheckedExternalFunctionSite
    for _,block:=range owner.Blocks[1:]{for n,i:=range block.Instrs{
        if i.Op!=IRCall||i.Span!=p.SpanNode(call)||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
            p.Symbols[i.Symbol].Object!=ctor{continue}
        if rootSite!=nil{return nil,false,fmt.Errorf("duplicate actual original error-root constructor site")}
        rootSite,err=typedIRCheckedDirectDependencyFunctionCall(b,owner,block.ID,n,ctor)
        if err!=nil{return nil,false,err}
    }}
    if rootSite==nil||rootSite.expression!=call||rootSite.source!=source{return nil,false,fmt.Errorf("missing actual original error-root constructor site")}
    receipt,err:=typedIRSelectedTextErrorInit(rootSite);if err!=nil{return nil,false,err}
    if receipt==nil||receipt.variable!=v||receipt.initializer!=init||receipt.symbol!=row.ID{
        return nil,false,fmt.Errorf("missing actual original error-root Store receipt")
    }
    root:=&typedIRImmutableTextErrorGlobalRoot{program:p,bindings:b,planner:q,source:source,variable:v,symbol:row.ID,constructor:ctor,site:rootSite,init:*receipt}
    refs,err:=root.sourceCensus();if err!=nil{return nil,false,err}
    if err:=root.irCensus(refs);err!=nil{return nil,false,err}
    if orderedInit {
        if err:=root.sameOwnerOrderedWrapperLoad(f,load,value);err!=nil{return nil,false,err}
    }else if err:=root.startupCensus();err!=nil{return nil,false,err}
    if !root.load(f,load,value){return nil,false,fmt.Errorf("different actual queried error-root load")}
    return root,true,nil
}

func(r *typedIRImmutableTextErrorGlobalRoot) load(f *IRFunction,i IRInstr,result IRValueID)bool{
    if r==nil||f==nil||r.program.Function(f.Symbol)!=f{return false}
    count:=0
    for _,x:=range r.loads{if x.function==f&&x.result==result&&
        x.block!=0&&int(x.block)<len(f.Blocks)&&x.index>=0&&x.index<len(f.Blocks[x.block].Instrs)&&
        reflect.DeepEqual(x.instruction,i)&&reflect.DeepEqual(f.Blocks[x.block].Instrs[x.index],i){count++}}
    return count==1
}

// Join the exact provisional root and whole actual load/startup census
// to the later authenticated stock New constructor and original
// InitOrder Store receipt. This is still NOT the final observer proof:
// caller must authenticate each retained external/manual startup edge,
// complete actual projected startup before entry, and all selected
// native/hand provider nonmutation scope for this original local root.
func(r *typedIRImmutableTextErrorGlobalRoot) revalidateSelected(s *preparedTypedIRStock,constructors *typedIRSelectedTextErrorCalls)error{
    if r==nil||s==nil||constructors==nil||r.program!=s.program||r.bindings!=s.bindings||r.planner!=s.owner||
        s.owner==nil||s.owner.inventoryPending||!s.matches(r.program,r.planner)||constructors.stock!=s||
        len(r.loads)==0{return fmt.Errorf("different final actual text-error global candidate")}
    if err:=constructors.revalidate(s);err!=nil{return err}
    n:=0
    for _,site:=range constructors.sites{
        if site.site.same(r.site)&&site.initializer!=nil&&*site.initializer==r.init{n++}
    }
    if n!=1||constructors.constructor!=r.constructor{return fmt.Errorf("different actual selected text-error source and original global Store")}
    x:=r.loads[0]
    fresh,ok,err:=prepareTypedIRImmutableTextErrorGlobalLoad(r.planner,x.function,x.instruction,x.result)
    if err!=nil{return err}
    if !ok||fresh==nil||fresh.variable!=r.variable||fresh.symbol!=r.symbol||fresh.source!=r.source||
        fresh.constructor!=r.constructor||!fresh.site.same(r.site)||fresh.init!=r.init||
        fresh.declaration!=r.declaration||fresh.declarationFile!=r.declarationFile||
        len(fresh.references)!=len(r.references)||len(fresh.loads)!=len(r.loads)||
        len(fresh.startup)!=len(r.startup)||len(fresh.externalStartup)!=len(r.externalStartup)||
        len(fresh.manualStartup)!=len(r.manualStartup){
        return fmt.Errorf("different final actual text-error global source/use census")
    }
    for j,ref:=range fresh.references{if ref!=r.references[j]{return fmt.Errorf("different final text-error root source reference")}}
    for j,load:=range fresh.loads{
        old:=r.loads[j]
        if old.function!=load.function||old.block!=load.block||old.index!=load.index||old.place!=load.place||
            old.result!=load.result||old.source!=load.source||!reflect.DeepEqual(old.instruction,load.instruction){
            return fmt.Errorf("different final actual text-error global load")
        }
    }
    for j,fn:=range fresh.startup{if fn!=r.startup[j]{return fmt.Errorf("different final actual text-error startup graph")}}
    for j,site:=range fresh.externalStartup{if !site.same(r.externalStartup[j]){return fmt.Errorf("different final external startup observer obligation")}}
    for j,site:=range fresh.manualStartup{
        old:=r.manualStartup[j]
        if old.function!=site.function||old.block!=site.block||old.index!=site.index||
            !reflect.DeepEqual(old.instruction,site.instruction){return fmt.Errorf("different final manual startup observer obligation")}
    }
    return nil
}
