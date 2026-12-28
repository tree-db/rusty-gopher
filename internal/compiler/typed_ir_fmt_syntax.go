package compiler

import (
    "fmt"
    "go/types"
    "reflect"
    "slices"
    "strings"
)

// First Go-syntax value domain: the exact ordinary %#v directive.
// This is separate from ordinary v/+v, whose method policy differs.
func typedIRFmtGoSyntaxSpec(spec *typedIRFmtSpec)bool{
    return spec!=nil&&spec.verb=='v'&&spec.flags==irFmtSharp&&spec.width==-1&&spec.precision==-1
}

// Go's %#v bypasses ordinary Error/Stringer but may invoke a custom
// Formatter or GoStringer. Conservatively reject a possible such
// method anywhere in the static value graph, including hidden fields.
func typedIRFmtSyntaxSpecialMethod(t types.Type)bool{
    if t==nil{return true}
    methods:=types.NewMethodSet(t)
    for j:=0;j<methods.Len();j++{
        m,_:=methods.At(j).Obj().(*types.Func)
        if m==nil||m.Name()=="Format"||m.Name()=="GoString"{return true}
    }
    return false
}
func typedIRFmtSyntaxAggregateSupported(t types.Type)bool{
    if t==nil{return false}
    switch t.Underlying().(type){case *types.Struct,*types.Array,*types.Slice,*types.Map:default:return false}
    return typedIRFmtStaticSyntax(t,map[types.Type]bool{})
}
func typedIRFmtStaticSyntax(t types.Type,active map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if active[t]||typedIRFmtSyntaxSpecialMethod(t){return false}
    if typedIRFmtDefaultScalar(t){return true}
    if _,ok:=typedIRFmtTypeSpelling(t);!ok{return false}
    active[t]=true;defer delete(active,t)
    switch a:=t.Underlying().(type){
    case *types.Array:return typedIRFmtStaticSyntax(a.Elem(),active)
    case *types.Slice:return typedIRFmtStaticSyntax(a.Elem(),active)
    case *types.Map:
        return typedIRFmtSortedKey(a.Key())&&typedIRFmtStaticSyntax(a.Key(),active)&&typedIRFmtStaticSyntax(a.Elem(),active)
    case *types.Struct:
        for j:=0;j<a.NumFields();j++{if !typedIRFmtStaticSyntax(a.Field(j).Type(),active){return false}}
        return true
    }
    // No dynamic child or pointer-address rendering is guessed.
    return false
}

