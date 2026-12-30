package compiler

import (
    "fmt"
    "go/types"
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
        comparator,ok:=typedIRFmtKeyComparator(a.Key());if !ok{return "",fmt.Errorf("unproved Go-syntax map key order for %s",t)}
        key,value:=fmt.Sprintf("syntax_key_%d",depth),fmt.Sprintf("syntax_value_%d",depth)
        k,err:=e.syntaxFmtExpression(a.Key(),"&"+key,depth+1,active);if err!=nil{return "",err}
        v,err:=e.syntaxFmtExpression(a.Elem(),"&"+value,depth+1,active);if err!=nil{return "",err}
        pairs:=fmt.Sprintf("syntax_pairs_%d",depth)
        body:=fmt.Sprintf("let mut %s: Vec<_> = (%s).range().collect(); %s.sort_by(|a,b| %s); %s for (%s,(%s,%s)) in %s.into_iter().enumerate() { if %s != 0 { %s } %s.extend((%s)?); %s.push(b':'); %s.extend((%s)?); } %s",
            pairs,ref,pairs,comparator,start,index,key,value,pairs,index,sep,out,k,out,out,v,end)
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

// Plain %q on the actual unnamed []string type quotes each visible
// string separately. Defined/nested element types and modifiers remain
// outside this first exact profile; an alias of []string is identical.
func typedIRFmtQuotedStringSlice(t types.Type)bool{
    if t==nil{return false}
    slice,ok:=types.Unalias(t).(*types.Slice)
    return ok&&types.Identical(slice.Elem(),types.Typ[types.String])
}
func typedIRFmtQuotedStringSliceSpec(spec *typedIRFmtSpec,t types.Type)bool{
    return spec!=nil&&spec.verb=='q'&&spec.flags==0&&spec.width==-1&&spec.precision==-1&&typedIRFmtQuotedStringSlice(t)
}

// Bare %s on exactly the same checked unnamed []string descriptor as
// the earlier %q mode formats each visible string as raw text. Aliases
// remain identical; named/nested element and slice types and modified
// directives obtain no new static formatter authority.
func typedIRFmtRawStringSliceSpec(spec *typedIRFmtSpec,t types.Type)bool{
    return spec!=nil&&spec.verb=='s'&&spec.flags==0&&spec.width==-1&&spec.precision==-1&&typedIRFmtQuotedStringSlice(t)
}

// Bare %d on the actual unnamed []int descriptor renders each visible
// signed element with the existing scalar decimal formatter. Aliases
// are identical; named slice/element types, nested containers and other
// directives are outside this exact profile.
func typedIRFmtSignedDecimalIntSlice(t types.Type)bool{
    if t==nil{return false}
    slice,ok:=types.Unalias(t).(*types.Slice)
    return ok&&types.Identical(slice.Elem(),types.Typ[types.Int])
}
func typedIRFmtSignedDecimalIntSliceSpec(spec *typedIRFmtSpec,t types.Type)bool{
    return spec!=nil&&spec.verb=='d'&&spec.flags==0&&spec.width==-1&&spec.precision==-1&&typedIRFmtSignedDecimalIntSlice(t)
}

// Attach only the actual static capabilities of this typed value. The
// existing ordinary default renderer and its strict no-nested-method
// predicate remain unchanged. New syntax/text/decimal modes cannot be
// reached by an arbitrary runtime directive.
func(e *irRustEmitter) staticAggregateFmtBranches(t types.Type,ref string)([]string,error){
    var parts []string
    if _,pointer:=types.Unalias(t).(*types.Pointer);pointer{
        demanded,err:=e.interfaces.fmtPointerAddressDemand(e.p,t)
        if err!=nil{return nil,err}
        if demanded{
            actual:=e.interfaces.fmtConcreteAlready(t)
            if actual==nil||e.pointerCarrier()!="crate::go_memory::Ptr"||e.compoundChannelBox{
                return nil,fmt.Errorf("different actual ordinary pointer diagnostic carrier")
            }
            base,err:=e.base(actual.ID);if err!=nil||base.Kind!=IRTypePointer||base.Elem==0{return nil,fmt.Errorf("different actual pointer diagnostic type")}
            elem,err:=e.rustType(base.Elem);if err!=nil{return nil,err}
            rt,err:=e.rustType(actual.ID);if err!=nil{return nil,err}
            memory,handled,err:=e.memoryType(actual.ID)
            if err!=nil||!handled||rt!=memory||rt!="crate::go_memory::Ptr<"+elem+">"{
                return nil,fmt.Errorf("different actual pointer diagnostic representation")
            }
            parts=append(parts,"if spec.bare_pointer_address() { const { assert!(std::mem::size_of::<"+elem+">() > 0); }; return Ok(("+ref+").diagnostic_address_bytes()); }")
        }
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
    if typedIRFmtQuotedStringSlice(t){
        // Iterate the live visible Slice header, not the backing extent
        // or a prior snapshot. Nil and empty both have zero elements.
        for _,mode:=range []struct{predicate,leaf string}{
            {"quoted_string_slice","aggregate_quoted_string"},
            {"raw_string_slice","aggregate_raw_string"},
        }{
            parts=append(parts,"if spec."+mode.predicate+"() { let mut out = vec![b'[']; for at in 0..("+ref+").len() { if at != 0 { out.push(b' '); } let item = ("+ref+").get(at); out.extend(crate::go_fmt_scalar::"+mode.leaf+"(&item, spec)?); } out.push(b']'); return Ok(out); }")
        }
    }
    if typedIRFmtSignedDecimalIntSlice(t){
        // The interface retains the sampled Slice header, so later
        // backing edits through aliases are visible, but reslicing a
        // local does not change the boxed length. Nil and empty both
        // have zero visible elements. Reuse the existing bare decimal
        // predicate, also used by the byte aggregate formatter.
        parts=append(parts,"if spec.byte_decimal() { let mut out = vec![b'[']; for at in 0..("+ref+").len() { if at != 0 { out.push(b' '); } let item = ("+ref+").get(at); out.extend(crate::go_fmt_scalar::aggregate_signed_decimal(i64::from(item), spec)?); } out.push(b']'); return Ok(out); }")
    }
    if typedIRFmtByteElement(t)!=nil{
        expression,err:=e.byteFmtExpression(t,ref);if err!=nil{return nil,err}
        predicate:="spec.byte_text()"
        if typedIRFmtByteDecimalSupported(t){predicate+=" || spec.byte_decimal()"}
        parts=append(parts,"if "+predicate+" { return "+expression+"; }")
    }
    return parts,nil
}
