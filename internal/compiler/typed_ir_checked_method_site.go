package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// Immutable source custody for an actually emitted concrete external
// MethodVal. Ordinary projected and curried constraint receivers have
// separate retrieval contracts. This is only a checked operation-site
// prerequisite; it grants no native operation, import, startup, or runtime authority.
type typedIRCheckedMethodSite struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    function *IRFunction
    instance IRInstanceID // actual source instance, including closure owner
    parent,target *typedIRInstance
    source *Package
    expression ast.Expr // exact original expression, possibly parenthesized
    selector *ast.SelectorExpr
    ref typedIRCallableRef
    block IRBlockID
    instructionIndex int
    instruction IRInstr
}

func typedIRSameMethodSitePath(a,b []int) bool {
    if len(a)!=len(b){return false}
    for j:=range a{if a[j]!=b[j]{return false}}
    return true
}
func typedIRMethodSiteCloneRef(ref typedIRCallableRef) typedIRCallableRef {
    ref.ReceiverPath=append([]int(nil),ref.ReceiverPath...)
    return ref
}
func typedIRMethodSiteCloneInstruction(i IRInstr) IRInstr {
    i.Inputs=append([]IRValueID(nil),i.Inputs...)
    i.Results=append([]IRValueID(nil),i.Results...)
    i.Places=append([]IRPlaceID(nil),i.Places...)
    i.FieldPath=append([]int(nil),i.FieldPath...)
    // Checked bound MethodRef has no composite keys or constant;
    // do not share mutable operand slices with consumers.
    return i
}
func typedIRMethodSiteIdentical(a,b types.Type) bool {
    return a!=nil&&b!=nil&&types.Identical(a,b)
}
func typedIRSameBoundMethodRef(a,b typedIRCallableRef) bool {
    return a.Kind==b.Kind&&a.Instance==b.Instance&&a.Closure==b.Closure&&
        a.Origin==b.Origin&&a.Selection==b.Selection&&a.ReceiverMode==b.ReceiverMode&&
        a.ReceiverBase==b.ReceiverBase&&a.Indirect==b.Indirect&&a.DynamicInterface==b.DynamicInterface&&
        typedIRSameMethodSitePath(a.ReceiverPath,b.ReceiverPath)&&
        a.Signature!=nil&&b.Signature!=nil&&types.Identical(a.Signature,b.Signature)&&
        typedIRMethodSiteIdentical(a.ReceiverType,b.ReceiverType)&&
        typedIRMethodSiteIdentical(a.DeclaredReceiver,b.DeclaredReceiver)
}
func typedIRCheckedBoundMethodInstructionBaseShape(i IRInstr) bool {
    return i.Op==IRMethodRef&&i.Instance!=0&&i.Symbol!=0&&i.Type!=0&&
        i.Callee==0&&i.Closure==0&&len(i.Places)==0&&len(i.Inputs)==1&&len(i.Results)==1&&
        i.Inputs[0]!=0&&i.Results[0]!=0&&i.Inputs[0]!=i.Results[0]&&
        !i.Spread&&!i.Ellipsis&&i.BoundMask==0&&len(i.CompositeKeys)==0&&
        i.Token==token.ILLEGAL&&i.Constant==nil&&i.Index==0&&i.Span.File!=0
}
func typedIRCheckedMethodInstructionShape(i IRInstr) bool {
    return typedIRCheckedBoundMethodInstructionBaseShape(i)&&i.DeclaringReceiver==0&&
        (i.Receiver==IRReceiverCopy||i.Receiver==IRReceiverPointer)
}
func typedIRCheckedConstraintMethodInstructionShape(i IRInstr) bool {
    return typedIRCheckedBoundMethodInstructionBaseShape(i)&&i.DeclaringReceiver!=0&&
        i.Receiver==IRReceiverConstraint
}
func typedIRCheckedAnyBoundMethodInstructionShape(i IRInstr) bool {
    return typedIRCheckedMethodInstructionShape(i)||typedIRCheckedConstraintMethodInstructionShape(i)
}
func typedIRSameCheckedMethodInstruction(a,b IRInstr) bool {
    return typedIRCheckedAnyBoundMethodInstructionShape(a)&&typedIRCheckedAnyBoundMethodInstructionShape(b)&&
        a.Instance==b.Instance&&a.Symbol==b.Symbol&&a.Type==b.Type&&a.Span==b.Span&&
        a.Inputs[0]==b.Inputs[0]&&a.Results[0]==b.Results[0]&&a.Receiver==b.Receiver&&
        a.DeclaringReceiver==b.DeclaringReceiver&&typedIRSameMethodSitePath(a.FieldPath,b.FieldPath)
}
func typedIRMethodSiteType(p *IRProgram,id IRTypeID) types.Type {
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
    return p.Types[id].Go
}
func typedIRMethodSiteValueType(p *IRProgram,f *IRFunction,id IRValueID) types.Type {
    if f==nil||id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
    return typedIRMethodSiteType(p,f.Values[id].Type)
}

