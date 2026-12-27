package compiler

import (
    "fmt"
    "go/types"
)

// An opt-in focus must cap actual repeated hash and display/receipt work,
// not just its number of checked declarations and call sites. No budget
// or type-rendering change is made to the ordinary checked census.
const (
    typedIRArchiveFocusHashMax = 64 << 20
    typedIRArchiveFocusTypeBudgetMax = 16 << 20
    typedIRArchiveFocusTypeTextMax = 32 << 10
    typedIRArchiveFocusReceiptMax = 4 << 20
)

type typedIRArchiveFocusBudget struct {
    hashBytes,typeBytes,receiptBytes int
}
func(b *typedIRArchiveFocusBudget)spendHash(n int)error{
    if n<0||n>typedIRArchiveFocusHashMax-b.hashBytes{return fmt.Errorf("focused checked source hash bytes exceed bound")}
    b.hashBytes+=n;return nil
}
func(b *typedIRArchiveFocusBudget)spendReceipt(selection int,fields ...string)error{
    left:=typedIRArchiveFocusReceiptMax-b.receiptBytes
    // Allow structural JSON spelling, numbers and escaping; dynamic
    // strings can use at most six bytes per UTF-8 input byte.
    if selection<0||left<512||selection>(left-512)/32{return fmt.Errorf("focused checked source receipt bytes exceed bound")}
    needed:=512+selection*32
    for _,s:=range fields{
        if len(s)>(left-needed)/6{return fmt.Errorf("focused checked source receipt bytes exceed bound")}
        needed+=len(s)*6
    }
    b.receiptBytes+=needed;return nil
}

func(b *typedIRArchiveFocusBudget)typeText(t types.Type)(string,error){
    return typedIRArchiveBoundedTypeText(t,min(typedIRArchiveFocusTypeTextMax,typedIRArchiveFocusTypeBudgetMax-b.typeBytes),
        256,32,func(used int){b.typeBytes+=used})
}

// Before TypeString can allocate, conservatively account every
// rendered type occurrence, qualifier, object name and escaped tag.
// Named types/aliases print their name and type arguments, not a
// recursive underlying layout. Unknown or deeply recursive display
// shapes are refused rather than rendered speculatively.
func typedIRArchiveBoundedTypeText(t types.Type,limit,maxNodes,maxDepth int,commit func(int))(string,error){
    used,nodes:=0,0
    spend:=func(n int)bool{if n<0||n>limit-used{return false};used+=n;return true}
    text:=func(s string)bool{if len(s)>(limit-used)/6{return false};return spend(6*len(s))}
    object:=func(o types.Object)bool{
        if o==nil||!text(o.Name()){return false}
        return o.Pkg()==nil||text(o.Pkg().Path())
    }
    var walk func(types.Type,int)bool
    var list func(*types.TypeList,int)bool
    list=func(l *types.TypeList,depth int)bool{
        if l==nil{return true}
        for j:=0;j<l.Len();j++{if !walk(l.At(j),depth+1){return false}}
        return true
    }
    params:=func(l *types.TypeParamList,depth int)bool{
        if l==nil{return true}
        for j:=0;j<l.Len();j++{
            v:=l.At(j)
            if v==nil||!spend(256)||!object(v.Obj())||!walk(v.Constraint(),depth+1){return false}
        }
        return true
    }
    walk=func(t types.Type,depth int)bool{
        if depth>maxDepth||nodes>=maxNodes||!spend(256){return false}
        nodes++
        if t==nil{return true}
        switch x:=t.(type){
        case *types.Basic:return text(x.Name())
        case *types.Named:return object(x.Obj())&&list(x.TypeArgs(),depth)
        case *types.Alias:return object(x.Obj())&&list(x.TypeArgs(),depth)
        case *types.TypeParam:return object(x.Obj())
        case *types.Pointer:return walk(x.Elem(),depth+1)
        case *types.Array:return walk(x.Elem(),depth+1)
        case *types.Slice:return walk(x.Elem(),depth+1)
        case *types.Map:return walk(x.Key(),depth+1)&&walk(x.Elem(),depth+1)
        case *types.Chan:return walk(x.Elem(),depth+1)
        case *types.Tuple:
            if x==nil{return true}
            for j:=0;j<x.Len();j++{v:=x.At(j);if !spend(256)||!object(v)||!walk(v.Type(),depth+1){return false}}
            return true
        case *types.Signature:
            // Go signature display omits the receiver itself.
            return params(x.TypeParams(),depth)&&walk(x.Params(),depth+1)&&walk(x.Results(),depth+1)
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{
                v:=x.Field(j)
                if !spend(256)||!object(v)||!text(x.Tag(j))||!walk(v.Type(),depth+1){return false}
            }
            return true
        case *types.Interface:
            for j:=0;j<x.NumExplicitMethods();j++{m:=x.ExplicitMethod(j);if !spend(256)||!object(m)||!walk(m.Type(),depth+1){return false}}
            for j:=0;j<x.NumEmbeddeds();j++{if !walk(x.EmbeddedType(j),depth+1){return false}}
            return true
        case *types.Union:
            for j:=0;j<x.Len();j++{term:=x.Term(j);if term==nil||!walk(term.Type(),depth+1){return false}}
            return true
        default:return false
        }
    }
    if !walk(t,0){return "",fmt.Errorf("focused checked type display exceeds bound")}
    // Charge the conservative amount before retaining any actual string.
    commit(used)
    rendered:=typedIRDiagnosticTypeDisplay(t)
    if len(rendered)>used||len(rendered)>limit{return "",fmt.Errorf("focused checked type display exceeds bound")}
    return rendered,nil
}

