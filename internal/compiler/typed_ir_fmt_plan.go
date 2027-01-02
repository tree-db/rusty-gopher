package compiler

import (
    "fmt"
    "go/constant"
    "go/types"
    "strconv"
    "strings"
)

// Canonical scalar fmt directive subset. Parse actual Go format
// constants into value-independent typed pieces, then prove the
// dynamic family of each selected actual variadic operand. Unknown
// grammar/type combinations fail at compilation; no host format-string
// approximation or per-program formatter is generated.
const (
    irFmtSharp uint8=1
    irFmtZero uint8=2
    irFmtPlus uint8=4
    irFmtMinus uint8=8
    irFmtSpace uint8=16
)
type typedIRFmtSpec struct{
    verb byte
    flags uint8
    width,precision int // -1 means absent
}
type typedIRFmtPiece struct{
    text string
    index int // -1 for literal
    spec typedIRFmtSpec
}
type typedIRFmtSite struct{
    fn *IRFunction
    format,pack IRValueID
    symbol IRSymbolID
}
func parseTypedIRFmt(s string,argc int)([]typedIRFmtPiece,error){
    return parseTypedIRFmtMode(s,argc,false)
}
func parseTypedIRFmtMode(s string,argc int,wrap bool)([]typedIRFmtPiece,error){
    var pieces []typedIRFmtPiece
    arg:=0;reordered:=false
    addText:=func(text string){
        if text==""{return}
        if n:=len(pieces);n!=0&&pieces[n-1].index<0{pieces[n-1].text+=text}else{
            pieces=append(pieces,typedIRFmtPiece{text:text,index:-1})
        }
    }
    // A bounded ordinary profile: actual larger format widths and
    // precisions remain explicit unsupported, not resource surprises.
    digits:=func(i,limit int)(int,int,error){
        start:=i;n:=0
        for i<len(s)&&s[i]>='0'&&s[i]<='9'{
            digit:=int(s[i]-'0')
            if n>limit/10||(n==limit/10&&digit>limit%10){return 0,i,fmt.Errorf("typed fmt width/precision/index exceeds supported bound")}
            n=n*10+digit;i++
        }
        if i==start{return -1,i,nil};return n,i,nil
    }
    index:=func(i int)(int,int,bool,error){
        if i>=len(s)||s[i]!='['{return 0,i,false,nil}
        n,next,err:=digits(i+1,argc+1)
        if err!=nil{return 0,i,false,err}
        if n<1||n>argc||next>=len(s)||s[next]!=']'{return 0,i,false,fmt.Errorf("unsupported malformed Go fmt argument index")}
        return n-1,next+1,true,nil
    }
    for i:=0;i<len(s);{
        start:=i
        for i<len(s)&&s[i]!='%'{i++}
        addText(s[start:i])
        if i==len(s){break};i++
        if i<len(s)&&s[i]=='%'{addText("%");i++;continue}
        spec:=typedIRFmtSpec{width:-1,precision:-1}
        flags:
        for i<len(s){
            switch s[i]{
            case '#':spec.flags|=irFmtSharp
            case '0':spec.flags|=irFmtZero
            case '+':spec.flags|=irFmtPlus
            case '-':spec.flags|=irFmtMinus
            case ' ':spec.flags|=irFmtSpace
            default:break flags
            }
            i++
        }
        n,next,hasIndex,err:=index(i)
        if err!=nil{return nil,err}
        if hasIndex{arg=n;i=next;reordered=true}
        if i<len(s)&&s[i]=='*'{return nil,fmt.Errorf("typed fmt dynamic width is not yet implemented")}
        width,next,err:=digits(i,4096);if err!=nil{return nil,err}
        if hasIndex&&width>=0{return nil,fmt.Errorf("unsupported Go fmt index before static width")}
        spec.width=width;i=next
        if i<len(s)&&s[i]=='.'{
            if hasIndex{return nil,fmt.Errorf("unsupported Go fmt index before static precision")}
            i++
            if i<len(s)&&s[i]=='*'{return nil,fmt.Errorf("typed fmt dynamic precision is not yet implemented")}
            precision,next,err:=digits(i,1024);if err!=nil{return nil,err}
            if precision<0{precision=0}
            spec.precision=precision;i=next
        }
        if !hasIndex{
            n,next,indexed,err:=index(i);if err!=nil{return nil,err}
            if indexed{arg=n;i=next;reordered=true}
        }
        if i>=len(s){return nil,fmt.Errorf("typed fmt incomplete directive")}
        spec.verb=s[i];i++
        if !strings.ContainsRune("vTtbdoxXOcqUsfFeEgGp",rune(spec.verb))&&!(wrap&&spec.verb=='w'){
            return nil,fmt.Errorf("typed fmt directive %%%c is not yet implemented",spec.verb)
        }
        if spec.verb=='p'&&!typedIRFmtPointerAddressSpec(&spec){
            return nil,fmt.Errorf("typed fmt pointer address requires the bare %%p directive")
        }
        if spec.verb=='v'&&spec.flags&irFmtSharp!=0&&!typedIRFmtGoSyntaxSpec(&spec){
            return nil,fmt.Errorf("typed fmt Go-syntax requires the ordinary %%#v directive")
        }
        if arg>=argc{return nil,fmt.Errorf("typed fmt missing dynamic argument")}
        pieces=append(pieces,typedIRFmtPiece{index:arg,spec:spec})
        arg++
    }
    if !reordered&&arg!=argc{return nil,fmt.Errorf("typed fmt unused argument diagnostics are not yet implemented")}
    return pieces,nil
}

