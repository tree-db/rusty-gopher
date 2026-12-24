package compiler

// A selected generated-local source initializer group can be materialized
// before linked tasks only when its exact source, verified straight-line IR
// and actual native static data (or expressly proven unobserved dead cell)
// establish pure byte-array values and fresh canonical text-error identity.
// The lack of a linked task alone never establishes purity or no work.

import (
    "bytes"
    "debug/elf"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strconv"
    "strings"
)

type typedIRFixedPureLocalValue struct {
    variable *types.Var
    symbol IRSymbolID
    place IRPlaceID
    ordinal int
    rhs IRSpan
    array,text []byte
    call *typedIRSelectedTextErrorCallReceipt
    live bool
    nativeSHA string
}

func typedIRFixedPureLocalValueUse(r *preparedTypedIRDependencyCapsules,g typedIRFixedLocalInitGroup,v *typedIRFixedPureLocalValue)error{
    p,b:=r.program,r.bindings
    // The only synthetic initializer reference to this cell is its own
    // destination Store. Any other initializer access would need a new
    // source-order proof. Original reached ordinary/manual bodies also
    // count, even when their source read was folded by lowering.
    for _,inst:=range b.Graph.instances{
        if inst==nil||inst.External||inst.InitOwner{continue}
        if inst.Decl==nil||inst.Package==nil||inst.Package.Info==nil{return fmt.Errorf("missing actual retained local static observer source")}
        used:=false
        ast.Inspect(inst.Decl,func(n ast.Node)bool{
            if id,ok:=n.(*ast.Ident);ok&&inst.Package.Info.Uses[id]==v.variable{used=true}
            return true
        })
        if used{
            if inst.Decl.Recv==nil&&inst.Decl.Name.Name=="init"{return fmt.Errorf("unproved actual explicit init observer of static cell")}
            v.live=true
        }
    }
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return fmt.Errorf("missing actual generated static observer owner")}
        for _,init:=range pkg.Source.Info.InitOrder{
            if init==nil||init.Rhs==nil{return fmt.Errorf("missing actual generated static observer initializer")}
            used:=false
            ast.Inspect(init.Rhs,func(n ast.Node)bool{
                if id,ok:=n.(*ast.Ident);ok&&pkg.Source.Info.Uses[id]==v.variable{used=true}
                return true
            })
            if used{return fmt.Errorf("unproved actual earlier initializer observer of static cell")}
        }
    }
    for _,fn:=range p.Functions{
        if fn==nil{return fmt.Errorf("missing actual generated static observer function")}
        for _,place:=range fn.Places[1:]{
            if place.Symbol!=v.symbol{continue}
            if fn==g.function&&place.ID==v.place{continue}
            if fn.InitOwner||(fn.Decl!=nil&&fn.Decl.Recv==nil&&fn.Decl.Name.Name=="init"){
                return fmt.Errorf("unproved actual generated init place observer of static cell")
            }
            v.live=true
        }
        for _,block:=range fn.Blocks[1:]{for _,instr:=range block.Instrs{
            if instr.Symbol==v.symbol{
                if fn.InitOwner||(fn.Decl!=nil&&fn.Decl.Recv==nil&&fn.Decl.Name.Name=="init"){return fmt.Errorf("unproved actual generated init symbol observer")}
                v.live=true
            }
        }}
    }
    path:=v.variable.Pkg().Path()+"."+v.variable.Name()
    for _,owner:=range r.input.plan.owners{
        for _,source:=range owner.blockers{
            if source.kind=="directive"&&strings.HasPrefix(source.name,"//go:linkname "){
                for _,part:=range strings.Fields(source.name){if part==path{return fmt.Errorf("unproved direct linkname to generated static cell")}}
            }
        }
        for _,file:=range owner.files{
            if file.role!="go"&&file.role!="ignored_go"&&file.role!="ignored_other"&&bytes.Contains(file.raw,[]byte(path)){
                return fmt.Errorf("unproved actual foreign reference to generated static cell")
            }
        }
    }
    for ownerPath,owner:=range r.program.localSourceDisposition.owners{
        if r.program.localSourceDisposition.sourceOnly(ownerPath){
            if owner.pkg==nil||owner.pkg.Info==nil{return fmt.Errorf("missing actual checked source-only static observer owner")}
            for _,used:=range owner.pkg.Info.Uses{if used==v.variable{return fmt.Errorf("unproved direct source-only observer of generated static cell")}}
        }
        for _,file:=range owner.files{for _,commentGroup:=range file.ast.Comments{for _,comment:=range commentGroup.List{
            if strings.HasPrefix(comment.Text,"//go:linkname "){
                for _,part:=range strings.Fields(comment.Text){if part==path{return fmt.Errorf("unproved direct local linkname to generated static cell")}}
            }
        }}}
    }
    return nil
}

