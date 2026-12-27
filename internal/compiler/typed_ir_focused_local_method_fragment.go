package compiler

// A second, explicit report-only fragment shape: a verified private
// checked pointer-receiver method with no opaque or dynamic calls and
// a proved returned receiver slice descriptor. No ordinary startup,
// provider, project or application authority is granted.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "strings"
)

type typedIRFocusedMethodFragmentABI struct{
    GoType string `json:"go_type"`
    RustType string `json:"rust_type"`
}
type typedIRFocusedMethodFragmentField struct{
    Ordinal int `json:"ordinal"`
    GoName string `json:"go_name"`
    GoType string `json:"go_type"`
    RustName string `json:"rust_name"`
    RustType string `json:"rust_type"`
}
type typedIRFocusedMethodFragmentRecord struct{
    Type IRTypeID `json:"type_id"`
    GoType string `json:"go_type"`
    GoOwner string `json:"go_owner,omitempty"`
    RustName string `json:"rust_name"`
    RustSHA256 string `json:"rust_sha256"`
    Fields []typedIRFocusedMethodFragmentField `json:"fields"`
}
type typedIRFocusedMethodFragmentAsset struct{
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
}
type typedIRFocusedMethodFragmentMetadataType struct{
    Type IRTypeID `json:"type_id"`
    CanonicalLenSymbols []IRSymbolID `json:"canonical_len_symbols"`
    CanonicalLenUses int `json:"canonical_len_uses"`
    CanonicalMapLenUses int `json:"canonical_map_len_uses,omitempty"`
}
type typedIRFocusedLocalMethodFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    ReturnedReceiverDescriptor typedIRArchiveLocalIRReturnedReceiverDescriptor `json:"returned_receiver_descriptor"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

// The ordinary lowerer interns the canonical len builtin's
// go/types Invalid marker as its symbol metadata, even though IRLen
// carries an actual typed slice operand and int result. The ordinary
// memory renderer consumes those physical types, not the builtin's
// marker. Exclude only this exact nondemanded metadata type after a
// complete physical type/symbol census; never render an invalid value.
func typedIRFocusedMethodInvalidMetadataDemand(p *IRProgram,f *IRFunction,id IRTypeID)([]IRSymbolID,error){
    fail:=func(reason string)([]IRSymbolID,error){return nil,fmt.Errorf("invalid method metadata type %d: %s",id,reason)}
    if p==nil||f==nil||id==0||int(id)>=len(p.Types)||len(p.Symbols)==0||len(f.Values)==0||len(f.Places)==0||len(f.Blocks)==0{return fail("different actual metadata type")}
    row:=p.Types[id]
    if row.ID!=id||row.Kind!=IRTypeBasic||row.Basic!=types.Invalid||row.Go!=types.Typ[types.Invalid]{
        return fail("not canonical Go invalid metadata")
    }
    for _,typ:=range p.Types[1:]{
        if typ.Underlying==id||typ.Elem==id||typ.Key==id||typ.Receiver==id||typ.RangeSource==id||typ.RangeKey==id||typ.RangeValue==id{return fail("demanded type component")}
        for _,t:=range typ.Params{if t==id{return fail("demanded signature parameter")}}
        for _,t:=range typ.Results{if t==id{return fail("demanded signature result")}}
        for _,field:=range typ.Fields{if field.Type==id{return fail("demanded record/tuple field")}}
    }
    if f.Signature==id{return fail("demanded method signature")}
    demandedSymbol:=func(symbol IRSymbolID)bool{
        return symbol!=0&&int(symbol)<len(p.Symbols)&&p.Symbols[symbol].Type==id
    }
    for _,symbol:=range []IRSymbolID{f.Symbol,f.Receiver,f.RangeDeferOwner}{if demandedSymbol(symbol){return fail("demanded method symbol")}}
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
        for _,symbol:=range group{if demandedSymbol(symbol){return fail("demanded method storage symbol")}}
    }
    for _,value:=range f.Values[1:]{if value.Type==id{return fail("demanded runtime value")}}
    for _,place:=range f.Places[1:]{if place.Type==id||demandedSymbol(place.Symbol){return fail("demanded runtime place")}}
    symbols:=[]IRSymbolID{}
    allowed:=map[IRSymbolID]bool{}
    for _,symbol:=range p.Symbols[1:]{
        if symbol.Type!=id{continue}
        if symbol.ID==0||symbol.Kind!=IRSymbolBuiltin||symbol.Name!="len"||symbol.Object!=types.Universe.Lookup("len")||
            symbol.Object.Type()!=row.Go||symbol.Global||symbol.External{return fail(fmt.Sprintf("noncanonical invalid symbol metadata %d %s kind %d",symbol.ID,symbol.Name,symbol.Kind))}
        symbols=append(symbols,symbol.ID);allowed[symbol.ID]=true
    }
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Type==id||op.DeclaringReceiver==id{return fail("demanded physical instruction type")}
        if demandedSymbol(op.Symbol)&&(op.Op!=IRLen||!allowed[op.Symbol]){return fail("demanded non-len operation symbol")}
        if len(op.SelectCases)!=0{return fail("unproved physical select metadata")}
    }}
    return symbols,nil
}

func typedIRFocusedMethodInvalidLenMetadata(p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,id IRTypeID)(typedIRFocusedMethodFragmentMetadataType,error){
    return typedIRFocusedMethodInvalidLenMetadataWithMap(p,f,root,id,nil)
}
func typedIRFocusedMethodInvalidLenMetadataWithMap(p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,id IRTypeID,mapFormal *types.Var)(typedIRFocusedMethodFragmentMetadataType,error){
    out:=typedIRFocusedMethodFragmentMetadataType{Type:id,CanonicalLenSymbols:[]IRSymbolID{}}
    symbols,err:=typedIRFocusedMethodInvalidMetadataDemand(p,f,id)
    if err!=nil{return out,err}
    if root==nil||root.owner==nil||root.owner.Info==nil||root.decl==nil||root.decl.Body==nil||f.File==0{
        return out,fmt.Errorf("missing actual invalid len source metadata owner")
    }
    info:=root.owner.Info
    sites:=map[IRSpan]types.Type{}
    mapSites:=map[IRSpan]*ast.Ident{}
    mapSymbol:=IRSymbolID(0)
    if mapFormal!=nil{
        if !types.Identical(mapFormal.Type(),types.NewMap(types.Typ[types.Uint32],types.NewStruct(nil,nil)))||len(f.Params)!=2||
            f.Params[1]==0||int(f.Params[1])>=len(p.Symbols)||p.Symbols[f.Params[1]].Object!=mapFormal{
            return out,fmt.Errorf("different exact private len map formal")
        }
        mapSymbol=f.Params[1]
    }
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        call,ok:=node.(*ast.CallExpr);if !ok{return true}
        name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok||info.Uses[name]!=types.Universe.Lookup("len"){return true}
        if len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(info.TypeOf(call),types.Typ[types.Int]){return true}
        t:=info.TypeOf(call.Args[0])
        if t!=nil{
            span:=p.Span(f.File,call)
            if _,ok:=t.Underlying().(*types.Slice);ok{sites[span]=t}
            if mapFormal!=nil&&types.Identical(t,mapFormal.Type()){
                arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
                if ok&&info.Uses[arg]==mapFormal{sites[span]=t;mapSites[span]=arg}
            }
        }
        return true
    })
    allowed:=map[IRSymbolID]bool{};for _,symbol:=range symbols{allowed[symbol]=true}
    seen:=map[IRSpan]bool{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if !allowed[op.Symbol]{continue}
        source,ok:=sites[op.Span]
        if !ok||seen[op.Span]||op.Op!=IRLen||len(op.Inputs)!=1||len(op.Results)!=1||op.Type==0||int(op.Type)>=len(p.Types)||
            !types.Identical(p.Types[op.Type].Go,types.Typ[types.Int])||
            op.Inputs[0]==0||int(op.Inputs[0])>=len(f.Values)||op.Results[0]==0||int(op.Results[0])>=len(f.Values){
            return out,fmt.Errorf("different actual checked len metadata operation")
        }
        input,result:=f.Values[op.Inputs[0]],f.Values[op.Results[0]]
        if input.Type==0||int(input.Type)>=len(p.Types)||result.Type!=op.Type||
            !types.Identical(p.Types[input.Type].Go,source){return out,fmt.Errorf("different actual checked len operand/result type")}
        if arg:=mapSites[op.Span];arg!=nil{
            // The private map extension is only the actual immutable
            // map formal loaded into this physical len operand.
            count:=0
            for _,candidate:=range block.Instrs{
                for _,result:=range candidate.Results{if result==op.Inputs[0]{
                    if candidate.Op!=IRLoad||candidate.Span!=p.Span(f.File,arg)||len(candidate.Places)!=1||
                        candidate.Places[0]==0||int(candidate.Places[0])>=len(f.Places){return out,fmt.Errorf("different actual len map operand load")}
                    slot:=f.Places[candidate.Places[0]]
                    if slot.Kind!=IRPlaceSymbol||slot.Symbol!=mapSymbol||slot.Type!=p.Symbols[mapSymbol].Type{
                        return out,fmt.Errorf("different actual len map formal slot")
                    }
                    count++
                }}
            }
            if count!=1{return out,fmt.Errorf("missing unique actual len map formal load")}
            out.CanonicalMapLenUses++
        }
        seen[op.Span]=true;out.CanonicalLenUses++
    }}
    if len(seen)!=len(sites){return out,fmt.Errorf("incomplete actual checked len metadata census")}
    out.CanonicalLenSymbols=append(out.CanonicalLenSymbols,symbols...)
    return out,nil
}

// The complete checked receiver record, including every unobserved
// field and every imported nominal value record, must stay in the
// renderer's concrete representation. This bounded data grammar is
// not a projection of the receiver and does not grant construction or
// emission for arbitrary Go types.
func typedIRFocusedMethodFragmentDataTypes(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,receiver types.Type,signature IRTypeID,
    metadata *[]typedIRFocusedMethodFragmentMetadataType)error{
    return typedIRFocusedMethodSearchDataTypes(l,entries,p,f,root,receiver,signature,metadata,nil,nil)
}

// The optional search proof permits only its standalone actual map
// formal and one verified []uint32 range state; receiver record grammar
// remains exactly no-map.
func typedIRFocusedMethodSearchDataTypes(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,receiver types.Type,signature IRTypeID,
    metadata *[]typedIRFocusedMethodFragmentMetadataType,search *typedIRFocusedMethodBinarySearch,mapFormal *types.Var)error{
    return typedIRFocusedMethodDataTypes(l,entries,p,f,root,receiver,signature,metadata,search,mapFormal,nil)
}
func typedIRFocusedMethodDataTypes(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,receiver types.Type,signature IRTypeID,
    metadata *[]typedIRFocusedMethodFragmentMetadataType,search *typedIRFocusedMethodBinarySearch,mapFormal *types.Var,
    closure *typedIRFocusedClosureTypeScope)error{
    if l==nil||p==nil||f==nil||root==nil||metadata==nil||l.c!=p.Compiler||l.sizes==nil||p.GoSizes==nil||
        l.sizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.IntBits!=64||
        len(p.Types)<=1||len(p.Types)>256{return fmt.Errorf("different bounded checked method type graph")}
    owners:=map[*types.Package]bool{}
    checkOwner:=func(named *types.Named)bool{
        obj:=named.Obj()
        if obj==nil||obj.Pkg()==nil||named.Origin()!=named||
            typedIRParamLen(named.TypeParams())!=0||(named.TypeArgs()!=nil&&named.TypeArgs().Len()!=0)||
            obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{return false}
        pkg:=obj.Pkg()
        if owners[pkg]{return true}
        row:=entries[pkg.Path()]
        if row==nil||row.Package!=pkg.Path()||row.Status!="source_typechecked"{return false}
        actual,err:=l.check(pkg.Path())
        if err!=nil||actual!=pkg||!pkg.Complete(){return false}
        owners[pkg]=true
        return true
    }
    seen:=map[types.Type]uint8{}
    work:=0
    var visit func(types.Type,int,bool)bool
    visit=func(t types.Type,depth int,rootPointer bool)bool{
        work++
        if t==nil||work>4096||depth>48{return false}
        t=types.Unalias(t)
        if x,ok:=t.(*types.Pointer);ok{
            return rootPointer&&types.Identical(t,receiver)&&visit(x.Elem(),depth+1,false)
        }
        if seen[t]!=0{return seen[t]==2}
        seen[t]=1
        switch x:=t.(type){
        case *types.Basic:
            if x.Info()&(types.IsBoolean|types.IsInteger)==0{return false}
        case *types.Named:
            if !checkOwner(x)||!visit(x.Underlying(),depth+1,false){return false}
        case *types.Slice:
            if !visit(x.Elem(),depth+1,false){return false}
        case *types.Array:
            if x.Len()<0||x.Len()>4096||!visit(x.Elem(),depth+1,false){return false}
        case *types.Struct:
            if x.NumFields()>128{return false}
            for j:=0;j<x.NumFields();j++{
                if x.Field(j).Embedded()||!visit(x.Field(j).Type(),depth+1,false){return false}
            }
        default:return false
        }
        seen[t]=2
        return true
    }
    if !visit(receiver,0,true){return fmt.Errorf("unproved complete checked receiver record type")}
    if search!=nil&&(search.program!=p||mapFormal==nil||
        !types.Identical(mapFormal.Type(),types.NewMap(types.Typ[types.Uint32],types.NewStruct(nil,nil)))){
        return fmt.Errorf("different exact private search method map formal")
    }
    countMap,countRange:=0,0
    actualType:=func(id IRTypeID,want types.Type)bool{
        return id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,want)
    }
    signatures:=map[IRTypeID]bool{}
    var closureSlice,closureElement types.Type
    var errorType,errorInterface types.Type
    if closure!=nil{
        if search!=nil||mapFormal!=nil||closure.proof==nil||closure.child==nil||closure.proof.root!=root||closure.child.Decl!=closure.proof.child.decl||
            len(f.Params)!=2||f.Params[1]==0||int(f.Params[1])>=len(p.Symbols)||closure.child.Signature==0||!actualType(signature,closure.proof.rootSig)||!actualType(closure.child.Signature,closure.proof.childSig){
            return fmt.Errorf("different exact private closure type profile")
        }
        c:=closure.proof
        closureSlice=c.resultSlice;closureElement=c.resultSlice.Underlying().(*types.Slice).Elem()
        errorType=types.Universe.Lookup("error").Type();errorInterface=errorType.Underlying()
        signatures[signature]=true;signatures[closure.child.Signature]=true
        callback:=p.Symbols[f.Params[1]].Type
        if !actualType(callback,c.callbackSig){return fmt.Errorf("different actual closure callback type")}
        signatures[callback]=true
        found:=0
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op==IRMethodRef{
                if !actualType(op.Type,c.boundSig){return fmt.Errorf("different actual closure bound signature")}
                found++;signatures[op.Type]=true
            }
        }}
        if found!=1{return fmt.Errorf("different actual closure bound signature census")}
    }
    for j:=1;j<len(p.Types);j++{
        row:=p.Types[j]
        if row.ID!=IRTypeID(j){return fmt.Errorf("different actual private method IR type")}
        if row.Go==nil{
            source,value:=types.Type(types.NewSlice(types.Typ[types.Uint32])),types.Type(types.Typ[types.Uint32])
            if closure!=nil{source,value=closureSlice,closureElement}
            if (search==nil&&closure==nil)||row.Kind!=IRTypeRangeState||
                !actualType(row.RangeSource,source)||!actualType(row.RangeKey,types.Typ[types.Int])||!actualType(row.RangeValue,value){
                return fmt.Errorf("different actual private method IR type")
            }
            countRange++;continue
        }
        if search!=nil&&types.Identical(row.Go,mapFormal.Type()){
            if row.Kind!=IRTypeMap||!actualType(row.Key,types.Typ[types.Uint32])||
                !actualType(row.Elem,types.NewStruct(nil,nil)){return fmt.Errorf("different actual private map type")}
            countMap++;continue
        }
        // A function's canonical signature is metadata, not a stored
        // callable. No operation of this fragment can form a callable.
        if row.Kind==IRTypeSignature{
            if closure!=nil{
                if !signatures[row.ID]{return fmt.Errorf("different actual private closure callable/signature type")}
            }else if row.ID!=signature&&(search==nil||row.ID!=search.plan.signature){return fmt.Errorf("different actual private method signature metadata")}
            continue
        }
        if closure!=nil&&(row.Go==errorType||row.Go==errorInterface){
            if row.Go==errorType&&(row.Kind!=IRTypeNamed||!actualType(row.Underlying,errorInterface))||
                row.Go==errorInterface&&row.Kind!=IRTypeInterface{return fmt.Errorf("different actual canonical private error carrier")}
            continue
        }
        if row.Go==types.Typ[types.Invalid]{
            evidence,err:=typedIRFocusedMethodInvalidLenMetadataWithMap(p,f,root,row.ID,mapFormal)
            if err!=nil{return err}
            if closure!=nil{
                if evidence.CanonicalLenUses!=0||evidence.CanonicalMapLenUses!=0{return fmt.Errorf("closure root acquired builtin metadata operation")}
                evidence,err=typedIRFocusedMethodInvalidLenMetadata(p,closure.child,closure.proof.child,row.ID)
                if err!=nil{return err}
            }
            *metadata=append(*metadata,evidence)
            continue
        }
        if !visit(row.Go,0,types.Identical(row.Go,receiver)){return fmt.Errorf("unproved private method concrete data type %d",row.ID)}
    }
    if search!=nil&&(countMap!=1||countRange!=1){return fmt.Errorf("different exact standalone private map/range type census")}
    if closure!=nil&&(countMap!=0||countRange!=1){return fmt.Errorf("different exact private closure slice range type census")}
    return nil
}


// Count repeated by-value layout edges, not merely distinct checked
// types. Memoize expanded cost, charge each referenced occurrence, and
// cap the aggregate before invoking ordinary record layout.
func typedIRFocusedMethodExpandedLayoutWork(roots []types.Type)error{
    const limit=8192
    memo:=map[types.Type]int{}
    active:=map[types.Type]bool{}
    var cost func(types.Type)(int,bool)
    cost=func(raw types.Type)(int,bool){
        if raw==nil{return 0,false}
        t:=types.Unalias(raw)
        if n,ok:=memo[t];ok{return n,true}
        if active[t]{return 0,false}
        active[t]=true
        defer delete(active,t)
        total:=1
        add:=func(child types.Type,n int)bool{
            unit,ok:=cost(child)
            if !ok||n<1||unit<1||n>(limit-total)/unit{return false}
            total+=n*unit
            return true
        }
        switch x:=t.(type){
        case *types.Named:
            if !add(x.Underlying(),1){return 0,false}
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{if !add(x.Field(j).Type(),1){return 0,false}}
        case *types.Array:
            if x.Len()<0||x.Len()>4096||!add(x.Elem(),max(1,int(x.Len()))){return 0,false}
        case *types.Basic,*types.Pointer,*types.Slice:
        default:return 0,false
        }
        memo[t]=total
        return total,true
    }
    total:=0
    if len(roots)>64{return fmt.Errorf("focused method expanded layout work exceeds bound")}
    for _,t:=range roots{
        n,ok:=cost(t)
        if !ok||n>limit-total{return fmt.Errorf("focused method expanded layout work exceeds bound")}
        total+=n
    }
    return nil
}

func typedIREmitFocusedLocalMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalMethodFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalMethodFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused method fragment: %s",reason)}
    if budget==nil||p==nil||p.Compiler==nil||l==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||scope==nil||
        scope.program!=p||scope.root!=root||!scope.matchesBoundMethod(p,b,root.origin)||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.file==nil||root.decl==nil||root.decl.Body==nil||
        root.origin==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Decl!=root.decl||f.Body!=root.decl.Body||f.Receiver==0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(b.Graph.Instances())!=1||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        local==nil||local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=1||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=len(f.Blocks)-1||local.Values!=len(f.Values)-1||
        local.Places!=len(f.Places)-1||len(f.Blocks)>257||len(f.Values)>8193||len(f.Places)>8193{
        return fail("exact private no-stock method and verified returned descriptor")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        !typedIRDiagnosticConcreteReceiver(p,f,inst){return fail("exact actual checked method instance/receiver")}
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    if err!=nil||owner==nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||len(f.Params)!=1||len(f.Results)!=1{
        return fail("exact bounded checked method ABI")
    }
    param,ok:=sig.Params().At(0).Type().Underlying().(*types.Basic)
    if !ok||param.Info()&types.IsInteger==0{return fail("exact checked integer method parameter")}
    result,ok:=sig.Results().At(0).Type().Underlying().(*types.Slice)
    if !ok||!typedIRArchiveFocusReferenceFreeRangeElement(result.Elem()){return fail("returned slice element is not checked reference-free data")}
    if root.row.Role!="method"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||len(root.raw.raw)>8<<20||
        externalSHA(root.raw.raw)!=root.fileSHA{return fail("exact original physical method source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return fail("same actual complete checked method declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodFragmentDataTypes(l,entries,p,f,root,sig.Recv().Type(),f.Signature,&metadata);err!=nil{return nil,err}
    // No stock, dynamic or deferred call, address formation, or
    // mutable projected storage enters this fragment. Verify its exact
    // returned descriptor dataflow again against the actual frame.
    alias:=local.ReturnedReceiverDescriptors[0]
    if alias.Field==0||alias.Index==0||alias.RootField==0||alias.Descriptor==0||alias.ReturnBlock==0||
        int(alias.Field)>=len(f.Places)||int(alias.Index)>=len(f.Places)||int(alias.RootField)>=len(f.Places)||
        int(alias.Descriptor)>=len(f.Values)||int(alias.ReturnBlock)>=len(f.Blocks)||!alias.Source.Known{
        return fail("different returned descriptor receipt identity")
    }
    field,index,rootField:=f.Places[alias.Field],f.Places[alias.Index],f.Places[alias.RootField]
    if field.Kind!=IRPlaceField||field.Parent!=alias.Index||index.Kind!=IRPlaceIndex||index.Parent!=0||index.Base==0||index.Index==0||
        rootField.Kind!=IRPlaceField||rootField.Parent==0||int(rootField.Parent)>=len(f.Places)||
        field.Span.File!=f.File||field.Span.Start!=alias.Source.Start||field.Span.End!=alias.Source.End||
        field.Type==0||int(field.Type)>=len(p.Types)||p.Types[field.Type].Go==nil||
        !types.Identical(p.Types[field.Type].Go,sig.Results().At(0).Type()){
        return fail("different returned receiver field and descriptor source")
    }
    producers:=map[IRValueID]IRInstr{}
    total:=0
    for _,block:=range f.Blocks[1:]{
        for _,op:=range block.Instrs{
            total++;if total>8192{return fail("private method operation extent")}
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRConvert,IRLen,IRBinary,IRIsNil:
            default:return fail("unproved private method operation")
            }
            if op.Op==IRStore{
                if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail("different private method store")}
                place:=f.Places[op.Places[0]]
                if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Symbol==f.Receiver||
                    place.Symbol==f.Params[0]||p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External{
                    return fail("private method acquired nonlocal or receiver mutation")
                }
            }
            for _,id:=range op.Results{
                if _,exists:=producers[id];exists{return fail("nonunique private method value producer")}
                producers[id]=op
            }
        }
    }
    if total!=local.Instructions{return fail("different verified private method instruction census")}
    rootLoad,ok:=producers[index.Base]
    if !ok||rootLoad.Op!=IRLoad||len(rootLoad.Places)!=1||rootLoad.Places[0]!=rootField.ID{
        return fail("different receiver descriptor index base")
    }
    deref:=f.Places[rootField.Parent]
    pointerLoad,ok:=producers[deref.Base]
    if deref.Kind!=IRPlaceDeref||deref.Parent!=0||!ok||pointerLoad.Op!=IRLoad||len(pointerLoad.Places)!=1||
        pointerLoad.Places[0]==0||int(pointerLoad.Places[0])>=len(f.Places){
        return fail("different actual receiver pointer ancestor")
    }
    pointerSlot:=f.Places[pointerLoad.Places[0]]
    if pointerSlot.Kind!=IRPlaceSymbol||pointerSlot.Symbol!=f.Receiver{return fail("different actual receiver slot ancestor")}
    indexLoad,ok:=producers[index.Index]
    if !ok||indexLoad.Op!=IRLoad||len(indexLoad.Places)!=1||indexLoad.Places[0]==0||int(indexLoad.Places[0])>=len(f.Places){
        return fail("different actual private index slot load")
    }
    indexSlot:=f.Places[indexLoad.Places[0]]
    if indexSlot.Kind!=IRPlaceSymbol||indexSlot.Symbol==0||int(indexSlot.Symbol)>=len(p.Symbols)||
        p.Symbols[indexSlot.Symbol].Global||p.Symbols[indexSlot.Symbol].External{return fail("different actual private index slot")}
    load,ok:=producers[alias.Descriptor]
    if !ok||load.Op!=IRLoad||len(load.Places)!=1||load.Places[0]!=field.ID{return fail("different returned descriptor load")}
    returned:=0
    for _,block:=range f.Blocks[1:]{
        for _,op:=range block.Instrs{
            for _,id:=range op.Inputs{if id==alias.Descriptor{return fail("returned descriptor acquired another operand use")}}
        }
        if block.Term.Kind!=IRReturn{continue}
        if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{return fail("different direct method return")}
        id:=block.Term.Inputs[0]
        if id==0||int(id)>=len(f.Values)||f.Values[id].Type!=field.Type{return fail("different actual method result descriptor type")}
        if id==alias.Descriptor{
            if block.ID!=alias.ReturnBlock{return fail("different actual returned descriptor block")}
            returned++
        }else if producer,ok:=producers[id];!ok||producer.Op!=IRZero{
            return fail("private method acquired another nonnil result descriptor")
        }
    }
    if returned!=1{return fail("missing exact returned receiver descriptor")}
    for _,place:=range f.Places[1:]{
        if place.Base==alias.Descriptor||place.Index==alias.Descriptor{return fail("returned descriptor acquired projected use")}
        if place.Kind==IRPlaceSymbol&&(place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
            p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External){return fail("private method acquired nonlocal storage")}
    }
    data,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,nil,metadata,budget)
    if err!=nil{return nil,err}
    return &typedIRFocusedLocalMethodFragmentReceipt{Declaration:row,RustSymbol:data.RustSymbol,Rust:data.Rust,
        RustSHA256:data.RustSHA256,TypesRust:data.TypesRust,TypesRustSHA256:data.TypesRustSHA256,
        Receiver:data.Receiver,Params:data.Params,Results:data.Results,Records:data.Records,RuntimeAssets:data.RuntimeAssets,
        MetadataOnlyTypes:metadata,ReturnedReceiverDescriptor:alias},nil
}

// Shared rendering data is not a capability: callers must prove the exact
// no-stock alias or canonical private search method separately before use.
type typedIRFocusedMethodFragmentRenderData struct {
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
}
func typedIRRenderFocusedMethodFragment(l *typedIRLoader,p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,
    row typedIRArchiveDiagnosticSourceDeclaration,search *typedIRFocusedMethodBinarySearch,metadata []typedIRFocusedMethodFragmentMetadataType,budget *typedIRArchiveFocusBudget)(*typedIRFocusedMethodFragmentRenderData,error){
    return typedIRRenderFocusedMethodFragmentWithClosure(l,p,f,root,row,search,metadata,budget,nil)
}
func typedIRRenderFocusedMethodFragmentWithClosure(l *typedIRLoader,p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl,
    row typedIRArchiveDiagnosticSourceDeclaration,search *typedIRFocusedMethodBinarySearch,metadata []typedIRFocusedMethodFragmentMetadataType,
    budget *typedIRArchiveFocusBudget,closure *typedIRFocusedClosureRenderScope)(*typedIRFocusedMethodFragmentRenderData,error){
    fail:=func(reason string)(*typedIRFocusedMethodFragmentRenderData,error){return nil,fmt.Errorf("unproved private method rendering: %s",reason)}
    // Ordinary typed record declarations and the ordinary function
    // renderer run in this disposable scope, not the ordinary emitter.
    emitter:=irRustEmitter{p:p,focusedMethodBinarySearch:search}
    if closure!=nil{
        n:=closure.nilPredicate
        if n==nil||n.program!=p||n.frame!=f||n.rendered{return fail("different exact private closure nil render capability")}
        emitter.focusedClosureNilPredicate=n
    }
    recordIDs:=[]IRTypeID{}
    layoutRoots:=[]types.Type{}
    for j:=1;j<len(p.Types);j++{
        id:=IRTypeID(j)
        shape,ok:=emitter.memoryShape(id)
        if !ok||shape.Kind!=IRTypeStruct{continue}
        recordIDs=append(recordIDs,id);layoutRoots=append(layoutRoots,p.Types[id].Go)
    }
    if len(recordIDs)==0{return fail("missing complete generated receiver record roster")}
    if err:=typedIRFocusedMethodExpandedLayoutWork(layoutRoots);err!=nil{return nil,err}
    recordRows:=[]typedIRFocusedMethodFragmentRecord{}
    var typesRust strings.Builder
    for _,id:=range recordIDs{
        shape,ok:=emitter.memoryShape(id)
        if !ok||shape.Kind!=IRTypeStruct||shape.Go==nil{return fail("different actual canonical record shape")}
        actual,ok:=p.Types[id].Go.Underlying().(*types.Struct)
        if !ok{return fail("different checked record type")}
        canonical,ok:=shape.Go.Underlying().(*types.Struct)
        if !ok||!types.Identical(actual,canonical)||actual.NumFields()!=len(shape.Fields)||canonical.NumFields()!=len(shape.Fields){
            return fail("different checked record/canonical layout roster")
        }
        goText,err:=budget.typeText(p.Types[id].Go);if err!=nil{return nil,err}
        record:=typedIRFocusedMethodFragmentRecord{Type:id,GoType:goText,RustName:emitter.memoryRecordName(id),
            Fields:[]typedIRFocusedMethodFragmentField{}}
        if named,ok:=types.Unalias(p.Types[id].Go).(*types.Named);ok&&named.Obj()!=nil&&named.Obj().Pkg()!=nil{record.GoOwner=named.Obj().Pkg().Path()}
        for k,field:=range shape.Fields{
            // Struct interning shares identical underlying layouts;
            // that canonical IR row owns its own actual field objects.
            // Named types still have distinct IDs and Rust records.
            goField,canonicalField:=actual.Field(k),canonical.Field(k)
            if field.Go!=canonicalField||field.Name!=canonicalField.Name()||field.Embedded!=canonicalField.Embedded()||field.Tag!=canonical.Tag(k)||
                field.Type==0||int(field.Type)>=len(p.Types)||p.Types[field.Type].Go==nil||
                !types.Identical(p.Types[field.Type].Go,canonicalField.Type())||
                goField.Name()!=canonicalField.Name()||goField.Embedded()!=canonicalField.Embedded()||actual.Tag(k)!=canonical.Tag(k)||
                !types.Identical(goField.Type(),canonicalField.Type()){return fail("different exact checked record field")}
            goText,err:=budget.typeText(goField.Type());if err!=nil{return nil,err}
            rt,err:=emitter.rustType(field.Type);if err!=nil{return nil,err}
            item:=typedIRFocusedMethodFragmentField{Ordinal:k,GoName:goField.Name(),GoType:goText,RustName:emitter.memoryFieldName(k,field.Name),RustType:rt}
            if err=budget.spendReceipt(1,item.GoName,item.GoType,item.RustName,item.RustType);err!=nil{return nil,err}
            record.Fields=append(record.Fields,item)
        }
        decl,handled,err:=emitter.memoryRecordDecl(id)
        if err!=nil{return nil,err}
        if !handled||decl==""||typesRust.Len()+len(decl)+1>64<<10{return fail("different bounded generated record declaration")}
        record.RustSHA256=externalSHA([]byte(decl))
        if err=budget.spendReceipt(1,record.GoType,record.GoOwner,record.RustName,record.RustSHA256,decl,"\n");err!=nil{return nil,err}
        recordRows=append(recordRows,record);typesRust.WriteString(decl);typesRust.WriteByte('\n')
    }
    abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Symbols){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different checked method ABI symbol")}
        typ:=p.Symbols[id].Type
        if typ==0||int(typ)>=len(p.Types)||p.Types[typ].Go==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different checked method ABI type")}
        goText,err:=budget.typeText(p.Types[typ].Go);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        rt,err:=emitter.rustType(typ);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        if err=budget.spendReceipt(0,goText,rt);err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    recv,err:=abi(f.Receiver);if err!=nil{return nil,err}
    formals:=[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{formal,e:=abi(id);if e!=nil{return nil,e};formals=append(formals,formal)}
    results:=[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Results{res,e:=abi(id);if e!=nil{return nil,e};results=append(results,res)}
    raw,err:=emitter.function(f)
    if err!=nil{return nil,err}
    if len(raw)==0||len(raw)>64<<10||!strings.HasPrefix(raw,"pub fn "+emitter.unqualified(f.Symbol)+"("){
        return fail("complete bounded ordinary method function renderer")
    }
    var childRust string
    var childABI typedIRFocusedClosureFragmentBody
    if closure!=nil{
        if search!=nil||closure.child==nil||closure.source==nil||p.Function(closure.child.Symbol)!=closure.child||closure.child==f||
            closure.source.owner!=root.owner||closure.source.file!=root.file||closure.child.Decl!=closure.source.decl{
            return fail("different exact private second method renderer frame")
        }
        childABI.Declaration=closure.source.row
        childABI.Receiver,err=abi(closure.child.Receiver);if err!=nil{return nil,err}
        childABI.Params=[]typedIRFocusedMethodFragmentABI{}
        childABI.Results=[]typedIRFocusedMethodFragmentABI{}
        for _,id:=range closure.child.Params{x,e:=abi(id);if e!=nil{return nil,e};childABI.Params=append(childABI.Params,x)}
        for _,id:=range closure.child.Results{x,e:=abi(id);if e!=nil{return nil,e};childABI.Results=append(childABI.Results,x)}
        childRust,err=emitter.function(closure.child);if err!=nil{return nil,err}
        childABI.RustSymbol=emitter.unqualified(closure.child.Symbol)
        if len(childRust)==0||len(childRust)>64<<10||!strings.HasPrefix(childRust,"pub fn "+childABI.RustSymbol+"("){return fail("complete bounded ordinary child method renderer")}
        childABI.Rust=childRust;childABI.RustSHA256=externalSHA([]byte(childRust))
        again,e:=typedIRArchiveDiagnosticSourceDeclarationFor(l,closure.source.owner,closure.source.file,closure.source.raw,closure.source.decl,closure.source.owner.ImportPath)
        if e!=nil||again!=childABI.Declaration||externalSHA(closure.source.raw.raw)!=closure.source.fileSHA{return fail("same final physical checked child method")}
        if e=budget.spendReceipt(4,childABI.Declaration.ID,childABI.Declaration.Signature,childABI.RustSymbol,childABI.RustSHA256,childRust);e!=nil{return nil,e}
        if !closure.nilPredicate.recheck(){return fail("missing exact private closure canonical error nil render occurrence")}
    }
    if search!=nil{
        if !search.rendered{return fail("missing exact private search render occurrence")}
        if err=search.recheck();err!=nil{return nil,err}
    }
    again,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||again!=row||externalSHA(root.raw.raw)!=root.fileSHA{return fail("same final physical checked method")}
    // The actual typed operations/type graph above authorize this
    // rendering. Separately census its generated module references so
    // a fragment cannot silently demand an unrelated runtime asset.
    assetText:=raw+childRust+typesRust.String()
    needsPrimitive:=false
    needsMap:=false
    needsCallable,needsInterface,needsChild:=false,false,false
    packageModule:=""
    if closure!=nil{packageModule=emitter.packageName(f.Package)}
    for at:=0; ;{
        j:=strings.Index(assetText[at:],"crate::")
        if j<0{break}
        at+=j+len("crate::")
        tail:=assetText[at:]
        end:=strings.Index(tail,"::")
        if end<0{return fail("different generated fragment module reference")}
        module:=tail[:end]
        switch module{
        case "go_memory","go_memory_types":
        case "typed_ir_runtime":needsPrimitive=true
        case "go_map":if search==nil{return fail("no-stock method acquired map module")};needsMap=true
        case "go_callable":if closure==nil{return fail("singleton method acquired callable module")};needsCallable=true
        case "go_interface":if closure==nil{return fail("singleton method acquired interface module")};needsInterface=true
        default:
            if closure==nil||module!=packageModule||module==""{return fail("unproved generated fragment module reference")}
            entry:=tail[end+2:]
            if !strings.HasPrefix(entry,childABI.RustSymbol+"("){return fail("unproved generated closure child function reference")}
            needsChild=true
        }
        at+=end+2
    }
    assets:=[]typedIRFocusedMethodFragmentAsset{{Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))}}
    if needsPrimitive{assets=append(assets,typedIRFocusedMethodFragmentAsset{
        Path:"typed_ir_runtime.rs",SHA256:externalSHA([]byte(typedIRRustRuntime))})}
    if needsMap{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"go_map.rs",SHA256:externalSHA([]byte(genericMapRuntime))})}
    var runtimeSources []typedIRFocusedClosureRuntimeSource
    if closure!=nil{
        if !needsCallable||!needsInterface||!needsChild||needsMap{return fail("different required callable/interface/child runtime roster")}
        // The ordinary interface carrier depends on the ordinary fmt
        // runtime even though neither method formats or boxes a value.
        // Retain exact materialized assets, not an incomplete raw template.
        fmtAsset,e:=typedIRFmtRuntimeAssets(l.c);if e!=nil{return nil,e}
        rawAssets:=[]struct{path string;raw []byte}{
            {"go_memory.rs",[]byte(genericMemoryRuntime)},
            {"go_callable.rs",typedIRCallableRuntime()},
            {"go_interface.rs",typedIRInterfaceRuntime},
            {"go_interface_std.rs",typedIRInterfaceStdRuntime},
            {"go_fmt_scalar.rs",fmtAsset},
        }
        if needsPrimitive{rawAssets=append(rawAssets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
        assets=[]typedIRFocusedMethodFragmentAsset{}
        total:=0
        for _,asset:=range rawAssets{
            if len(asset.raw)==0||len(asset.raw)>512<<10-total{return fail("bounded exact closure runtime asset extent")}
            total+=len(asset.raw)
            hash:=externalSHA(asset.raw)
            if e=budget.spendReceipt(1,asset.path,hash,string(asset.raw));e!=nil{return nil,e}
            runtimeSources=append(runtimeSources,typedIRFocusedClosureRuntimeSource{Path:asset.path,SHA256:hash,Source:string(asset.raw)})
            assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:asset.path,SHA256:hash})
        }
    }
    rustSymbol,rustSHA,typesSHA:=emitter.unqualified(f.Symbol),externalSHA([]byte(raw)),externalSHA([]byte(typesRust.String()))
    if err=budget.spendReceipt(6,row.ID,row.Function,row.Role,row.GoFile,row.GoSHA256,row.GoFileVersion,
        row.DeclarationSHA256,row.BodySHA256,row.Signature,row.Status,raw,rustSymbol,rustSHA,typesSHA);err!=nil{return nil,err}
    for _,asset:=range assets{if err=budget.spendReceipt(0,asset.Path,asset.SHA256);err!=nil{return nil,err}}
    for _,meta:=range metadata{
        rows:=2+len(meta.CanonicalLenSymbols)
        if search!=nil&&meta.CanonicalMapLenUses!=0{rows++}
        if err=budget.spendReceipt(rows);err!=nil{return nil,err}
    }
    if closure!=nil{closure.renderedChild=childABI;closure.packageModule=packageModule;closure.runtimeSources=runtimeSources}
    return &typedIRFocusedMethodFragmentRenderData{RustSymbol:rustSymbol,Rust:raw,
        RustSHA256:rustSHA,TypesRust:typesRust.String(),TypesRustSHA256:typesSHA,
        Receiver:recv,Params:formals,Results:results,Records:recordRows,RuntimeAssets:assets},nil
}

func typedIRObserveFocusedLocalMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused method fragment renderer interrupted")}}()
    if budget==nil{return refuse("missing actual private focused method receipt budget")}
    receipt,err:=typedIREmitFocusedLocalMethodFragment(l,entries,p,b,f,root,scope,local,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private method fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",MethodReceipt:receipt}
}
