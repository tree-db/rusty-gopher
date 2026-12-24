package compiler

import (
    "fmt"
    "go/types"
)

// Exact startup source authority is consumed independently by the shared
// no-op startup receipt; using a function is not itself that receipt.
func typedIRStockCmpSourceSpec() typedIRStockInventorySpec {
    return typedIRStockInventorySpec{
        path: "cmp", name: "cmp", selected: []string{"cmp.go"},
        sources: map[string]string{"cmp.go": "9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b"},
    }
}

type typedIRStockOrderCall struct {
    instance *typedIRInstance
    symbol IRSymbolID
    signature IRTypeID
    parameter, result types.Type
    basic types.BasicKind
    less bool
}

type preparedTypedIRStockOrder struct {
    program *IRProgram
    owner *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    profile *typedIRStockProfile
    stock *types.Package
    inventory *typedIRStockInventoryReceipt
    calls map[IRSymbolID]*typedIRStockOrderCall
    usedBy map[*IRFunction]map[IRSymbolID]bool
}

func (s *preparedTypedIRStockOrder) valueType(f *IRFunction, id IRValueID) types.Type {
    if f==nil || id==0 || int(id)>=len(f.Values) || f.Values[id].ID!=id {
        return nil
    }
    return s.goType(f.Values[id].Type)
}

func (s *preparedTypedIRStockOrder) goType(id IRTypeID) types.Type {
    if s==nil || s.program==nil || id==0 || int(id)>=len(s.program.Types) {
        return nil
    }
    return s.program.Types[id].Go
}

func typedIRStockOrderFunction(p *IRProgram,i IRInstr) *types.Func {
    if p==nil || (i.Op!=IRCall && i.Op!=IRFuncRef) ||
        i.Symbol==0 || int(i.Symbol)>=len(p.Symbols) {
        return nil
    }
    fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
    if fn==nil || fn.Pkg()==nil || fn.Pkg().Path()!="cmp" ||
        p.packageIDs[fn.Pkg()]!=0 || !p.StockPaths["cmp"] {
        return nil // translated packages retain their actual bodies
    }
    // The provider is operation-specific. Other cmp functions do not
    // receive a callable binding merely because cmp startup is inert.
    switch fn.Name() {
    case "Less", "Compare":
        return fn
    }
    return nil
}