// Find an actual source object within its own lowered frame, not merely
// a source interval. A nested FuncLit owns its body; an actual
// range-function callback owns its assignments/body, and its iterator
// expression remains evaluated in the outer frame.
func typedIRMethodSiteInFrame(b *typedIRInstanceBindings,instance IRInstanceID,root ast.Node,wanted ast.Expr) bool {
    if b==nil||b.Graph==nil||root==nil||wanted==nil{return false}
    found:=false
    ast.Inspect(root,func(n ast.Node)bool{
        if n==nil||found{return false}
        if n==wanted{found=true;return false}
        switch x:=n.(type){
        case *ast.FuncLit:return false
        case *ast.RangeStmt:
            if b.Graph.RangeClosure(instance,x)!=nil {
                found=typedIRMethodSiteInFrame(b,instance,x.X,wanted)
                return false
            }
        }
        return true
    })
    return found
}

// The same checked source-root receipt serves the exact single-site and
// phase-indexed source membership proofs.
func typedIRMethodSiteSourceRoots(b *typedIRInstanceBindings,f *IRFunction) (*Package,*typedIRInstance,[]ast.Node) {
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.Instance==0||
        b.Program.Function(f.Symbol)!=f{return nil,nil,nil}
    p:=b.Program
    source:=p.SourcePackage(f.Package)
    inst:=b.Graph.Instance(f.Instance)
    if source==nil||source.Type==nil||source.Info==nil||p.packageIDs[source.Type]!=f.Package||
        inst==nil||inst.External||inst.Package!=source||
        (f.Closure==0&&inst.InitOwner!=f.InitOwner) {
        return nil,nil,nil
    }
    var roots []ast.Node
    switch {
    case f.InitOwner:
        if f.Closure!=0||f.Decl!=nil||b.functions[f.Instance]!=f.Symbol{return nil,nil,nil}
        for _,init:=range source.Info.InitOrder {
            if init==nil||init.Rhs==nil{return nil,nil,nil}
            roots=append(roots,init.Rhs)
        }
    case f.Closure!=0:
        closure:=b.Graph.Closure(f.Closure)
        if closure==nil||closure.Instance!=f.Instance||closure.Package!=source||
            b.closures[f.Closure]!=f.Symbol||f.Decl!=nil||
            (closure.Range==nil)==(closure.Literal==nil){return nil,nil,nil}
        if closure.Range!=nil {
            if f.Body==nil||f.Body!=closure.Range.Body||b.Graph.RangeClosure(f.Instance,closure.Range)!=closure {
                return nil,nil,nil
            }
            roots=append(roots,closure.Range.Key,closure.Range.Value,closure.Range.Body)
        }else{
            if f.Body==nil||f.Body!=closure.Literal.Body||b.Graph.closureIDs[f.Instance][closure.Literal]!=f.Closure {
                return nil,nil,nil
            }
            roots=append(roots,closure.Literal.Body)
        }
    default:
        if inst.Decl==nil||f.Decl!=inst.Decl||f.Body==nil||f.Body!=inst.Decl.Body||
            b.functions[f.Instance]!=f.Symbol{return nil,nil,nil}
        roots=append(roots,inst.Decl.Body)
    }
    return source,inst,roots
}