func typedIRFmtRustPieces(pieces []typedIRFmtPiece)string{
    out:=make([]string,0,len(pieces))
    option:=func(n int)string{if n<0{return "None"};return fmt.Sprintf("Some(%dusize)",n)}
    for _,p:=range pieces{
        if p.index<0{out=append(out,"crate::go_fmt_scalar::Piece::Literal("+irByteString(p.text)+")");continue}
        out=append(out,fmt.Sprintf("crate::go_fmt_scalar::Piece::Value { index: %dusize, spec: crate::go_fmt_scalar::Spec { verb: %du8, flags: %du8, width: %s, precision: %s } }",p.index,p.spec.verb,p.spec.flags,option(p.spec.width),option(p.spec.precision)))
    }
    return "&["+strings.Join(out,", ")+"]"
}

// Resolve an actual constant string value through a checked ordinary
// string conversion. Dynamic runtime format parsing is a separate
// provider; do not guess the contents of a forwarded string.
func (d *typedIRFmtDomain) formatLiteral(v IRValueID,seen map[IRValueID]bool)(string,error){
    if seen[v]{return "",fmt.Errorf("cyclic Go fmt format value")}
    seen[v]=true
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return "",err}
    b,ok:=t.Underlying().(*types.Basic)
    if !ok||b.Info()&types.IsString==0{return "",fmt.Errorf("typed fmt format is not actual Go string")}
    op,ok:=d.defs[v];if !ok{return "",fmt.Errorf("typed fmt format source is unknown")}
    if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.String{return constant.StringVal(op.Constant),nil}
    if op.Op==IRConvert&&len(op.Inputs)==1{return d.formatLiteral(op.Inputs[0],seen)}
    return "",fmt.Errorf("typed fmt runtime format string is not yet implemented")
}

func (d *typedIRFmtDomain) nilFmtSupported()bool{
    return d.spec==nil||d.spec.verb=='v'||d.spec.verb=='T'
}
func (d *typedIRFmtDomain) textFmtSupported()bool{
    return d.spec==nil||strings.ContainsRune("vsqxXT",rune(d.spec.verb))
}
func (d *typedIRFmtDomain) methodTextFmt()bool{
    return d.spec==nil||strings.ContainsRune("vsqxX",rune(d.spec.verb))
}