func (s *preparedTypedIRStockOrder) checkSite(f *IRFunction, i IRInstr) (*typedIRStockOrderCall,error) {
    p:=s.program
    fn:=typedIRStockOrderFunction(p,i)
    if fn==nil {return nil,nil}
    row:=p.Symbols[i.Symbol]
    if f==nil || p.IntBits!=64 || s.stock==nil || s.stock!=fn.Pkg() || !s.stock.Complete() ||
        row.Kind!=IRSymbolFunc || !row.External || i.Instance==0 ||
        s.bindings.functions[i.Instance]!=i.Symbol ||
        i.Callee!=0 || i.Closure!=0 || i.Receiver!=IRReceiverNone ||
        len(i.FieldPath)!=0 || len(i.Places)!=0 || i.Ellipsis || i.Spread {
        return nil,fmt.Errorf("stock ordered comparison lacks its actual checked callable owner")
    }
    source:=p.SourcePackage(f.Package)
    direct:=false
    if source!=nil && source.Type!=nil {
        for _,dep:=range source.Type.Imports() {
            if dep==s.stock {direct=true;break}
        }
    }
    if !direct {
        return nil,fmt.Errorf("stock ordered comparison lacks its actual direct source import")
    }
    declared,sig:=typedIRStockFunctionSignatures(fn,s.goType(row.Type))
    instance:=s.bindings.Graph.Instance(i.Instance)
    if declared==nil || sig==nil || instance==nil || !instance.External ||
        instance.Origin!=fn || instance.Signature==nil ||
        instance.Package!=nil || instance.Decl!=nil || instance.InitOwner ||
        len(instance.Args)!=1 || declared.Variadic() || sig.Variadic() ||
        typedIRParamLen(declared.TypeParams())!=1 || typedIRParamLen(sig.TypeParams())!=0 ||
        sig.Params().Len()!=2 || sig.Results().Len()!=1 {
        return nil,fmt.Errorf("stock ordered comparison differs from its concrete graph signature")
    }
    // Use the actual monomorphization's type argument rather than
    // deriving an identity from the Rust scalar carrier or a name.
    arg:=instance.Args[0]
    if arg==nil {
        return nil,fmt.Errorf("stock ordered comparison lacks a checked concrete type argument")
    }
    base,_:=arg.Underlying().(*types.Basic)
    if base==nil || base.Info()&types.IsOrdered==0 || base.Info()&types.IsUntyped!=0 {
        return nil,fmt.Errorf("stock ordered comparison requires an ordinary concrete ordered scalar")
    }
    inst,err:=types.Instantiate(types.NewContext(),declared,instance.Args,true)
    if err!=nil {
        return nil,err
    }
    actual:=typedIRStockCallableSignature(inst)
    graphSig:=typedIRStockCallableSignature(instance.Signature)
    callType:=s.goType(i.Type)
    if actual==nil || graphSig==nil || callType==nil ||
        !types.Identical(actual,sig) || !types.Identical(graphSig,sig) ||
        !types.Identical(sig.Params().At(0).Type(),arg) ||
        !types.Identical(sig.Params().At(1).Type(),arg) ||
        !types.Identical(callType,s.goType(row.Type)) {
        return nil,fmt.Errorf("stock ordered comparison instantiated formals or callable signature differ")
    }
    less:=fn.Name()=="Less"
    result:=types.Type(types.Typ[types.Int])
    if less {result=types.Typ[types.Bool]}
    if !types.Identical(sig.Results().At(0).Type(),result) {
        return nil,fmt.Errorf("stock ordered comparison has a different checked result")
    }
    switch i.Op {
    case IRFuncRef:
        if len(i.Inputs)!=0 || len(i.Results)!=1 {
            return nil,fmt.Errorf("stock ordered comparison reference has a different checked arity")
        }
        if t:=s.valueType(f,i.Results[0]);t==nil||!types.Identical(t,s.goType(row.Type)) {
            return nil,fmt.Errorf("stock ordered comparison reference has a different checked callable")
        }
    case IRCall:
        if len(i.Inputs)!=2 || len(i.Results)>1 {
            return nil,fmt.Errorf("stock ordered comparison has a different checked arity")
        }
        for _,v:=range i.Inputs {
            if t:=s.valueType(f,v);t==nil||!types.Identical(t,arg) {
                return nil,fmt.Errorf("stock ordered comparison has a different checked operand")
            }
        }
        if len(i.Results)==1 {
            if t:=s.valueType(f,i.Results[0]);t==nil||!types.Identical(t,result) {
                return nil,fmt.Errorf("stock ordered comparison has a different checked result value")
            }
        }
    }
    return &typedIRStockOrderCall{instance:instance,symbol:i.Symbol,signature:row.Type,
        parameter:arg,result:result,basic:base.Kind(),less:less},nil
}

func (c *typedIRStockOrderCall) same(other *typedIRStockOrderCall) bool {
    return c!=nil && other!=nil && c.instance==other.instance &&
        c.symbol==other.symbol && c.signature==other.signature &&
        c.basic==other.basic && c.less==other.less &&
        types.Identical(c.parameter,other.parameter) && types.Identical(c.result,other.result)
}

func prepareTypedIRStockOrder(q *typedIRInterfacePlanner,b *typedIRInstanceBindings) (*preparedTypedIRStockOrder,error) {
    if q==nil || q.program==nil || b==nil || b.Program!=q.program || b.Graph==nil ||
        q.program.StockProfile==nil {
        return nil,fmt.Errorf("missing actual typed stock ordered comparison preparation")
    }
    s:=&preparedTypedIRStockOrder{program:q.program,owner:q,bindings:b,profile:q.program.StockProfile,
        calls:map[IRSymbolID]*typedIRStockOrderCall{},usedBy:map[*IRFunction]map[IRSymbolID]bool{}}
    for _,f:=range q.program.Functions {
        if f==nil||len(f.Blocks)==0 {return nil,fmt.Errorf("missing concrete body during stock comparison preparation")}
        for _,block:=range f.Blocks[1:] {
            for _,i:=range block.Instrs {
                if typedIRStockOrderFunction(q.program,i)==nil {continue}
                if s.stock==nil {
                    var err error
                    s.stock,err=q.actualStockPackage("cmp")
                    if err!=nil {return nil,err}
                }
                site,err:=s.checkSite(f,i)
                if err!=nil {return nil,irUnsupported(i.Span,"%s",err)}
                if site==nil {continue}
                if old:=s.calls[i.Symbol];old!=nil&&!old.same(site) {
                    return nil,irUnsupported(i.Span,"different actual stock comparison use of the same concrete symbol")
                }
                if s.inventory==nil {
                    s.inventory,err=authenticateTypedIRStockInventory(s.profile,typedIRStockCmpSourceSpec())
                    if err!=nil {return nil,err}
                }
                s.calls[i.Symbol]=site
                if s.usedBy[f]==nil {s.usedBy[f]=map[IRSymbolID]bool{}}
                if !s.usedBy[f][i.Symbol] {
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    s.usedBy[f][i.Symbol]=true
                }
            }
        }
    }
    return s,nil
}