func typedIRMethodSiteSourceOwner(b *typedIRInstanceBindings,f *IRFunction,expression ast.Expr) (*Package,*typedIRInstance) {
    if expression==nil{return nil,nil}
    source,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
    if source==nil||inst==nil{return nil,nil}
    count:=0
    for _,root:=range roots {
        if root!=nil&&typedIRMethodSiteInFrame(b,f.Instance,root,expression){count++}
    }
    if count!=1{return nil,nil}
    return source,inst
}

func (b *typedIRInstanceBindings) prepareCheckedMethodSite(f *IRFunction,block IRBlockID,
    index int,expression ast.Expr,ref typedIRCallableRef) (*typedIRCheckedMethodSite,error) {
    fail:=func()(*typedIRCheckedMethodSite,error){
        return nil,fmt.Errorf("unproved actual checked bound method site")
    }
    if b==nil||b.Program==nil||b.Program.Compiler==nil||b.Program.Compiler.fs==nil||b.Graph==nil||f==nil||
        expression==nil||block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||
        index<0||index>=len(f.Blocks[block].Instrs) {
        return fail()
    }
    p:=b.Program
    i:=f.Blocks[block].Instrs[index]
    if !typedIRCheckedAnyBoundMethodInstructionShape(i)||p.SpanNode(expression)!=i.Span||
        int(i.Span.File)>=len(p.Files) {
        return fail()
    }
    selector,_:=ast.Unparen(expression).(*ast.SelectorExpr)
    if selector==nil{return fail()}
    source,parent:=typedIRMethodSiteSourceOwner(b,f,expression)
    file:=p.Files[i.Span.File]
    if source==nil||parent==nil||file.Package!=f.Package||file.AST==nil||file.Source==nil||
        p.fileIDs[file.AST]!=i.Span.File {
        return fail()
    }
    actual,ok:=b.Graph.Resolve(f.Instance,selector)
    if !ok||actual.Kind!=typedIRBoundMethod||actual.DynamicInterface||actual.Closure!=0||
        actual.Origin==nil||actual.Selection==nil||actual.Selection!=source.Info.Selections[selector]||
        actual.Selection.Kind()!=types.MethodVal||actual.ReceiverBase!=selector.X||
        actual.Signature==nil||
        (actual.ReceiverMode!=typedIRPointerReceiver&&actual.ReceiverMode!=typedIRCopyReceiver&&
            actual.ReceiverMode!=typedIRConstraintReceiver)||
        !typedIRSameBoundMethodRef(actual,ref)||actual.Instance!=i.Instance||
        irCallableReceiverMode(actual.ReceiverMode)!=i.Receiver||
        !typedIRSameMethodSitePath(actual.ReceiverPath,i.FieldPath) {
        return fail()
    }
    receiverType:=source.Info.TypeOf(selector.X)
    if receiverType==nil{return fail()}
    actualReceiver,err:=b.Graph.ActualType(f.Instance,receiverType)
    if err!=nil||!typedIRMethodSiteIdentical(actualReceiver,actual.ReceiverType) {
        return fail()
    }
    target:=b.Graph.Instance(i.Instance)
    if target==nil||!target.External||target.InitOwner||target.Origin!=actual.Origin||
        target.Signature==nil||target.Signature.Recv()==nil||
        !typedIRMethodSiteIdentical(target.Signature.Recv().Type(),actual.DeclaredReceiver)||
        b.functions[i.Instance]!=i.Symbol||int(i.Symbol)>=len(p.Symbols) {
        return fail()
    }
    row:=p.Symbols[i.Symbol]
    callable:=typedIRSignatureWithoutReceiver(target.Signature)
    // The actual declaring receiver and the real sampled operand are
    // independent of inert receiver metadata retained when a signature
    // TypeID was interned. The original method selection is not inferred
    // from signature equality.
    if row.Object!=actual.Origin||row.Kind!=IRSymbolFunc||!row.External||
        callable==nil||!types.Identical(callable,actual.Signature)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),target.Signature)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),actual.Signature)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),actual.Signature) {
        return fail()
    }
    sampled:=typedIRMethodSiteValueType(p,f,i.Inputs[0])
    if i.Receiver==IRReceiverConstraint {
        // A late native MethodVal requires the actual original
        // TypeParam, the checker-selected concrete instance/path and
        // the original T sample, never an already projected pointer.
        if _,param:=types.Unalias(actual.Selection.Recv()).(*types.TypeParam);!param{return fail()}
        if actual.ReceiverMode!=typedIRConstraintReceiver||
            !typedIRMethodSiteIdentical(sampled,actual.ReceiverType)||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.DeclaringReceiver),actual.DeclaredReceiver)||
            len(actual.ReceiverPath)==0&&types.Identical(actual.ReceiverType,actual.DeclaredReceiver) {
            return fail()
        }
        chosen,method,receiver,err:=typedIRConcreteMethodSelection(parent,actual.Selection)
        if err!=nil||chosen==nil||method==nil||method.Origin()!=actual.Origin||
            !typedIRMethodSiteIdentical(receiver,actual.ReceiverType)||chosen.Indirect()!=actual.Indirect{return fail()}
        root,declaring,path,dynamic,err:=typedIRRootForConcreteSelection(chosen,receiver)
        if err!=nil||dynamic||root.Func!=target.Origin||
            !typedIRMethodSiteIdentical(declaring,actual.DeclaredReceiver)||
            !typedIRSameMethodSitePath(path,actual.ReceiverPath)||len(root.TypeArgs)!=len(target.Args){return fail()}
        for j,t:=range root.TypeArgs{if !types.Identical(t,target.Args[j]){return fail()}}
        // Preserve the same exact sampled-source producer contract as
        // the measured native constraint method proof. A mere matching
        // T type or another T SSA value cannot lend this receipt.
        receiverSpan:=p.SpanNode(ast.Unparen(actual.ReceiverBase))
        if receiverSpan.File==0||f.Values[i.Inputs[0]].Span!=receiverSpan||index==0{return fail()}
        sample:=f.Blocks[block].Instrs[index-1]
        if sample.Span!=receiverSpan||len(sample.Results)!=1||sample.Results[0]!=i.Inputs[0]{return fail()}
        count:=0
        for _,body:=range f.Blocks[1:]{for _,op:=range body.Instrs{for _,value:=range op.Results{
            if value==i.Inputs[0]{count++}
        }}}
        if count!=1{return fail()}
    }else if !typedIRMethodSiteIdentical(sampled,actual.DeclaredReceiver){
        return fail()
    }
    return &typedIRCheckedMethodSite{program:p,bindings:b,function:f,instance:f.Instance,
        parent:parent,target:target,source:source,expression:expression,selector:selector,
        ref:typedIRMethodSiteCloneRef(actual),block:block,instructionIndex:index,
        instruction:typedIRMethodSiteCloneInstruction(i)},nil
}