func typedIRFixedPureLocalSource(r *preparedTypedIRDependencyCapsules,g typedIRFixedLocalInitGroup,ordinal int)(typedIRFixedPureLocalValue,error){
    var v typedIRFixedPureLocalValue
    init:=g.rows[ordinal];source,p:=g.source,r.program
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]==nil||init.Rhs==nil{return v,fmt.Errorf("unproved local static source initializer arity")}
    variable:=init.Lhs[0]
    if variable.Name()=="_"||variable.Pkg()!=source.Type||variable.Parent()!=source.Type.Scope()||
        source.Type.Scope().Lookup(variable.Name())!=variable||!types.Identical(source.Info.TypeOf(init.Rhs),variable.Type()){
        return v,fmt.Errorf("different actual pure local static cell identity")
    }
    v=typedIRFixedPureLocalValue{variable:variable,ordinal:ordinal,rhs:g.spans[ordinal]}
    for _,symbol:=range p.Symbols[1:]{if symbol.Object==variable{
        if v.symbol!=0||symbol.Kind!=IRSymbolVar||!symbol.Global||symbol.External||symbol.Package!=g.function.Package||
            symbol.ID==0||symbol.Type==0||int(symbol.Type)>=len(p.Types)||!types.Identical(p.Types[symbol.Type].Go,variable.Type()){
            return v,fmt.Errorf("different actual pure local static storage symbol")
        }
        v.symbol=symbol.ID
    }}
    if v.symbol==0{return v,fmt.Errorf("missing actual generated pure local static cell")}
    for _,place:=range g.function.Places[1:]{if place.Symbol==v.symbol{
        if v.place!=0||place.ID==0||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||
            place.Type!=p.Symbols[v.symbol].Type||place.Span!=v.rhs{return v,fmt.Errorf("different actual pure local initializer destination place")}
        v.place=place.ID
    }}
    if v.place==0{return v,fmt.Errorf("missing actual pure local initializer destination")}
    switch rhs:=ast.Unparen(init.Rhs).(type){
    case *ast.CompositeLit:
        array,ok:=types.Unalias(variable.Type()).(*types.Array)
        if !ok||array.Len()<=0||array.Len()>4096||!types.Identical(array.Elem(),types.Typ[types.Uint8])||
            int64(len(rhs.Elts))!=array.Len()||rhs.Type==nil{return v,fmt.Errorf("local static composite is not a fully explicit checked byte array")}
        for _,elt:=range rhs.Elts{
            lit,ok:=ast.Unparen(elt).(*ast.BasicLit)
            if !ok{return v,fmt.Errorf("local static byte array contains a nonliteral expression")}
            value:=source.Info.Types[lit].Value
            if value==nil||value.Kind()!=constant.Int{return v,fmt.Errorf("missing actual checked byte constant")}
            n,exact:=constant.Uint64Val(value)
            if !exact||n>255{return v,fmt.Errorf("different actual checked byte-array value")}
            v.array=append(v.array,byte(n))
        }
    case *ast.CallExpr:
        sel,ok:=ast.Unparen(rhs.Fun).(*ast.SelectorExpr)
        if !ok||source.Info.Selections[sel]!=nil||source.Info.Uses[sel.Sel]!=r.textErrors.constructor||
            len(rhs.Args)!=1||rhs.Ellipsis.IsValid()||!types.Identical(variable.Type(),types.Universe.Lookup("error").Type()){
            return v,fmt.Errorf("unproved actual static text error constructor")
        }
        qualifier,ok:=sel.X.(*ast.Ident);if !ok{return v,fmt.Errorf("different actual static text constructor qualifier")}
        imported,_:=source.Info.Uses[qualifier].(*types.PkgName)
        if imported==nil||imported.Imported()!=r.textErrors.owner{return v,fmt.Errorf("different actual static text constructor import")}
        lit,ok:=ast.Unparen(rhs.Args[0]).(*ast.BasicLit)
        if !ok||lit.Kind!=token.STRING{return v,fmt.Errorf("actual static text constructor requires original checked literal")}
        value:=source.Info.Types[lit].Value
        if value==nil||value.Kind()!=constant.String{return v,fmt.Errorf("missing actual source text error literal")}
        v.text=[]byte(constant.StringVal(value))
        if len(v.text)==0{return v,fmt.Errorf("unproved empty static text error identity")}
        for j:=range r.textErrors.sites{
            call:=&r.textErrors.sites[j];store:=call.initializer
            if store==nil||store.initializer!=init{continue}
            if v.call!=nil||store.source!=source||store.variable!=variable||store.ordinal!=ordinal||
                store.symbol!=v.symbol||store.place!=v.place||call.site==nil||call.site.caller!=g.function{
                return v,fmt.Errorf("different actual checked static text error Store receipt")
            }
            v.call=call
        }
        if v.call==nil{return v,fmt.Errorf("missing actual static source text constructor Store proof")}
    default:return v,fmt.Errorf("unproved actual pure local static source initializer")
    }
    if err:=typedIRFixedPureLocalValueUse(r,g,&v);err!=nil{return v,err}
    return v,nil
}