// The native fmt printArg fast path for the actual alias-equivalent
// builtin []uint8 uses the spelling []byte at the root only. Reflective
// nested values, arrays and distinct named slices use their actual
// canonical runtime type spelling.
func typedIRFmtSyntaxName(t types.Type,depth int)(string,bool){
    if depth==0&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){return "[]byte",true}
    return typedIRFmtTypeSpelling(t)
}
func(e *irRustEmitter) syntaxFmtExpression(t types.Type,ref string,depth int,active map[types.Type]bool)(string,error){
    if atom,ok:=typedIRFmtScalarAtom(t,ref);ok{
        return "crate::go_fmt_scalar::aggregate_syntax_scalar("+atom+", spec)",nil
    }
    t=types.Unalias(t)
    if active[t]{return "",fmt.Errorf("recursive aggregate Go-syntax format is not yet implemented")}
    active[t]=true;defer delete(active,t)
    spelling,ok:=typedIRFmtSyntaxName(t,depth)
    if !ok{return "",fmt.Errorf("unproved canonical Go-syntax type spelling for %s",t)}
    out:=fmt.Sprintf("syntax_out_%d",depth)
    index:=fmt.Sprintf("syntax_index_%d",depth)
    item:=fmt.Sprintf("syntax_item_%d",depth)
    good:=func(x string)string{return "Ok::<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault>("+x+")"}
    prefix:="let mut "+out+"="+irByteString(spelling)+";"
    start:=out+".push(b'{');"
    end:=out+".push(b'}'); "+good(out)
    sep:=out+".extend_from_slice(b\", \");"
    nilBody:=out+".extend_from_slice(b\"(nil)\"); "+good(out)
    switch a:=t.Underlying().(type){
    case *types.Struct:
        parts:=[]string{prefix,start}
        for j:=0;j<a.NumFields();j++{
            f:=a.Field(j)
            child,err:=e.syntaxFmtExpression(f.Type(),"&("+ref+")."+irInterfaceField(j,f),depth+1,active);if err!=nil{return "",err}
            if j!=0{parts=append(parts,sep)}
            if f.Name()!=""{parts=append(parts,out+".extend_from_slice(&"+irByteString(f.Name())+"); "+out+".push(b':');")}
            parts=append(parts,out+".extend(("+child+")?);")
        }
        parts=append(parts,end)
        return "{ "+strings.Join(parts," ")+" }",nil
    case *types.Array,*types.Slice:
        var element types.Type
        isSlice:=false
        if arr,ok:=a.(*types.Array);ok{element=arr.Elem()}else{element=a.(*types.Slice).Elem();isSlice=true}
        child,err:=e.syntaxFmtExpression(element,"&"+item,depth+1,active);if err!=nil{return "",err}
        body:=fmt.Sprintf("%s for %s in 0..(%s).len() { if %s != 0 { %s } let %s = (%s).get(%s); %s.extend((%s)?); } %s",
            start,index,ref,index,sep,item,ref,index,out,child,end)
        if isSlice{return "{ "+prefix+" if ("+ref+").is_nil() { "+nilBody+" } else { "+body+" } }",nil}
        return "{ "+prefix+" "+body+" }",nil
    case *types.Map:
        if !typedIRFmtSortedKey(a.Key()){return "",fmt.Errorf("unproved Go-syntax map key order for %s",t)}
        key,value:=fmt.Sprintf("syntax_key_%d",depth),fmt.Sprintf("syntax_value_%d",depth)
        k,err:=e.syntaxFmtExpression(a.Key(),"&"+key,depth+1,active);if err!=nil{return "",err}
        v,err:=e.syntaxFmtExpression(a.Elem(),"&"+value,depth+1,active);if err!=nil{return "",err}
        pairs:=fmt.Sprintf("syntax_pairs_%d",depth)
        body:=fmt.Sprintf("let mut %s: Vec<_> = (%s).range().collect(); %s.sort_by(|a,b| a.0.cmp(&b.0)); %s for (%s,(%s,%s)) in %s.into_iter().enumerate() { if %s != 0 { %s } %s.extend((%s)?); %s.push(b':'); %s.extend((%s)?); } %s",
            pairs,ref,pairs,start,index,key,value,pairs,index,sep,out,k,out,out,v,end)
        return "{ "+prefix+" if ("+ref+").is_nil() { "+nilBody+" } else { "+body+" } }",nil
    }
    return "",fmt.Errorf("unproved Go-syntax aggregate %s",t)
}