// A focused request first consumes the complete compact checked census.
// Bound that receipt separately: selected external source has an existing
// 64 MiB retained cap, and the opt-in local+external physical source
// receipt is capped at 128 MiB. One file hash plus each nonoverlapping
// declaration and its nested body gives at most three times file bytes.
// These limits do not alter the default or unfocused compact checker.
const (
    typedIRArchiveFocusedBaseFileMax = 128 << 20
    typedIRArchiveFocusedBaseHashMax = 3*typedIRArchiveFocusedBaseFileMax
    typedIRArchiveFocusedBaseTypeMax = 256 << 20
    typedIRArchiveFocusedBaseTypeTextMax = 256 << 10
    typedIRArchiveFocusedBaseReceiptMax = 256 << 20
)
type typedIRArchiveFocusedBaseWork struct {
    FileBytes int `json:"file_bytes"`
    HashBytes int `json:"hash_bytes"`
    TypeBudgetBytes int `json:"type_budget_bytes"`
    ReceiptBudgetBytes int `json:"receipt_budget_bytes"`
}
type typedIRArchiveFocusedBaseLimit struct{reason string}
func(e *typedIRArchiveFocusedBaseLimit)Error()string{return e.reason}
type typedIRArchiveFocusedBaseBudget struct{work typedIRArchiveFocusedBaseWork}
func(b *typedIRArchiveFocusedBaseBudget)spendFile(n int)error{
    if n<0||n>typedIRArchiveFocusedBaseFileMax-b.work.FileBytes{return &typedIRArchiveFocusedBaseLimit{"focused base checked source file bytes exceed bound"}}
    if err:=b.spendHash(n);err!=nil{return err}
    b.work.FileBytes+=n;return nil
}
func(b *typedIRArchiveFocusedBaseBudget)spendHash(n int)error{
    if n<0||n>typedIRArchiveFocusedBaseHashMax-b.work.HashBytes{return &typedIRArchiveFocusedBaseLimit{"focused base checked declaration hash bytes exceed bound"}}
    b.work.HashBytes+=n;return nil
}
func(b *typedIRArchiveFocusedBaseBudget)typeText(t types.Type)(string,error){
    rendered,err:=typedIRArchiveBoundedTypeText(t,min(typedIRArchiveFocusedBaseTypeTextMax,typedIRArchiveFocusedBaseTypeMax-b.work.TypeBudgetBytes),
        2048,64,func(used int){b.work.TypeBudgetBytes+=used})
    if err!=nil{return "",&typedIRArchiveFocusedBaseLimit{"focused base checked declaration type display exceeds bound"}}
    return rendered,nil
}
func(b *typedIRArchiveFocusedBaseBudget)spendRow(row typedIRArchiveDiagnosticSourceDeclaration)error{
    left:=typedIRArchiveFocusedBaseReceiptMax-b.work.ReceiptBudgetBytes
    if left<512{return &typedIRArchiveFocusedBaseLimit{"focused base checked declaration receipt bytes exceed bound"}}
    needed:=512
    for _,s:=range []string{row.ID,row.Function,row.Role,row.GoFile,row.GoSHA256,row.GoFileVersion,row.DeclarationSHA256,row.BodySHA256,row.Signature,row.Status}{
        if len(s)>(left-needed)/6{return &typedIRArchiveFocusedBaseLimit{"focused base checked declaration receipt bytes exceed bound"}}
        needed+=6*len(s)
    }
    b.work.ReceiptBudgetBytes+=needed;return nil
}

func(b *typedIRArchiveFocusedBaseBudget)spendFileRow(path,digest string)error{
    left:=typedIRArchiveFocusedBaseReceiptMax-b.work.ReceiptBudgetBytes
    if left<256{return &typedIRArchiveFocusedBaseLimit{"focused base checked file receipt bytes exceed bound"}}
    needed:=256
    for _,s:=range []string{path,digest}{if len(s)>(left-needed)/6{return &typedIRArchiveFocusedBaseLimit{"focused base checked file receipt bytes exceed bound"}};needed+=6*len(s)}
    b.work.ReceiptBudgetBytes+=needed;return nil
}