// Called only at the original actual IRMethodRef emission. Missing or
// ambiguous custody is retained as absence, so the optional prerequisite
// does not change existing provider admission. The future consumer must
// fail closed when the exact receipt cannot be retrieved. A duplicate
// result invalidates its recorded site rather than substituting another.
func (b *typedIRInstanceBindings) rememberCheckedBoundMethodSite(f *IRFunction,block IRBlockID,
    index int,expression ast.Expr,ref typedIRCallableRef,result IRValueID) {
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||result==0||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
        (ref.ReceiverMode!=typedIRCopyReceiver&&ref.ReceiverMode!=typedIRPointerReceiver&&
            ref.ReceiverMode!=typedIRConstraintReceiver) {
        return
    }
    // Dynamic interface method values have a different symbol/receiver
    // owner. Only concrete external methods enter this source receipt.
    target:=b.Graph.Instance(ref.Instance)
    if target==nil||!target.External{return}
    if b.methodSites==nil{b.methodSites=map[*IRFunction]map[IRValueID]*typedIRCheckedMethodSite{}}
    sites:=b.methodSites[f]
    if sites==nil{sites=map[IRValueID]*typedIRCheckedMethodSite{};b.methodSites[f]=sites}
    if _,exists:=sites[result];exists {
        sites[result]=nil
        return
    }
    // Capture exact immutable identities directly at emission. The
    // full source/frame/graph and uniqueness checks run only if a
    // future consumer asks for this prerequisite.
    if expression==nil||block==0||int(block)>=len(f.Blocks)||
        f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs) {
        sites[result]=nil;return
    }
    selector,_:=ast.Unparen(expression).(*ast.SelectorExpr)
    i:=f.Blocks[block].Instrs[index]
    if selector==nil||!typedIRCheckedAnyBoundMethodInstructionShape(i)||i.Results[0]!=result {
        sites[result]=nil;return
    }
    sites[result]=&typedIRCheckedMethodSite{program:b.Program,bindings:b,function:f,instance:f.Instance,
        parent:b.Graph.Instance(f.Instance),target:target,source:b.Program.SourcePackage(f.Package),
        expression:expression,selector:selector,ref:typedIRMethodSiteCloneRef(ref),
        block:block,instructionIndex:index,instruction:typedIRMethodSiteCloneInstruction(i)}
}