// The actual Go reflect byte-container special case uses the underlying
// uint8 element kind for s/q/x/X even for declared named element types.
// These verbs see the complete in-bounds raw byte sequence, not per-
// element methods. Decimal is the ordinary per-element integer path;
// refuse a possible custom element Formatter, which Go could invoke.
func typedIRFmtByteElement(t types.Type)types.Type{
    if t==nil{return nil}
    var element types.Type
    switch a:=t.Underlying().(type){
    case *types.Array:element=a.Elem()
    case *types.Slice:element=a.Elem()
    default:return nil
    }
    b,_:=element.Underlying().(*types.Basic)
    if b==nil||b.Kind()!=types.Uint8{return nil}
    return element
}
func typedIRFmtByteDecimalSupported(t types.Type)bool{
    element:=typedIRFmtByteElement(t)
    if element==nil{return false}
    methods:=types.NewMethodSet(element)
    for j:=0;j<methods.Len();j++{
        m,_:=methods.At(j).Obj().(*types.Func)
        if m==nil||m.Name()=="Format"{return false}
    }
    return true
}
func typedIRFmtByteAggregateSpec(spec *typedIRFmtSpec,t types.Type)bool{
    if spec==nil||typedIRFmtByteElement(t)==nil{return false}
    if strings.ContainsRune("sqxX",rune(spec.verb)){return true}
    return spec.verb=='d'&&spec.flags==0&&spec.width==-1&&spec.precision==-1&&typedIRFmtByteDecimalSupported(t)
}
func(e *irRustEmitter) byteFmtExpression(t types.Type,ref string)(string,error){
    if typedIRFmtByteElement(t)==nil{return "",fmt.Errorf("unproved actual byte aggregate formatter")}
    return fmt.Sprintf("{ let mut bytes=Vec::new(); for at in 0..(%s).len() { bytes.push((%s).get(at) as u8); } crate::go_fmt_scalar::aggregate_bytes(&bytes,spec) }",ref,ref),nil
}

// Plain %s on the exact Go []string applies the existing raw-string
// identity text conversion to each *visible* element, not to a flattened
// buffer. This first profile owns only direct selected ordinary unit
// Sprintf; plain testing logs, commands and every other verb stay put.
func typedIRFmtPlainStringSliceTextType(t types.Type)bool{
    return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.String]))
}
func typedIRFmtPlainStringSliceUnit(p *IRProgram)bool{
    return typedIRChannelOrdinaryOwnership(p)&&p.Entry==0&&len(p.TestRoots)>0&&
        p.TestingPackage!=nil&&p.TestingType!=nil
}
func(q *typedIRInterfacePlanner) unitPlainStringSliceTextSite(f *IRFunction,i IRInstr,plan *typedIRStdCallPlan)bool{
    if q==nil||!typedIRFmtPlainStringSliceUnit(q.program)||plan==nil||plan.kind!=typedIRStdSprintf||
        f==nil||q.program.Function(f.Symbol)!=f||i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.Spread||i.Ellipsis||
        len(i.Inputs)!=2||len(i.Places)!=0||len(i.Results)!=1{return false}
    p:=q.program
    pkg,err:=q.actualStockPackage("fmt")
    if err!=nil||pkg==nil||!pkg.Complete(){return false}
    obj,ok:=pkg.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||obj.Pkg()!=pkg||obj.Origin()!=obj||p.Symbols[i.Symbol].Object!=obj{return false}
    caller:=p.SourcePackage(f.Package)
    if caller==nil||caller.Type==nil{return false}
    direct:=false
    for _,dep:=range caller.Type.Imports(){if dep==pkg{direct=true;break}}
    if !direct||checkTypedIRStockExternalInstance(p,q.familyBindings,i)!=nil{return false}
    result,err:=irInterfaceValueType(p,f,i.Results[0])
    return err==nil&&types.Identical(result,types.Typ[types.String])
}

// This scoped derived capability needs one total use of both the box
// and the packed slice. The general census already counts inputs,
// callee, places and terminators; select has separate operand fields.
func(d *typedIRFmtDomain) unitPlainStringSliceTextSingleUse(value IRValueID)bool{
    if d==nil||d.fn==nil||value==0||d.uses[value]!=1{return false}
    for _,b:=range d.fn.Blocks{for _,op:=range b.Instrs{for _,c:=range op.SelectCases{
        if c.Channel==value||c.Send==value{return false}
    }}}
    return true
}

// packedValues already checks the genuine []any type, sequential
// positions and one ordinary use. This extension independently checks
// the direct composite producer and its additional use edges.
func(d *typedIRFmtDomain) unitPlainStringSliceTextPack(value IRValueID)bool{
    if !d.unitPlainStringSliceTextSingleUse(value){return false}
    op,ok:=d.defs[value]
    return ok&&op.Op==IRComposite&&len(op.Inputs)>0&&len(op.Results)==1&&op.Results[0]==value&&
        len(op.Places)==0&&op.Callee==0&&op.Closure==0&&len(op.SelectCases)==0&&!op.SelectDefault
}