func typedIRFixedPureLocalIR(r *preparedTypedIRDependencyCapsules,g typedIRFixedLocalInitGroup,values []typedIRFixedPureLocalValue)(string,error){
    p,fn:=r.program,g.function
    if fn==nil||!fn.InitOwner||fn.Entry!=1||len(fn.Blocks)!=2||fn.Blocks[1].ID!=fn.Entry||
        len(fn.Locals)!=0||len(fn.Places)!=len(values)+1||len(fn.CapturedCells)!=0{
        return "",fmt.Errorf("unproved actual pure local static entry block/cells")
    }
    block:=fn.Blocks[fn.Entry]
    if block.Term.Kind!=IRReturn||len(block.Term.Targets)!=0||len(block.Term.Inputs)!=0||block.Term.UseResultSlots{
        return "",fmt.Errorf("different actual pure local static return")
    }
    ordinal:=0
    constants:=map[IRValueID]constant.Value{}
    arrays:=map[IRValueID][]byte{}
    errorValue:=IRValueID(0)
    defined,used:=map[IRValueID]bool{},map[IRValueID]bool{}
    trace:=[]string{"actual checked finite straight-line pure local initializer"}
    for index,instr:=range block.Instrs{
        if ordinal>=len(values){return "",fmt.Errorf("unowned actual pure local initialization instruction")}
        v:=values[ordinal]
        if instr.Span.File!=v.rhs.File||instr.Span.Start<v.rhs.Start||instr.Span.End>v.rhs.End||
            instr.Span.Start>=instr.Span.End{return "",fmt.Errorf("different physical pure local initializer IR span")}
        for _,id:=range instr.Inputs{
            if !defined[id]||used[id]{return "",fmt.Errorf("different actual pure local initializer single-use SSA operand")}
            used[id]=true
        }
        for _,id:=range instr.Results{
            if id==0||int(id)>=len(fn.Values)||defined[id]||fn.Values[id].ID!=id{return "",fmt.Errorf("different actual pure local initializer SSA definition")}
            defined[id]=true
        }
        trace=append(trace,strconv.Itoa(ordinal),strconv.Itoa(int(instr.Op)),strconv.Itoa(index),
            strconv.Itoa(int(instr.Span.File)),strconv.Itoa(instr.Span.Start),strconv.Itoa(instr.Span.End))
        switch instr.Op{
        case IRConst:
            if len(instr.Inputs)!=0||len(instr.Results)!=1||len(instr.Places)!=0||instr.Constant==nil{return "",fmt.Errorf("unproved actual pure local IR literal")}
            if v.array!=nil{
                if instr.Constant.Kind()!=constant.Int{return "",fmt.Errorf("different actual pure local byte literal kind")}
                n,ok:=constant.Uint64Val(instr.Constant);if !ok||n>255{return "",fmt.Errorf("different actual pure local byte literal")}
            }else if instr.Constant.Kind()!=constant.String||constant.StringVal(instr.Constant)!=string(v.text){return "",fmt.Errorf("different actual pure local text literal")}
            constants[instr.Results[0]]=instr.Constant
            trace=append(trace,instr.Constant.ExactString())
        case IRConvert:
            if len(instr.Inputs)!=1||len(instr.Results)!=1||len(instr.Places)!=0||constants[instr.Inputs[0]]==nil{
                return "",fmt.Errorf("unproved actual pure local literal conversion")
            }
            id:=instr.Results[0];t:=fn.Values[id].Type
            if t==0||int(t)>=len(p.Types){return "",fmt.Errorf("different actual pure local literal conversion type")}
            want:=types.Type(types.Typ[types.String]);if v.array!=nil{want=types.Typ[types.Uint8]}
            if !types.Identical(p.Types[t].Go,want){return "",fmt.Errorf("unproved actual pure local literal conversion target")}
            constants[id]=constants[instr.Inputs[0]]
        case IRComposite:
            if v.array==nil||len(instr.Results)!=1||len(instr.Places)!=0||len(instr.Inputs)!=len(v.array)||
                len(instr.CompositeKeys)!=len(v.array)||instr.Index!=len(v.array){return "",fmt.Errorf("different actual pure local IR byte array construction")}
            data:=[]byte{}
            for j,id:=range instr.Inputs{
                c:=constants[id];if c==nil||c.Kind()!=constant.Int{return "",fmt.Errorf("unproved actual pure byte-array IR operand")}
                n,ok:=constant.Uint64Val(c)
                if !ok||n>255||len(instr.CompositeKeys[j])!=1||instr.CompositeKeys[j][0]!=j{return "",fmt.Errorf("different actual byte-array IR index/value")}
                data=append(data,byte(n))
            }
            if !bytes.Equal(data,v.array){return "",fmt.Errorf("different actual source and IR static byte array")}
            arrays[instr.Results[0]]=data
        case IRCall:
            if v.call==nil||v.array!=nil||v.call.site.block!=fn.Entry||v.call.site.index!=index||
                len(instr.Inputs)!=1||len(instr.Results)!=1||len(instr.Places)!=0||
                constants[instr.Inputs[0]]==nil||constants[instr.Inputs[0]].Kind()!=constant.String||
                constant.StringVal(constants[instr.Inputs[0]])!=string(v.text)||errorValue!=0{
                return "",fmt.Errorf("unproved actual pure local canonical New instruction")
            }
            errorValue=instr.Results[0]
            if errorValue!=v.call.initializer.value{return "",fmt.Errorf("different actual static text error IR result")}
        case IRStore:
            if len(instr.Places)!=1||instr.Places[0]!=v.place||len(instr.Inputs)!=1||
                len(instr.Results)!=0||instr.Span!=v.rhs{return "",fmt.Errorf("different actual pure local original destination Store")}
            id:=instr.Inputs[0]
            if v.array!=nil{
                if !bytes.Equal(arrays[id],v.array){return "",fmt.Errorf("different actual pure local byte-array stored value")}
            }else if v.call==nil||v.call.initializer.block!=fn.Entry||v.call.initializer.storeIndex!=index||id!=errorValue{
                return "",fmt.Errorf("different actual static text error Store instruction")
            }
            if len(defined)!=len(used){return "",fmt.Errorf("unconsumed actual pure local initializer operands")}
            ordinal++
            constants=map[IRValueID]constant.Value{};arrays=map[IRValueID][]byte{};errorValue=0
        default:return "",fmt.Errorf("non-pure actual local static initializer IR operation: %d",instr.Op)
        }
    }
    if ordinal!=len(values)||len(defined)!=len(fn.Values)-1||len(defined)!=len(used){
        return "",fmt.Errorf("different actual complete pure local initializer IR census")
    }
    return typedIRDependencyCapsuleDigest(trace...),nil
}

