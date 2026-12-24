package compiler

// Exact generated-local subset original source/effect census. This
// helper does not authorize a source-only effect or a native action.
// The final B binder joins the actual E no-observer transaction and
// C original source/init partition/native projection before emission.

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "strconv"
)

type typedIRDependencyCapsuleSubsetSourceEffects struct {
    owner *typedIRFixedInitOwner
    source *Package
    spec *typedIRDependencyCapsuleLocalSpec
    census *typedIRDependencyCapsuleSubsetCensus
    partition *typedIRSelectedPrivateInitializerPartition
    foreign *typedIRSelectedSourceDispositions
    sourceSHA string
    // Actual canonical source-only effect rows, no observer guarantee.
    omitted []typedIRDependencyCapsuleEffectSpec
}

func typedIRDependencyCapsuleSubsetLexicalSite(p *IRProgram,source *Package,node ast.Node,kind,name string)(typedIRStockStartupLocalSite,error){
    var out typedIRStockStartupLocalSite
    if p==nil||source==nil||source.Type==nil||node==nil||p.Compiler==nil||p.Compiler.fs==nil{
        return out,fmt.Errorf("missing actual generated subset lexical source effect")
    }
    span:=p.SpanNode(node)
    if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||
        span.End>len(p.Files[span.File].Source)||p.SourcePackage(p.Files[span.File].Package)!=source{
        return out,fmt.Errorf("different actual generated subset physical source effect")
    }
    actual:=p.Compiler.fs.PositionFor(node.Pos(),false)
    if actual.Offset!=span.Start||filepath.Base(actual.Filename)!=filepath.Base(p.Files[span.File].Path){
        return out,fmt.Errorf("different actual generated subset source effect offset")
    }
    return typedIRStockStartupLocalSite{file:filepath.Base(actual.Filename),offset:actual.Offset,kind:kind,name:name},nil
}
func typedIRDependencyCapsuleSubsetEffectKey(e typedIRDependencyCapsuleEffectSpec)typedIRStockStartupLocalSite{
    return typedIRStockStartupLocalSite{file:e.File,offset:e.Offset,kind:e.Kind,name:e.Name}
}