// Only this argument's immediate one-input IRBox may add the special
// support. Another IRBox can be a conversion FROM an interface. Never
// follow that input or a shared interface family under the new proof.
func (d *typedIRFmtDomain) unitPlainStringSliceTextOperand(value IRValueID)bool{
    if !d.unitPlainStringSliceTextSingleUse(value)||d.q==nil||d.fn==nil{return false}
    box,ok:=d.defs[value]
    if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=value||
        len(box.Places)!=0||box.Callee!=0||box.Closure!=0||len(box.SelectCases)!=0||box.SelectDefault{return false}
    p:=d.q.program
    input,err:=irInterfaceValueType(p,d.fn,box.Inputs[0])
    if err!=nil||!typedIRFmtPlainStringSliceTextType(input){return false}
    output,err:=irInterfaceValueType(p,d.fn,value)
    return err==nil&&types.Identical(output,types.Universe.Lookup("any").Type())
}
func typedIRFmtPlainStringSliceTextSpec(spec typedIRFmtSpec)bool{
    return spec.verb=='s'&&spec.flags==0&&spec.width==-1&&spec.precision==-1
}

// Use the existing completed per-site fmtPieces ledger as the only
// issuer, and join its original canonical call and pack to this exact
// physical box again. Do not install the branch on any sibling box
// merely because it has the same concrete Go type.
func (e *irRustEmitter) unitPlainStringSliceTextBox(op IRInstr)(bool,error){
    q,f:=e.interfaces,e.fn
    if q==nil||f==nil||q.program!=e.p||q.inventoryPending||
        !typedIRFmtPlainStringSliceUnit(e.p)||len(op.Inputs)!=1||len(op.Results)!=1{return false,nil}
    t,err:=irInterfaceValueType(e.p,f,op.Inputs[0])
    if err!=nil{return false,err}
    if !typedIRFmtPlainStringSliceTextType(t){return false,nil}
    var d *typedIRFmtDomain
    seen:=false
    for _,b:=range f.Blocks{for _,call:=range b.Instrs{
        if len(call.Inputs)!=2{continue}
        id:=typedIRFmtSite{fn:f,format:call.Inputs[0],pack:call.Inputs[1],symbol:call.Symbol}
        pieces,ok:=q.fmtPieces[id];if !ok{continue}
        hasPlainText:=false
        for _,piece:=range pieces{
            if piece.index>=0&&typedIRFmtPlainStringSliceTextSpec(piece.spec){hasPlainText=true;break}
        }
        if !hasPlainText{continue}
        plan,err:=q.standardInterfaceCall(call.Symbol);if err!=nil{return false,err}
        if !q.unitPlainStringSliceTextSite(f,call,plan){continue}
        if !q.stock.matches(e.p,q){return false,fmt.Errorf("different prepared ordinary unit string-slice fmt owner")}
        if d==nil{d,err=q.nativeFmtDomainCensus(f);if err!=nil{return false,err}}
        args,err:=d.packedValues(call.Inputs[1]);if err!=nil{return false,err}
        for _,piece:=range pieces{
            if piece.index<0||!typedIRFmtPlainStringSliceTextSpec(piece.spec){continue}
            if piece.index>=len(args){return false,fmt.Errorf("different checked unit string-slice fmt argument")}
            if args[piece.index]!=op.Results[0]{continue}
            if !d.unitPlainStringSliceTextPack(call.Inputs[1]){
                return false,fmt.Errorf("different actual unit string-slice fmt pack")
            }
            if !d.unitPlainStringSliceTextOperand(op.Results[0])||!reflect.DeepEqual(d.defs[op.Results[0]],op){
                return false,fmt.Errorf("different actual unit string-slice fmt box")
            }
            format,err:=d.formatLiteral(call.Inputs[0],map[IRValueID]bool{});if err!=nil{return false,err}
            actual,err:=parseTypedIRFmt(format,len(args))
            if err!=nil||!slices.Equal(pieces,actual){return false,fmt.Errorf("different checked unit string-slice fmt pieces")}
            seen=true
        }
    }}
    return seen,nil
}