func (s *preparedTypedIRStockOrder) recheck() error {
    if s==nil || s.program==nil || s.owner==nil || s.owner.program!=s.program ||
        s.bindings==nil || s.bindings.Program!=s.program || s.bindings.Graph==nil ||
        s.profile==nil || s.program.StockProfile!=s.profile {
        return fmt.Errorf("different prepared stock ordered comparison graph")
    }
    if len(s.calls)==0 {
        if s.inventory!=nil {return fmt.Errorf("unused stock ordered comparison inventory")}
        return nil
    }
    actual,err:=s.owner.actualStockPackage("cmp")
    if err!=nil{return err}
    if actual==nil || actual!=s.stock || !actual.Complete() {
        return fmt.Errorf("different stock ordered comparison package owner")
    }
    current,err:=authenticateTypedIRStockInventory(s.profile,typedIRStockCmpSourceSpec())
    if err!=nil{return err}
    if s.inventory==nil||!s.inventory.same(current) {
        return fmt.Errorf("different selected stock ordered comparison source")
    }
    return nil
}

// Reusable ordinary ordered scalar operation: actual Go ordered values
// are represented by integer/float/raw-byte-string Rust values. Unlike
// Rust's floating total_cmp, Go's comparison order puts all NaNs first
// and together, and does not distinguish signed zero. Both input
// expressions are sampled exactly once before comparison.
func typedIRNativeOrderedCompareExpr(basic types.BasicKind, left,right string, less bool) (string,error) {
    order:=""
    switch basic {
    case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
        types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr,types.String:
        order="match _g_order_left.cmp(&_g_order_right) { ::std::cmp::Ordering::Less => -1, ::std::cmp::Ordering::Equal => 0, ::std::cmp::Ordering::Greater => 1 }"
    case types.Float32,types.Float64:
        order="match _g_order_left.partial_cmp(&_g_order_right) { Some(::std::cmp::Ordering::Less) => -1, Some(::std::cmp::Ordering::Equal) => 0, Some(::std::cmp::Ordering::Greater) => 1, None => if _g_order_left.is_nan() { if _g_order_right.is_nan() { 0 } else { -1 } } else { 1 } }"
    default:
        return "",fmt.Errorf("unrepresented stock ordered scalar")
    }
    result:="_g_order_value"
    if less {result+=" < 0"}
    return "{ let _g_order_left = ("+left+"); let _g_order_right = ("+right+"); let _g_order_value: i64 = "+order+"; "+result+" }",nil
}

func (s *preparedTypedIRStockOrder) instruction(e irRustEmitter,i IRInstr) (string,bool,error) {
    if s==nil {return "",false,nil}
    call:=s.calls[i.Symbol]
    if call==nil {return "",false,nil}
    if s.program!=e.p || s.owner!=e.interfaces || !s.usedBy[e.fn][i.Symbol] {
        return "",true,irUnsupported(i.Span,"stock ordered comparison lacks its same prepared typed owner")
    }
    actual,err:=s.checkSite(e.fn,i)
    if err!=nil {return "",true,irUnsupported(i.Span,"%s",err)}
    if !call.same(actual) {
        return "",true,irUnsupported(i.Span,"different prepared stock ordered comparison call")
    }
    switch i.Op {
    case IRCall:
        expr,err:=typedIRNativeOrderedCompareExpr(call.basic,e.value(i.Inputs[0])+".clone()",e.value(i.Inputs[1])+".clone()",call.less)
        if err!=nil{return "",true,err}
        code,err:=e.callableAssign(i,expr)
        return code,true,err
    case IRFuncRef:
        t,ok,err:=e.callableSignature(call.signature)
        if err!=nil{return "",true,err}
        if !ok{return "",true,irUnsupported(i.Span,"stock ordered comparison reference lacks actual callable signature")}
        args,pattern,err:=e.callableClosureArgs(t)
        if err!=nil{return "",true,err}
        if len(args)!=2{return "",true,irUnsupported(i.Span,"stock ordered comparison reference arity differs")}
        expr,err:=typedIRNativeOrderedCompareExpr(call.basic,args[0],args[1],call.less)
        if err!=nil{return "",true,err}
        code,err:=e.callableAssign(i,"crate::go_callable::Func::new(move |"+pattern+"| "+expr+")")
        return code,true,err
    }
    return "",true,irUnsupported(i.Span,"unsupported prepared stock ordered comparison operation")
}