func (a *typedIRCheckedMethodSite) same(b *typedIRCheckedMethodSite) bool {
    return a!=nil&&b!=nil&&a.program==b.program&&a.bindings==b.bindings&&
        a.function==b.function&&a.instance==b.instance&&a.parent==b.parent&&a.target==b.target&&
        a.source==b.source&&a.expression==b.expression&&a.selector==b.selector&&
        a.block==b.block&&a.instructionIndex==b.instructionIndex&&
        typedIRSameBoundMethodRef(a.ref,b.ref)&&typedIRSameCheckedMethodInstruction(a.instruction,b.instruction)
}

// Preserve the existing already-projected ordinary consumer contract.
// No curried receiver can lend a factory exposure authorization.
func (b *typedIRInstanceBindings) checkedBoundMethodSite(f *IRFunction,i IRInstr) (*typedIRCheckedMethodSite,error) {
    if !typedIRCheckedMethodInstructionShape(i){return nil,irUnsupported(i.Span,"missing ordinary checked bound method site")}
    return b.checkedAnyBoundMethodSite(f,i)
}
func (b *typedIRInstanceBindings) checkedConstraintMethodSite(f *IRFunction,i IRInstr) (*typedIRCheckedMethodSite,error) {
    if !typedIRCheckedConstraintMethodInstructionShape(i){return nil,irUnsupported(i.Span,"missing checked constraint bound method site")}
    return b.checkedAnyBoundMethodSite(f,i)
}
func (b *typedIRInstanceBindings) checkedAnyBoundMethodSite(f *IRFunction,i IRInstr) (*typedIRCheckedMethodSite,error) {
    fail:=func()(*typedIRCheckedMethodSite,error){
        return nil,irUnsupported(i.Span,"missing or different original checked bound method site")
    }
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||len(f.Blocks)<2||!typedIRCheckedAnyBoundMethodInstructionShape(i) {
        return fail()
    }
    saved:=b.methodSites[f][i.Results[0]]
    if saved==nil||saved.program!=b.Program||saved.bindings!=b||saved.function!=f||
        saved.instance!=f.Instance||!typedIRSameCheckedMethodInstruction(saved.instruction,i) {
        return fail()
    }
    // The original producer still owns the same physical instruction and
    // sole result. No alternate instruction can borrow this receipt.
    count:=0
    for _,block:=range f.Blocks[1:] {
        for index,op:=range block.Instrs {
            for _,result:=range op.Results {
                if result!=i.Results[0]{continue}
                if block.ID!=saved.block||index!=saved.instructionIndex||
                    !typedIRSameCheckedMethodInstruction(op,saved.instruction) {
                    return fail()
                }
                count++
            }
        }
    }
    if count!=1{return fail()}
    current,err:=b.prepareCheckedMethodSite(f,saved.block,saved.instructionIndex,saved.expression,saved.ref)
    if err!=nil||!saved.same(current){return fail()}
    // The returned record is a fresh checked copy, not the stored
    // mutable map value or its operand/path slices.
    return current,nil
}