func(f *typedIRDependencyCapsuleFinalEffects) pureLocalStatic(g typedIRFixedLocalInitGroup,o *typedIRFixedInitOwner)(string,error){
    r:=f.prepared
    if !f.plan.localV3()||g.decl!=nil||g.function==nil||g.source==nil||g.source.Type!=o.checker||
        len(g.rows)==0||len(g.rows)!=len(g.spans)||f.taskByOwner[o.id].Symbol!=""||o.local==0||o.sourceOnly||
        r.program.localSourceDisposition!=f.plan.localDisposition||len(f.resourceRoots)!=2{
        return "",fmt.Errorf("missing actual generated pure local static scope")
    }
    native:=r.input.native
    raw,err:=typedIRDependencyCapsuleRegular(native.binaryPath);if err!=nil{return "",err}
    if typedIRManualDigest(raw)!=native.spec.BinarySHA256{return "",fmt.Errorf("different actual pure local native ELF")}
    elfFile,err:=elf.NewFile(bytes.NewReader(raw));if err!=nil{return "",err}
    defer elfFile.Close()
    if elfFile.Class!=elf.ELFCLASS64||elfFile.Data!=elf.ELFDATA2LSB||elfFile.Machine!=elf.EM_X86_64||elfFile.Type!=elf.ET_EXEC{
        return "",fmt.Errorf("different actual fixed pure local native ELF format")
    }
    syms,err:=elfFile.Symbols();if err!=nil{return "",err}
    ownerTask:=typedIRNativeInitExpectedSymbol(o.path,f.graph.owners[int(f.graph.main)-1].path)
    for _,sym:=range syms{if sym.Name==ownerTask||sym.Name==o.path+".inittask"{return "",fmt.Errorf("pure local static source owner has actual native task symbol")}}
    values:=[]typedIRFixedPureLocalValue{}
    seen:=map[*types.Var]bool{}
    objects:=map[uint64]bool{}
    for _,root:=range f.resourceRoots{objects[root.native.Object.Address]=true}
    for ordinal:=range g.rows{
        v,err:=typedIRFixedPureLocalSource(r,g,ordinal);if err!=nil{return "",err}
        if seen[v.variable]{return "",fmt.Errorf("duplicate actual pure local static variable")}
        seen[v.variable]=true
        name:=o.path+"."+v.variable.Name()
        count:=0
        for _,sym:=range syms{if sym.Name==name{count++}}
        if count==0{
            if v.live{return "",fmt.Errorf("missing actual native static data for retained generated cell: %s",name)}
            v.nativeSHA=typedIRDependencyCapsuleDigest(native.spec.BinarySHA256,o.sourceSHA,name,"no linked symbol and no actual retained source/IR observer; pure dead source construction only")
        }else if v.array!=nil{
            sym,err:=typedIRManualResourceSymbol(elfFile,syms,name,uint64(len(v.array)),"");if err!=nil{return "",err}
            region,data,err:=typedIRManualResourceData(elfFile,raw,sym.Value,uint64(len(v.array)),true);if err!=nil{return "",err}
            if !bytes.Equal(data,v.array){return "",fmt.Errorf("different actual native static byte array: %s",name)}
            v.nativeSHA,err=typedIRDependencyCapsuleJSONDigest(region);if err!=nil{return "",err}
        }else{
            data,err:=typedIRManualResourceNativeError(elfFile,syms,raw,native.spec.BinarySHA256,name,v.text);if err!=nil{return "",err}
            if objects[data.Object.Address]{return "",fmt.Errorf("different actual distinct pure static error object identity")}
            objects[data.Object.Address]=true
            v.nativeSHA,err=typedIRDependencyCapsuleJSONDigest(data);if err!=nil{return "",err}
        }
        values=append(values,v)
    }
    irSHA,err:=typedIRFixedPureLocalIR(r,g,values);if err!=nil{return "",err}
    parts:=[]string{f.sourceSHA,f.plan.digest,o.sourceSHA,native.spec.BinarySHA256,native.receiptSHA,f.observerSHA,irSHA,
        "actual generated local source pure-static initializer, independent native file-backed data or no-live dead cell evidence"}
    for _,v:=range values{
        file:=r.program.Files[v.rhs.File]
        parts=append(parts,v.variable.Name(),strconv.Itoa(v.ordinal),strconv.Itoa(int(v.symbol)),strconv.Itoa(int(v.place)),
            typedIRManualDigest(file.Source[v.rhs.Start:v.rhs.End]),typedIRManualDigest(v.array),typedIRManualDigest(v.text),v.nativeSHA,strconv.FormatBool(v.live))
    }
    return typedIRDependencyCapsuleDigest(parts...),nil
}
