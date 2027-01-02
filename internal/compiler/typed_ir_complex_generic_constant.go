package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "math"
 "reflect"
)

// Go records the argument of a constant conversion to a type parameter
// with its default source type, while the checked value remains the exact
// constant and the conversion itself is not a constant. In particular, the
// type-only ConvertibleTo API cannot justify typed int/float -> complex.
// Rejoin the original checked conversion and its actual specialized target
// and physical constant. Go 1.26.3 materializes the checked concrete
// source type before converting the resulting value to the destination.
func (e irRustEmitter) complexGenericConstantConversion(i IRInstr,from,to IRTypeID)(constant.Value,bool,error){
 p,f,q:=e.p,e.fn,e.interfaces
 if p==nil||f==nil||q==nil||q.program!=p||q.familyBindings==nil||
  q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.inventoryPending||f.Instance==0{return nil,false,nil}
 b:=q.familyBindings
 expr,source,owner,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(x ast.Expr)bool{
  _,ok:=x.(*ast.CallExpr);return ok
 })
 if !ok||source==nil||source.Info==nil||owner==nil{return nil,false,nil}
 call,ok:=expr.(*ast.CallExpr);if !ok{return nil,false,nil}
 dst,known:=source.Info.Types[ast.Unparen(call.Fun)]
 if !known||dst.Type==nil||!dst.IsType(){return nil,false,nil}
 param,ok:=types.Unalias(dst.Type).(*types.TypeParam)
 if !ok{return nil,false,nil}
 fail:=func()(constant.Value,bool,error){return nil,true,fmt.Errorf("unproved checked generic complex constant conversion")}
 if len(call.Args)!=1||call.Ellipsis.IsValid(){return fail()}
 original:=ast.Unparen(call.Args[0])
 arg,known:=source.Info.Types[original]
 if !known||arg.Type==nil{return fail()}
 // A runtime operand keeps the ordinary type-only conversion checks;
 // this receipt does not admit real runtime values as complex numbers.
 if arg.Value==nil{return nil,false,nil}
 result,known:=source.Info.Types[call]
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !known||result.Type==nil||result.Value!=nil||!types.Identical(result.Type,param)||
  !ok||param.Obj()==nil||source.Info.Uses[id]!=param.Obj()||
  source!=p.SourcePackage(f.Package)||owner!=b.Graph.Instance(f.Instance){return fail()}
 if from==0||int(from)>=len(p.Types)||to==0||int(to)>=len(p.Types)||
  i.Op!=IRConvert||i.Type!=to||len(i.Inputs)!=1||len(i.Results)!=1||
  !reflect.DeepEqual(i,IRInstr{Op:IRConvert,Type:to,Span:i.Span,Inputs:[]IRValueID{i.Inputs[0]},Results:[]IRValueID{i.Results[0]}}){return fail()}
 in,out:=i.Inputs[0],i.Results[0]
 if in==0||int(in)>=len(f.Values)||f.Values[in].ID!=in||f.Values[in].Type!=from||
  out==0||int(out)>=len(f.Values)||f.Values[out].ID!=out||f.Values[out].Type!=to{return fail()}
 actual,err:=b.Graph.ActualType(f.Instance,param)
 checkedSource,err2:=b.Graph.ActualType(f.Instance,arg.Type)
 target,sourceType:=p.Types[to].Go,p.Types[from].Go
 if err!=nil||err2!=nil||actual==nil||checkedSource==nil||sourceType==nil||target==nil||
  !types.Identical(actual,target)||!types.Identical(checkedSource,sourceType){return fail()}
 if k:=typedIRComplexKind(actual);k!=types.Complex64&&k!=types.Complex128{return fail()}
 basic,ok:=types.Unalias(checkedSource).Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsNumeric==0{return fail()}
 switch arg.Value.Kind(){case constant.Int,constant.Float,constant.Complex:default:return fail()}
 at:=typedIRFormatFloatPoint{e.block,e.instructionIndex}
 physical,ok:=typedIRFormatFloatCurrent(f,at)
 if !ok||!reflect.DeepEqual(physical,i){return fail()}
 frame:=typedIRStockScalarProducerFrame(p,f,nil)
 if frame==nil{return fail()}
 producer,point,ok:=frame.producer(f,in,at)
 if !ok||point.block!=at.block||producer.Op!=IRConst||producer.Type!=from||
  producer.Span!=p.SpanNode(original)||f.Values[in].Span!=producer.Span||
  producer.Constant==nil||producer.Constant.Kind()!=arg.Value.Kind()||
  !constant.Compare(producer.Constant,token.EQL,arg.Value)||
  !reflect.DeepEqual(producer,IRInstr{Op:IRConst,Type:from,Span:producer.Span,Constant:producer.Constant,Results:[]IRValueID{in}}){return fail()}
 // The compiler's noder.FixValue rounds the typed constant before
 // the instantiated conversion. The checker retains the original exact
 // constant value even when the operand has been assigned its default type.
 // Match that concrete source representation first, including named types.
 rounded,ok:=typedIRGenericComplexSourceConstant(arg.Value,basic,p.GoSizes,checkedSource)
 if !ok{return fail()}
 return rounded,true,nil
}

func typedIRGenericComplexSourceConstant(v constant.Value,basic *types.Basic,sizes types.Sizes,source types.Type)(constant.Value,bool){
 if v==nil||basic==nil||sizes==nil||source==nil{return nil,false}
 switch basic.Kind(){
 case types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
  iv:=constant.ToInt(v)
  if iv.Kind()!=constant.Int{return nil,false}
  width:=sizes.Sizeof(source)*8
  if width<8||width>64{return nil,false}
  if basic.Info()&types.IsUnsigned!=0{
   if u,ok:=constant.Uint64Val(iv);!ok||width<64&&u>(uint64(1)<<uint(width))-1{return nil,false}
  }else{
   x,ok:=constant.Int64Val(iv);if !ok||width<64&&(x < -(int64(1)<<uint(width-1))||x>(int64(1)<<uint(width-1))-1){return nil,false}
  }
  return iv,true
 case types.Float32,types.Float64,types.Complex64,types.Complex128:
  round:=func(c constant.Value)(constant.Value,bool){
   var x float64
   if basic.Kind()==types.Float32||basic.Kind()==types.Complex64{
    f,_:=constant.Float32Val(c);x=float64(f)
   }else{x,_=constant.Float64Val(c)}
   if math.IsInf(x,0)||math.IsNaN(x){return nil,false}
   return constant.MakeFloat64(x),true
  }
  re,ok:=round(constant.Real(v));if !ok{return nil,false}
  if basic.Kind()==types.Float32||basic.Kind()==types.Float64{
   if constant.Sign(constant.Imag(v))!=0{return nil,false}
   return re,true
  }
  im,ok:=round(constant.Imag(v));if !ok{return nil,false}
  return constant.BinaryOp(re,token.ADD,constant.MakeImag(im)),true
 }
 return nil,false
}