// Attach only the actual static capabilities of this typed value. The
// existing ordinary default renderer and its strict no-nested-method
// predicate remain unchanged. New syntax/text/decimal modes cannot be
// reached by an arbitrary runtime directive.
func(e *irRustEmitter) staticAggregateFmtBranches(t types.Type,ref string,unitPlainText bool)([]string,error){
    var parts []string
    if unitPlainText{
        if !typedIRFmtPlainStringSliceUnit(e.p)||!typedIRFmtPlainStringSliceTextType(t){return nil,fmt.Errorf("different unit string-slice fmt renderer type")}
        // The original box still holds the copied slice header. Load each
        // element only at the real formatting site, after arguments have
        // been evaluated. Neither capacity nor the bytes beyond len enter.
        parts=append(parts,fmt.Sprintf("if spec.verb == b's' && spec.flags == 0 && spec.width.is_none() && spec.precision.is_none() { let mut fmt_strings_out = vec![b'[']; for fmt_string_at in 0..(%s).len() { if fmt_string_at != 0 { fmt_strings_out.push(b' '); } let fmt_string = (%s).get(fmt_string_at); fmt_strings_out.extend_from_slice(&fmt_string); } fmt_strings_out.push(b']'); return Ok(fmt_strings_out); }",ref,ref))
    }
    if typedIRFmtOrdinaryAggregateSupported(t){
        expression,err:=e.aggregateFmtExpression(t,ref,0,map[types.Type]bool{});if err!=nil{return nil,err}
        parts=append(parts,"if spec.ordinary_aggregate() { return "+expression+"; }")
    }else if e.interfaces.fmtNestedAggregateProved(t){
        expression,err:=e.aggregateFmtExpressionMode(t,ref,0,map[types.Type]bool{},true,true);if err!=nil{return nil,err}
        parts=append(parts,"if spec.ordinary_aggregate() { return "+expression+"; }")
    }
    // Retain the actual ordinary pointer header in the existing
    // interface box. Read its live pointee only at format time; the
    // typed nil case never dereferences. No other spec is attached.
    if elem,ok:=e.interfaces.fmtPlainPointerAggregateProved(e.p,t);ok&&
        e.pointerCarrier()=="crate::go_memory::Ptr"&&!e.compoundChannelBox{
        expression,err:=e.aggregateFmtExpression(elem,"&fmt_pointee",0,map[types.Type]bool{});if err!=nil{return nil,err}
        parts=append(parts,"if spec.verb == b'v' && spec.flags == 0 && spec.width.is_none() && spec.precision.is_none() { "+
            "if ("+ref+").is_nil() { return Ok(b\"<nil>\".to_vec()); } "+
            "let fmt_pointee = ("+ref+").deref_place().load(); "+
            "let mut fmt_pointer_out = vec![b'&']; fmt_pointer_out.extend(("+expression+")?); return Ok(fmt_pointer_out); }")
    }
    if typedIRFmtSyntaxAggregateSupported(t){
        expression,err:=e.syntaxFmtExpression(t,ref,0,map[types.Type]bool{});if err!=nil{return nil,err}
        parts=append(parts,"if spec.go_syntax() { return "+expression+"; }")
    }
    if typedIRFmtByteElement(t)!=nil{
        expression,err:=e.byteFmtExpression(t,ref);if err!=nil{return nil,err}
        predicate:="spec.byte_text()"
        if typedIRFmtByteDecimalSupported(t){predicate+=" || spec.byte_decimal()"}
        parts=append(parts,"if "+predicate+" { return "+expression+"; }")
    }
    return parts,nil
}