// The existing Go type descriptor uses the canonical package name.
// Named ordinary types, basic types and compositions of these have the
// matching Go reflection spelling; anonymous struct/signature and
// complex instantiated-name rendering require a later exact provider.
// The runtime descriptor's spelling and the %T admission check must use
// the same canonical Go reflection spelling. TypeString is a source
// spelling and can retain aliases inside an unnamed composite type.
func typedIRFmtTypeSpelling(t types.Type)(string,bool){
    if t==nil{return "",false}
    switch a:=types.Unalias(t).(type){
    case *types.Basic:
        if a.Info()&types.IsUntyped!=0||a.Kind()==types.Invalid{return "",false}
        switch a.Kind(){
        case types.Uint8:return "uint8",true // byte is an alias
        case types.Int32:return "int32",true // rune is an alias
        case types.UnsafePointer:return "unsafe.Pointer",true
        default:return a.Name(),true
        }
    case *types.Named:
        if a.TypeArgs().Len()!=0||a.TypeParams().Len()!=0||a.Obj()==nil{return "",false}
        if pkg:=a.Obj().Pkg();pkg!=nil{return pkg.Name()+"."+a.Obj().Name(),true}
        return a.Obj().Name(),true
    case *types.Pointer:
        elem,ok:=typedIRFmtTypeSpelling(a.Elem());if ok{return "*"+elem,true}
    case *types.Slice:
        elem,ok:=typedIRFmtTypeSpelling(a.Elem());if ok{return "[]"+elem,true}
    case *types.Array:
        elem,ok:=typedIRFmtTypeSpelling(a.Elem());if ok{return fmt.Sprintf("[%d]%s",a.Len(),elem),true}
    case *types.Map:
        key,ok:=typedIRFmtTypeSpelling(a.Key());if !ok{return "",false}
        elem,ok:=typedIRFmtTypeSpelling(a.Elem());if ok{return "map["+key+"]"+elem,true}
    case *types.Struct:
        // The pinned Go compiler's fmtTypeIDName spelling suppresses
        // embedded field names, keeps nonembedded names unqualified,
        // quotes actual tags and recursively collapses byte/rune aliases.
        var fields []string
        for j:=0;j<a.NumFields();j++{
            f:=a.Field(j)
            typ,ok:=typedIRFmtTypeSpelling(f.Type());if !ok{return "",false}
            if !f.Embedded(){typ=f.Name()+" "+typ}
            if tag:=a.Tag(j);tag!=""{typ+=" "+strconv.Quote(tag)}
            fields=append(fields,typ)
        }
        if len(fields)==0{return "struct {}",true}
        return "struct { "+strings.Join(fields,"; ")+" }",true
    }
    return "",false
}