// Reconcile every actual lexical original effect with the corresponding
// checked retained InitOrder/global or exact candidate omitted original
// Var/source region, and every foreign blocker with the actual C source
// metadata transaction. The source proof is deliberately separate from
// E's no-live observer proof; callers must not emit this census alone.
func(f *typedIRDependencyCapsuleFinalEffects) generatedSubsetSourceEffects(o *typedIRFixedInitOwner,
    source *Package,groups []typedIRFixedLocalInitGroup,task *typedIRNativeELFTask,
    partition *typedIRSelectedPrivateInitializerPartition,
    foreign *typedIRSelectedSourceDispositions)(*typedIRDependencyCapsuleSubsetSourceEffects,error){
    if f==nil||f.prepared==nil||f.plan==nil||!f.plan.localV4()||f.graph==nil||
        o==nil||f.owners[o.path]!=o||o.local==0||o.sourceOnly||source==nil||source.Type!=o.checker||
        task==nil||len(groups)==0||len(task.Functions)!=len(groups){
        return nil,fmt.Errorf("different actual generated subset original local source/task group")
    }
    p:=f.prepared.program
    spec:=f.plan.localSubsetSpecs()[o.path]
    if spec==nil||p==nil||p.SourcePackage(o.local)!=source||p.localSourceDisposition!=f.plan.localDisposition||
        source.Info==nil||foreign==nil||foreign!=p.selectedSourceDispositions||partition!=p.privateInitializerPartition||
        foreign.checked==nil||foreign.checked.packages[o.path]!=source||
        foreign.manifestSHA!=f.plan.digest||!typedIRManualCanonicalDigest(foreign.sourceSHA){
        return nil,fmt.Errorf("missing actual canonical generated subset foreign/source transaction")
    }
    census,err:=f.plan.checkedGeneratedSubsetCensus(o.path);if err!=nil{return nil,err}
    if census==nil||census.spec!=spec||census.source!=source{return nil,fmt.Errorf("different actual generated subset source-effect owner")}
    declared:=map[typedIRStockStartupLocalSite]typedIRDependencyCapsuleEffectSpec{}
    for _,e:=range census.effects{
        key:=typedIRDependencyCapsuleSubsetEffectKey(e)
        if _,seen:=declared[key];seen{return nil,fmt.Errorf("duplicate actual generated subset source effect")}
        declared[key]=e
    }
    used:=map[typedIRStockStartupLocalSite]bool{}
    use:=func(key typedIRStockStartupLocalSite,omitted bool)error{
        e,ok:=declared[key]
        if !ok||used[key]{return fmt.Errorf("missing or duplicate actual generated subset original effect")}
        if omitted!=(e.Disposition=="unrepresented"&&e.Phase=="source_only")||
            !omitted&&(e.Disposition!="represented"||e.Phase!="task"){
            return fmt.Errorf("different actual generated subset original effect partition")
        }
        used[key]=true;return nil
    }
    // Actual original top-level global declaration identity, even
    // though an explicit approved private row will not get an IR slot.
    vars:=map[*types.Var]typedIRStockStartupLocalSite{}
    explicit:=map[*ast.FuncDecl]typedIRStockStartupLocalSite{}
    for _,file:=range source.Files{
        if file==nil{return nil,fmt.Errorf("missing actual generated subset file")}
        for _,decl:=range file.Decls{
            if gd,ok:=decl.(*ast.GenDecl);ok&&gd.Tok==token.VAR{
                for _,raw:=range gd.Specs{
                    v,ok:=raw.(*ast.ValueSpec);if !ok{return nil,fmt.Errorf("different actual generated subset Var source")}
                    for _,name:=range v.Names{
                        if name==nil{return nil,fmt.Errorf("missing actual generated subset Var name")}
                        obj,_:=source.Info.Defs[name].(*types.Var)
                        if obj==nil||obj.Pkg()!=source.Type||obj.Name()!=name.Name||
                            obj.Name()=="_"||source.Type.Scope().Lookup(obj.Name())!=obj{return nil,fmt.Errorf("different actual generated subset Var identity")}
                        key,err:=typedIRDependencyCapsuleSubsetLexicalSite(p,source,name,"variable",name.Name);if err!=nil{return nil,err}
                        if _,exists:=vars[obj];exists{return nil,fmt.Errorf("duplicate actual generated subset Var")}
                        vars[obj]=key
                    }
                }
            }
            if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name!=nil&&fn.Name.Name=="init"{
                if fn.Body==nil{return nil,fmt.Errorf("different actual generated subset explicit init body")}
                key,err:=typedIRDependencyCapsuleSubsetLexicalSite(p,source,fn.Name,"init","init");if err!=nil{return nil,err}
                if _,exists:=explicit[fn];exists{return nil,fmt.Errorf("duplicate actual generated subset explicit init")}
                explicit[fn]=key
            }
        }
    }
    // Original checker order is not the physical lexical Var order.
    // Keep the same actual pointer identities, with no supplied ordinal.
    original:=map[*types.Initializer]int{}
    for ordinal,init:=range source.Info.InitOrder{
        if init==nil||init.Rhs==nil||len(init.Lhs)==0{return nil,fmt.Errorf("missing actual generated subset original InitOrder row")}
        if _,exists:=original[init];exists{return nil,fmt.Errorf("duplicate actual original InitOrder row")}
        original[init]=ordinal
    }
    retained:=map[*types.Initializer]bool{}
    retainedVars:=map[*types.Var]bool{}
    groupOmitted:=map[*types.Initializer]*typedIRSelectedPrivateInitializerReceipt{}
    explicitSeen:=map[*ast.FuncDecl]bool{}
    prev,prevOmitted:=-1,-1
    for _,group:=range groups{
        if group.source!=source{return nil,fmt.Errorf("different actual generated subset group owner")}
        if group.decl!=nil{
            key,ok:=explicit[group.decl]
            if !ok||explicitSeen[group.decl]||len(group.rows)!=0||len(group.ordinals)!=0||len(group.omitted)!=0{
                return nil,fmt.Errorf("different actual represented explicit init")
            }
            explicitSeen[group.decl]=true
            if err:=use(key,false);err!=nil{return nil,err}
            continue
        }
        if len(group.ordinals)!=len(group.rows){return nil,fmt.Errorf("missing actual original retained initializer ordinals")}
        for j,init:=range group.rows{
            ordinal,ok:=original[init]
            if !ok||ordinal<=prev||group.ordinals[j]!=ordinal||retained[init]{return nil,fmt.Errorf("different actual retained original InitOrder partition")}
            prev=ordinal;retained[init]=true
            for _,v:=range init.Lhs{
                key,ok:=vars[v];if !ok||retainedVars[v]{return nil,fmt.Errorf("different actual retained original initializer Var")}
                retainedVars[v]=true
                if err:=use(key,false);err!=nil{return nil,err}
            }
        }
        for _,receipt:=range group.omitted{
            if receipt==nil||receipt.pkg!=source||receipt.initializer==nil{return nil,fmt.Errorf("missing actual grouped omitted original initializer")}
            ordinal,ok:=original[receipt.initializer]
            if !ok||ordinal<=prevOmitted||receipt.ordinal!=ordinal||groupOmitted[receipt.initializer]!=nil{
                return nil,fmt.Errorf("different actual original grouped omitted initializer order")
            }
            prevOmitted=ordinal;groupOmitted[receipt.initializer]=receipt
        }
    }
    if len(explicit)!=len(explicitSeen){return nil,fmt.Errorf("unrepresented generated subset explicit init")}
    var partSHA string
    private:=map[string]typedIRDependencyCapsulePrivateInitializerSpec{}
    for _,row:=range spec.PrivateInitializers{private[row.ID]=row}
    omittedCount:=0
    if len(private)!=0{
        if partition==nil||partition.capsule!=f.plan||partition.disposition!=f.plan.localDisposition||
            partition.compiler!=p.Compiler||!typedIRManualCanonicalDigest(partition.sourceSHA){
            return nil,fmt.Errorf("missing actual checked generated subset private initializer transaction")
        }
        owner:=partition.owners[o.path]
        if owner==nil||owner.pkg!=source||owner.outer!=spec||owner.info!=source.Info||owner.checked!=source.Type||
            len(owner.initializers)!=len(source.Info.InitOrder){return nil,fmt.Errorf("different actual original private initializer owner")}
        partSHA=partition.sourceSHA
        for ordinal,row:=range owner.initializers{
            if row.ordinal!=ordinal||row.initializer!=source.Info.InitOrder[ordinal]{
                return nil,fmt.Errorf("different checked original initializer pointer order")
            }
            receipt:=row.omitted
            if receipt==nil{
                if !retained[row.initializer]{return nil,fmt.Errorf("missing complete actual represented original initializer row")}
                continue
            }
            input,ok:=private[receipt.id]
            if !ok||receipt.pkg!=source||receipt.ordinal!=ordinal||receipt.initializer!=row.initializer||
                len(row.initializer.Lhs)!=1||row.initializer.Lhs[0]!=receipt.variable||
                receipt.spec!=input||retained[row.initializer]||retainedVars[receipt.variable]||
                partition.byVar[receipt.variable]!=receipt||partition.byInitializer[row.initializer]!=receipt||
                groupOmitted[row.initializer]!=receipt{
                return nil,fmt.Errorf("different actual private singleton initializer partition")
            }
            key,ok:=vars[receipt.variable];if !ok{return nil,fmt.Errorf("missing actual original private global source effect")}
            if err:=use(key,true);err!=nil{return nil,err}
            delete(private,receipt.id);omittedCount++
        }
        if len(private)!=0{return nil,fmt.Errorf("unmatched explicit private initializer input")}
    }
    if len(original)!=len(retained)+omittedCount||len(vars)!=len(retainedVars)+omittedCount||len(groupOmitted)!=omittedCount{
        // This first generated subset profile requires every original
        // lexical Var effect to be an actual represented/omitted
        // checked initializer. It never invents a zero-value task.
        return nil,fmt.Errorf("different complete original generated subset global/initializer effect census")
    }
    actualForeign:=spec.ForeignSource.packageSpec(o.path)
    for _,a:=range actualForeign.AssemblyFiles{
        if foreign.physical==nil{return nil,fmt.Errorf("missing actual foreign physical source receipt")}
        raw:=foreign.physical.assemblyBytes[a.File]
        if len(raw)!=a.Bytes||typedIRManualDigest(raw)!=a.SHA256{return nil,fmt.Errorf("different actual generated subset selected assembly source")}
        key:=typedIRStockStartupLocalSite{file:filepath.Base(filepath.FromSlash(a.File)),offset:0,kind:"foreign",name:"assembly"}
        if err:=use(key,true);err!=nil{return nil,err}
    }
    byID:=map[string]*typedIRSelectedBodylessReceipt{}
    for origin,receipt:=range foreign.bodylessOrigins{
        if receipt==nil||receipt.origin!=origin||origin==nil||receipt.pkg==nil{return nil,fmt.Errorf("different actual checked selected bodyless declaration")}
        if receipt.pkg!=source{continue}
        if byID[receipt.id]!=nil{return nil,fmt.Errorf("duplicate actual checked selected bodyless declaration")}
        byID[receipt.id]=receipt
    }
    for _,fn:=range actualForeign.BodylessFunctions{
        receipt:=byID[fn.ID]
        if receipt==nil||receipt.decl==nil||receipt.decl.Name==nil||receipt.decl.Body!=nil||
            source.Info.Defs[receipt.decl.Name]!=receipt.origin||receipt.goFile!=fn.GoFile||receipt.goSHA256!=fn.GoSHA256||
            receipt.declarationStart!=fn.DeclarationStart||receipt.declarationEnd!=fn.DeclarationEnd||
            receipt.declarationSHA256!=fn.DeclarationSHA256||receipt.asmSymbol!=fn.AsmSymbol||
            receipt.directiveStart!=fn.DirectiveStart||receipt.directiveEnd!=fn.DirectiveEnd||
            receipt.directiveSHA256!=fn.DirectiveSHA256{return nil,fmt.Errorf("different actual generated subset original bodyless declaration source")}
        key,err:=typedIRDependencyCapsuleSubsetLexicalSite(p,source,receipt.decl.Name,"bodyless",receipt.origin.Name());if err!=nil{return nil,err}
        if err=use(key,true);err!=nil{return nil,err}
        directive:=typedIRStockStartupLocalSite{file:filepath.Base(filepath.FromSlash(fn.GoFile)),offset:fn.DirectiveStart,kind:"directive",name:"//go:noescape"}
        if err=use(directive,true);err!=nil{return nil,err}
        delete(byID,fn.ID)
    }
    if len(byID)!=0||len(used)!=len(declared){return nil,fmt.Errorf("unmatched complete generated subset original source-effect row")}
    if len(census.local)+len(census.blockers)!=len(census.effects){return nil,fmt.Errorf("different actual generated subset lexical effect census")}
    // Data is the original exact source and whole partition, not an
    // invented native action. Include actual group source spans already
    // validated by the C local-init group receipt in the final binder.
    specSHA,err:=typedIRDependencyCapsuleJSONDigest(spec);if err!=nil{return nil,err}
    effectsSHA,err:=typedIRDependencyCapsuleJSONDigest(census.effects);if err!=nil{return nil,err}
    sourceSHA:=typedIRDependencyCapsuleDigest(f.plan.digest,o.sourceSHA,specSHA,effectsSHA,
        partSHA,foreign.sourceSHA,strconv.Itoa(len(retained)),strconv.Itoa(omittedCount),
        "actual checked generated subset source census; no observer grant")
    omitted:=[]typedIRDependencyCapsuleEffectSpec{}
    for _,e:=range census.effects{if e.Disposition=="unrepresented"{omitted=append(omitted,e)}}
    return &typedIRDependencyCapsuleSubsetSourceEffects{owner:o,source:source,spec:spec,census:census,partition:partition,
        foreign:foreign,sourceSHA:sourceSHA,omitted:omitted},nil
}

// Ensure a later local effect binding did not substitute any original
// source policy, lexical effect order or checked-source evidence.
func(a *typedIRDependencyCapsuleSubsetSourceEffects) same(b *typedIRDependencyCapsuleSubsetSourceEffects)bool{
    return a!=nil&&b!=nil&&a.owner==b.owner&&a.source==b.source&&a.spec==b.spec&&
        a.partition==b.partition&&a.foreign==b.foreign&&a.sourceSHA==b.sourceSHA&&
        reflect.DeepEqual(a.census,b.census)&&reflect.DeepEqual(a.omitted,b.omitted)
}