func (d *typedIRFmtDomain) nativeErrorFmt()error{
    if typedIRFmtGoSyntaxSpec(d.spec)||!d.textFmtSupported(){return fmt.Errorf("typed fmt directive for dynamic stock error is not yet implemented")}
    return nil
}
func (d *typedIRFmtDomain) concreteFormatted(t types.Type,origin IRValueID)error{
    return d.concreteFormattedWithPointerOrigin(t,origin,false)
}
func (d *typedIRFmtDomain) concreteFormattedWithNonNil(t types.Type,nonNil bool)error{
    return d.concreteFormattedWithPointerOrigin(t,0,nonNil)
}
func (d *typedIRFmtDomain) concreteFormattedWithPointerOrigin(t types.Type,origin IRValueID,nonNil bool)error{
    actual,err:=d.q.concrete(t);if err!=nil{return err}
    if d.spec!=nil&&d.spec.verb=='T'{
        if _,ok:=typedIRFmtTypeSpelling(actual.Go);ok{return nil}
        return fmt.Errorf("typed fmt dynamic Go type spelling for %s is not yet implemented",t)
    }
    methods:=map[typedIRMethodID]bool{}
    for _,m:=range actual.Methods{
        methods[m.ID]=true
        // A testing-only selected graph can omit fmt's export identity.
        // A possible custom Format method is then explicitly refused;
        // never treat an unknown Formatter as a scalar default.
        if d.plan.formatter==0&&m.Method.Name()=="Format"{
            return fmt.Errorf("typed fmt custom Format method without actual fmt.Formatter identity")
        }
    }
    if methods[d.plan.formatter]{
        return fmt.Errorf("typed-ir native fmt custom Formatter of %s is not yet implemented",t)
    }
    if d.spec!=nil&&d.spec.verb=='p'{
        if d.pointerAddressOperand(actual,origin){return nil}
        return fmt.Errorf("typed fmt pointer address requires an exact ordinary diagnostic consumer")
    }
    if typedIRFmtGoSyntaxSpec(d.spec){
        // Go syntax suppresses ordinary Error/Stringer and may instead
        // invoke GoStringer. No unknown GoStringer/custom callback is
        // authorized by the static syntax renderer.
        if typedIRFmtSyntaxSpecialMethod(actual.Go){
            return fmt.Errorf("typed-ir native fmt Go-syntax callback of %s is not yet implemented",t)
        }
        if typedIRFmtDefaultScalar(actual.Go)||typedIRFmtSyntaxAggregateSupported(actual.Go){return nil}
        return fmt.Errorf("typed-ir native fmt Go-syntax of %s is not yet implemented",t)
    }
    if d.methodTextFmt()&&(methods[d.plan.errorMethod]||methods[d.plan.stringer]){
        // Preserve the same current generic Go fmt nil-pointer receiver boundary.
        if _,pointer:=actual.Go.Underlying().(*types.Pointer);pointer&&!nonNil&&
            (origin==0||!d.pointerNonNil(origin,map[IRValueID]bool{})){
            return d.proveFormatterCallback(actual,true,true)
        }
        return d.proveFormatterCallback(actual,true)
    }
    if b,ok:=actual.Go.Underlying().(*types.Basic);ok{
        verb:=byte('v');if d.spec!=nil{verb=d.spec.verb}
        switch b.Kind(){
        case types.Bool:
            if strings.ContainsRune("vt",rune(verb)){return nil}
        case types.String:
            if strings.ContainsRune("vsqxX",rune(verb)){return nil}
            // The ordinary bad-verb diagnostic is a value, not a
            // formatting fault. Only exact predeclared strings and
            // plain, already parsed scalar directives are admitted.
            if types.Identical(actual.Go,types.Typ[types.String])&&
                d.spec!=nil&&d.spec.flags==0&&d.spec.width==-1&&d.spec.precision==-1&&
                strings.ContainsRune("tbdoOcUfFeEgG",rune(verb)){return nil}
        case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
            if strings.ContainsRune("vdboxXOcqU",rune(verb)){return nil}
            // A bare floating verb on an exact predeclared int produces
            // Go's ordinary wrong-verb diagnostic, not a format fault.
            // Keep the existing named/other integer and modifier bounds.
            if types.Identical(actual.Go,types.Typ[types.Int])&&
                d.spec!=nil&&d.spec.flags==0&&d.spec.width==-1&&d.spec.precision==-1&&
                strings.ContainsRune("fFeEgG",rune(verb)){return nil}
        case types.Float32,types.Float64:
            if strings.ContainsRune("vfFeEgG",rune(verb)){return nil}
        case types.Complex64,types.Complex128:
            if typedIRPredeclaredComplex(actual.Go)&&(typedIRPlainComplexFmtSpec(d.spec)||
                (d.spec==nil&&d.plan!=nil&&(d.plan.kind==typedIRStdPrint||d.plan.kind==typedIRStdPrintln))){return nil}
        }
    }
    if typedIRFmtPlainPointerSpec(d.spec){
        if d.q.provePlainPointerAggregate(actual){return nil}
    }
    if typedIRFmtOrdinaryAggregateSpec(d.spec){
        if typedIRFmtOrdinaryAggregateSupported(actual.Go){return nil}
        if typedIRFmtIsAggregate(actual.Go){return d.proveNestedOrdinaryAggregate(actual)}
    }
    if typedIRFmtQuotedStringSliceSpec(d.spec,actual.Go)||typedIRFmtRawStringSliceSpec(d.spec,actual.Go){return nil}
    if typedIRFmtSignedDecimalIntSliceSpec(d.spec,actual.Go){return nil}
    if typedIRFmtByteAggregateSpec(d.spec,actual.Go){return nil}
    return fmt.Errorf("typed-ir native fmt directive for dynamic %s is not yet implemented",t)
}
