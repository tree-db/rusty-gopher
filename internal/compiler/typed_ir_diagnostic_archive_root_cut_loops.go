package compiler

// Independently checked loop control for a disposable root-cut IR frame.
// This is not a general loop emitter or an authority to execute callbacks.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveRootCutLoopSource struct{
    stmt ast.Stmt
    body *ast.BlockStmt
    kind string
    source, key, value, bound, start *types.Var
    sourceExpr,keyExpr,valueExpr,boundExpr,startExpr *ast.Ident
    startBinary *ast.BinaryExpr
    breakFlag *types.Var
    breakFlagExpr *ast.Ident
    breakInit *ast.AssignStmt
    breakGuard *ast.IfStmt
    breakNext ast.Stmt
    structured bool
    structuredContinue bool
    breakParentGuard *ast.IfStmt
    breaks map[*ast.BranchStmt]*ast.AssignStmt
    init *ast.AssignStmt
    cond *ast.BinaryExpr
    post *ast.IncDecStmt
    continues map[*ast.BranchStmt]bool
}
type typedIRArchiveRootCutLoopRow struct{
    Kind string `json:"kind"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Preheader IRBlockID `json:"preheader"`
    Header IRBlockID `json:"header"`
    Body IRBlockID `json:"body"`
    Latch IRBlockID `json:"latch"`
    Exit IRBlockID `json:"exit"`
    NaturalTail IRBlockID `json:"natural_tail"`
    ContinueBlocks []IRBlockID `json:"continue_blocks"`
    BreakBlocks []IRBlockID `json:"break_blocks,omitempty"`
    InitialValue IRValueID `json:"initial_value,omitempty"`
    StartSymbol IRSymbolID `json:"start_symbol,omitempty"`
    BreakFlagSymbol IRSymbolID `json:"break_flag_symbol,omitempty"`
    Key IRSymbolID `json:"key_symbol"`
    Value IRSymbolID `json:"value_symbol,omitempty"`
    Sample IRValueID `json:"sample,omitempty"`
    State IRValueID `json:"state,omitempty"`
    Test IRValueID `json:"test"`
}
type typedIRRootCutLoopPoint struct{block IRBlockID; index int}
type typedIRArchiveRootCutLoopPhysical struct{
    rows []typedIRArchiveRootCutLoopRow
    bySource map[ast.Stmt]typedIRArchiveRootCutLoopRow
    rangeOps map[typedIRRootCutLoopPoint]bool
    stateTypes map[IRTypeID]string
}

// Current guarded continue forms are checked unsigned scalar equality
// or inequality, optionally after one checked constant bit mask. This
// deliberately excludes arbitrary effectful expressions and calls.
func typedIRArchiveRootCutLoopContinueCondition(info *types.Info,expr ast.Expr)bool{
    unsigned:=func(t types.Type)bool{
        if t==nil{return false};b,ok:=types.Unalias(t).Underlying().(*types.Basic)
        return ok&&b.Info()&types.IsUnsigned!=0&&b.Info()&types.IsUntyped==0
    }
    local:=func(expr ast.Expr)bool{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return false}
        v,ok:=info.Uses[id].(*types.Var)
        return ok&&v.Pkg()!=nil&&!v.IsField()&&v.Parent()!=v.Pkg().Scope()&&unsigned(v.Type())&&types.Identical(info.TypeOf(id),v.Type())
    }
    integer:=func(expr ast.Expr)bool{
        tv,ok:=info.Types[ast.Unparen(expr)];return ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int
    }
    c,ok:=ast.Unparen(expr).(*ast.BinaryExpr)
    if !ok||(c.Op!=token.EQL&&c.Op!=token.NEQ)||!integer(c.Y){return false}
    if local(c.X){return true}
    mask,ok:=ast.Unparen(c.X).(*ast.BinaryExpr)
    return ok&&mask.Op==token.AND&&local(mask.X)&&integer(mask.Y)&&unsigned(info.TypeOf(mask))
}

func typedIRArchiveRootCutLoopSources(decl *ast.FuncDecl,info *types.Info,structuredProfile ...bool)(map[ast.Stmt]*typedIRArchiveRootCutLoopSource,error){
    fail:=func(why string)(map[ast.Stmt]*typedIRArchiveRootCutLoopSource,error){return nil,fmt.Errorf("unproved checked root loop: %s",why)}
    if decl==nil||decl.Body==nil||info==nil{return fail("missing actual source")}
    parents:=typedIRArchiveRootCutParents(decl.Body)
    origin,ok:=info.Defs[decl.Name].(*types.Func);if !ok{return fail("checked root loop function")};sig,ok:=origin.Type().(*types.Signature)
    if !ok{return fail("checked root loop function signature")}
    tupleMode:=typedIRFocusedRootCutCountedTupleSignature(sig)
    structured:=len(structuredProfile)>=1&&structuredProfile[0]
    continueMode:=len(structuredProfile)==2&&structuredProfile[1]
    if len(structuredProfile)>2||structured&&!tupleMode||continueMode&&!structured{return fail("exact separate checked structured counted tuple profile")}
    out:=map[ast.Stmt]*typedIRArchiveRootCutLoopSource{}
    problem:=""
    ident:=func(expr ast.Expr,def bool)(*ast.Ident,*types.Var){
        id,ok:=expr.(*ast.Ident);if !ok||id.Name=="_"{return nil,nil}
        obj:=info.Uses[id];if def{obj=info.Defs[id]}
        v,_:=obj.(*types.Var);if v==nil||v.IsField()||v.Pkg()==nil||v.Parent()==v.Pkg().Scope()||!types.Identical(info.TypeOf(id),v.Type()){return nil,nil};return id,v
    }
    visited:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        visited++;if visited>4096{problem="bounded checked loop source nodes";return false}
        var row *typedIRArchiveRootCutLoopSource
        switch x:=n.(type){
        case *ast.RangeStmt:
            if tupleMode{problem="separate checked counted tuple loop profile";return false}
            if x.Tok!=token.DEFINE||x.Body==nil{problem="exact two destination slice range declaration";return false}
            row=&typedIRArchiveRootCutLoopSource{stmt:x,body:x.Body,kind:"slice_pair",continues:map[*ast.BranchStmt]bool{}}
            row.sourceExpr,row.source=ident(x.X,false);row.keyExpr,row.key=ident(x.Key,true);row.valueExpr,row.value=ident(x.Value,true)
            if row.source==nil||row.key==nil||row.value==nil||row.key==row.value||!types.Identical(row.key.Type(),types.Typ[types.Int]){
                problem="exact sampled slice and two checked range destinations";return false
            }
            slice,ok:=types.Unalias(row.source.Type()).Underlying().(*types.Slice)
            if !ok||!types.Identical(slice.Elem(),types.Typ[types.Byte])||!types.Identical(row.value.Type(),slice.Elem()){
                problem="bounded two-value byte slice range";return false
            }
        case *ast.ForStmt:
            a,ok:=x.Init.(*ast.AssignStmt);c,cOK:=x.Cond.(*ast.BinaryExpr);post,pOK:=x.Post.(*ast.IncDecStmt)
            if !ok||!cOK||!pOK||x.Body==nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||c.Op!=token.LSS||post.Tok!=token.INC{
                problem="exact unsigned counted loop source shape";return false
            }
            row=&typedIRArchiveRootCutLoopSource{stmt:x,body:x.Body,kind:"unsigned_count",init:a,cond:c,post:post,continues:map[*ast.BranchStmt]bool{}}
            row.keyExpr,row.key=ident(a.Lhs[0],true);row.boundExpr,row.bound=ident(c.Y,false)
            _,left:=ident(c.X,false);_,inc:=ident(post.X,false)
            if row.key==nil||row.bound==nil||row.key==row.bound||left!=row.key||inc!=row.key||!types.Identical(row.key.Type(),row.bound.Type()){
                problem="same checked unsigned loop induction and bound objects";return false
            }
            basic,ok:=types.Unalias(row.key.Type()).(*types.Basic)
            tv:=info.Types[a.Rhs[0]]
            if tupleMode{
                // Separate executable counted tuple mode: a checked
                // uint16 start sample plus the exact ordinary unit
                // constant, not host-width widening or saturation.
                start,sOK:=ast.Unparen(a.Rhs[0]).(*ast.BinaryExpr)
                if !sOK||start.Op!=token.ADD||!types.Identical(row.key.Type(),types.Typ[types.Uint16])||!types.Identical(tv.Type,row.key.Type())||tv.Value!=nil{
                    problem="exact checked uint16 lexical-start addition induction";return false
                }
                row.startExpr,row.start=ident(ast.Unparen(start.X),false)
                one:=info.Types[ast.Unparen(start.Y)]
                if row.start==nil||row.start==row.key||row.start==row.bound||!types.Identical(row.start.Type(),row.key.Type())||one.Type==nil||
                    one.Value==nil||one.Value.Kind()!=constant.Int||one.Value.ExactString()!="1"||!types.AssignableTo(one.Type,row.key.Type()){
                    problem="exact checked uint16 lexical start and unit sample";return false
                }
                row.kind="unsigned_count_tuple";row.structured=structured;row.structuredContinue=continueMode;row.startBinary=start;row.breaks=map[*ast.BranchStmt]*ast.AssignStmt{}
            }else if !ok||basic.Info()&types.IsUnsigned==0||basic.Info()&types.IsUntyped!=0||tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Value.ExactString()!="0"||!types.Identical(tv.Type,row.key.Type()){
                problem="exact checked unsigned zero and unit induction";return false
            }
        }
        if row==nil{return true}
        if len(out)>=8||len(row.body.List)==0{problem="bounded nonempty root loop roster";return false}
        for par:=parents[n];par!=nil;par=parents[par]{switch par.(type){case *ast.ForStmt,*ast.RangeStmt:problem="no nested root loop grant";return false}}
        out[row.stmt]=row
        return true
    })
    if problem!=""{return fail(problem)}
    if len(out)==0{return out,nil}
    if tupleMode{if len(out)!=1{return fail("exact one checked counted tuple loop")}}else if sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type()){return fail("exact unnamed canonical error loop root result")}
    visited=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        visited++;if visited>4096{problem="bounded checked loop source uses";return false}
        var owner *typedIRArchiveRootCutLoopSource
        for parent:=parents[n];parent!=nil;parent=parents[parent]{
            if stmt,ok:=parent.(ast.Stmt);ok&&out[stmt]!=nil{owner=out[stmt];break}
        }
        if br,ok:=n.(*ast.BranchStmt);ok{
            if owner==nil||br.Label!=nil||br.Pos()<owner.body.Pos()||br.End()>owner.body.End()||(br.Tok!=token.CONTINUE&&(br.Tok!=token.BREAK||owner.kind!="unsigned_count_tuple")){problem="only checked unlabeled loop continue";return false}
            if owner.structuredContinue&&br.Tok==token.CONTINUE{
                // The independently checked structured cursor owns the
                // nested statement region and exact source jump. The
                // loop proof owns only its latch destination and closed
                // predecessor roster in this explicit continuation mode.
                owner.continues[br]=true;return true
            }
            block,ok:=parents[br].(*ast.BlockStmt)
            guard,gOK:=parents[block].(*ast.IfStmt)
            if !ok||!gOK||guard.Body!=block||guard.Init!=nil||guard.Else!=nil||parents[guard]!=owner.body{problem="exact singly guarded continue lexical block";return false}
            next:=false;for i,stmt:=range owner.body.List{if stmt==guard&&i+1<len(owner.body.List){next=true}}
            if !next{problem="exact guarded continue false lexical continuation";return false}
            if !typedIRArchiveRootCutLoopContinueCondition(info,guard.Cond)&&!(owner.structured&&br.Tok==token.BREAK&&typedIRRootBooleanBool(info.TypeOf(guard.Cond))){problem="checked pure scalar/constant guarded continue condition";return false}
            if br.Tok==token.CONTINUE{
                if len(block.List)!=1||block.List[0]!=br{problem="exact singly guarded continue lexical block";return false}
                owner.continues[br]=true
            }else{
                if len(owner.breaks)!=0||len(block.List)!=2||block.List[1]!=br{problem="exact guarded scalar flag store then unlabeled break";return false}
                assign,aOK:=block.List[0].(*ast.AssignStmt)
                if !aOK||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{problem="exact guarded scalar flag store then unlabeled break";return false}
                id,v:=ident(assign.Lhs[0],false);literal,lOK:=ast.Unparen(assign.Rhs[0]).(*ast.Ident)
                if v==nil||v==owner.key||v==owner.bound||v==owner.start||!types.Identical(v.Type(),types.Typ[types.Bool])||
                    !lOK||info.Uses[literal]!=types.Universe.Lookup("false"){problem="exact checked break flag false assignment";return false}
                owner.breakFlag,owner.breakFlagExpr=v,id;owner.breaks[br]=assign
            }
        }
        if owner==nil||n.Pos()<owner.body.Pos()||n.End()>owner.body.End(){return true}
        protected:=func(expr ast.Expr)bool{
            var found bool
            ast.Inspect(expr,func(node ast.Node)bool{if id,ok:=node.(*ast.Ident);ok{v,_:=info.Uses[id].(*types.Var);found=found||v!=nil&&(v==owner.key||v==owner.value||v==owner.bound||v==owner.source||v==owner.start)};return !found})
            return found
        }
        switch x:=n.(type){
        case *ast.AssignStmt:for _,lhs:=range x.Lhs{if protected(lhs){problem="loop induction and sampled descriptor/bound cannot be overwritten";return false}}
        case *ast.IncDecStmt:if protected(x.X){problem="loop induction cannot change in body";return false}
        case *ast.UnaryExpr:if x.Op==token.AND&&protected(x.X){problem="loop sample or induction cannot escape by address";return false}
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.LabeledStmt,*ast.SwitchStmt,*ast.TypeSwitchStmt,*ast.SelectStmt,*ast.SendStmt:
            problem="unproved loop-local source control or effect";return false
        }
        return true
    })
    if problem!=""{return fail(problem)}
    if tupleMode{
        for _,row:=range out{
            if row.structuredContinue{
                if len(row.continues)==0||len(row.breaks)!=0||row.breakFlag!=nil{return fail("exact structured continue-only loop source roster")};continue
            }
            if len(row.breaks)!=1||row.breakFlag==nil{return fail("exact one checked counted tuple guarded break")}
            block,ok:=parents[row.stmt].(*ast.BlockStmt);if !ok{return fail("exact enclosing counted tuple loop block")}
            var after ast.Stmt
            for j,stmt:=range block.List{if stmt==row.stmt&&j+1<len(block.List){after=block.List[j+1];if j+2<len(block.List){row.breakNext=block.List[j+2]}}}
            if row.breakNext==nil{
                parent,ok:=parents[block].(*ast.IfStmt)
                if !row.structured||!ok||parent.Body!=block||parent.Init!=nil||parent.Else!=nil{return fail("exact checked enclosing nonterminal counted tuple continuation")}
                row.breakParentGuard=parent
            }
            // Initial flag may be separated by unrelated local scalar
            // declarations; its checked object must be uniquely initialized
            // before the loop within this exact lexical block.
            for _,stmt:=range block.List{if stmt==row.stmt{break};a,yes:=stmt.(*ast.AssignStmt);if !yes||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue};_,obj:=ident(a.Lhs[0],true);if obj!=row.breakFlag{continue}
                lit,ok:=ast.Unparen(a.Rhs[0]).(*ast.Ident);if !ok||info.Uses[lit]!=types.Universe.Lookup("true")||row.breakInit!=nil{return fail("exact checked break flag true initialization")};row.breakInit=a
            }
            guard,ok:=after.(*ast.IfStmt);if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("exact checked break flag continuation")}
            _,obj:=ident(guard.Cond,false);if obj!=row.breakFlag||row.breakInit==nil{return fail("exact checked break flag continuation sample")};if _,ok:=guard.Body.List[0].(*ast.ReturnStmt);!ok{return fail("exact checked break flag terminal continuation")};row.breakGuard=guard
            uses:=0;ast.Inspect(decl.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==row.breakFlag{if id==row.breakFlagExpr||id==guard.Cond{uses++}else{uses+=1000}};return true})
            if uses!=2{return fail("exact closed checked break flag source uses")}
        }
    }
    return out,nil
}

func typedIRArchiveRootCutLoopsPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    sources map[ast.Stmt]*typedIRArchiveRootCutLoopSource,points map[IRValueID]typedIRArchiveRootCutProducer,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootCutLoopPhysical,error){
    fail:=func(why string)(*typedIRArchiveRootCutLoopPhysical,error){return nil,fmt.Errorf("unproved physical root loop: %s",why)}
    if p==nil||b==nil||b.Program!=p||f==nil||f.Decl==nil||f.Decl.Body==nil||info==nil||budget==nil||len(sources)>8||len(f.Blocks)>512{return fail("bounded actual frame and source roster")}
    out:=&typedIRArchiveRootCutLoopPhysical{bySource:map[ast.Stmt]typedIRArchiveRootCutLoopRow{},rangeOps:map[typedIRRootCutLoopPoint]bool{},stateTypes:map[IRTypeID]string{}}
    uses:=typedIRArchiveRootCutCallbackValueUses(f)
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&types.Identical(p.Types[id].Go,t)}
    value:=func(id IRValueID,ty types.Type,span IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==span&&same(f.Values[id].Type,ty)}
    in:=func(a,extent IRSpan)bool{return a.File==extent.File&&a.File!=0&&a.Start>=extent.Start&&a.End<=extent.End&&a.End>=a.Start}
    jump:=func(block IRBlockID,to IRBlockID,span IRSpan)bool{
        if block==0||int(block)>=len(f.Blocks)||to==0||int(to)>=len(f.Blocks){return false}
        x:=f.Blocks[block].Term;return x.Kind==IRJump&&!x.UseResultSlots&&x.Span==span&&len(x.Inputs)==0&&len(x.Targets)==1&&x.Targets[0]==to
    }
    blockValid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    pred:=map[IRBlockID][]IRBlockID{}
    for _,block:=range f.Blocks[1:]{for _,to:=range block.Term.Targets{if !blockValid(to){return fail("valid loop CFG target")};pred[to]=append(pred[to],block.ID)}}
    exactPred:=func(id IRBlockID,want map[IRBlockID]bool)bool{
        if len(pred[id])!=len(want){return false};seen:=map[IRBlockID]bool{}
        for _,from:=range pred[id]{if !want[from]||seen[from]{return false};seen[from]=true};return true
    }
    plain:=func(op IRInstr)bool{return typedIRArchiveRootCutCallbackNeutralMetadata(op)&&op.Callee==0&&op.Instance==0&&op.Receiver==0&&!op.Ellipsis&&!op.Spread&&len(op.FieldPath)==0&&op.BoundMask==0}
    noArgs:=func(op IRInstr)bool{return len(op.Inputs)==0&&len(op.Results)==0&&len(op.Places)==0}
    slot:=func(v *types.Var)(IRSymbolID,bool){return typedIRArchiveRootCutCallbackOwnedSlot(p,b,f,v,append(append([]IRSymbolID{},f.Params...),f.Locals...))}
    load:=func(op IRInstr,id IRSymbolID,opSpan,placeSpan IRSpan)(IRValueID,bool){
        if !plain(op)||op.Op!=IRLoad||op.Symbol!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||op.Span!=opSpan||op.Type!=p.Symbols[id].Type||
            len(op.Inputs)!=0||len(op.Results)!=1||len(op.Places)!=1||!typedIRArchiveRootCutCallbackSlotPlace(p,f,op.Places[0],id,placeSpan)||
            !value(op.Results[0],p.Symbols[id].Object.Type(),opSpan){return 0,false};return op.Results[0],true
    }
    declare:=func(op IRInstr,id IRSymbolID,span IRSpan)bool{
        return plain(op)&&op.Op==IRDeclare&&op.Symbol==id&&op.Type==p.Symbols[id].Type&&op.Span==span&&op.Constant==nil&&op.Token==token.ILLEGAL&&noArgs(op)
    }
    store:=func(op IRInstr,id IRSymbolID,v IRValueID,opSpan,placeSpan IRSpan)bool{
        return plain(op)&&op.Op==IRStore&&op.Symbol==0&&op.Type==0&&op.Span==opSpan&&op.Constant==nil&&op.Token==token.ILLEGAL&&len(op.Results)==0&&
            len(op.Inputs)==1&&op.Inputs[0]==v&&len(op.Places)==1&&typedIRArchiveRootCutCallbackSlotPlace(p,f,op.Places[0],id,placeSpan)
    }
    constValue:=func(op IRInstr,ty types.Type,span IRSpan,want string)(IRValueID,bool){
        if !plain(op)||op.Op!=IRConst||op.Symbol!=0||op.Token!=token.ILLEGAL||op.Constant==nil||op.Constant.Kind()!=constant.Int||op.Constant.ExactString()!=want||
            op.Span!=span||!same(op.Type,ty)||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=1||!value(op.Results[0],ty,span){return 0,false};return op.Results[0],true
    }
    binary:=func(op IRInstr,ty types.Type,span IRSpan,tok token.Token,a,c IRValueID)(IRValueID,bool){
        if !plain(op)||op.Op!=IRBinary||op.Symbol!=0||op.Constant!=nil||op.Token!=tok||op.Span!=span||!same(op.Type,ty)||len(op.Places)!=0||len(op.Inputs)!=2||
            op.Inputs[0]!=a||op.Inputs[1]!=c||len(op.Results)!=1||!value(op.Results[0],ty,span){return 0,false};return op.Results[0],true
    }
    // Traverse source order rather than map iteration order.
    ordered:=[]*typedIRArchiveRootCutLoopSource{}
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{if stmt,ok:=n.(ast.Stmt);ok&&sources[stmt]!=nil{ordered=append(ordered,sources[stmt])};return true})
    if len(ordered)!=len(sources){return fail("complete actual loop source order")}
    for _,s:=range ordered{
        if s==nil||s.stmt==nil||s.body==nil{return fail("exact loop source row")}
        fresh,e:=typedIRLoopFresh(p.SourcePackage(f.Package),s.stmt);if e!=nil||!fresh{return fail("checked fresh iteration cells")}
        span,extent:=p.SpanNode(s.stmt),p.SpanNode(s.body)
        if span.File!=f.File||!in(extent,span){return fail("exact physical loop source span")}
        row:=typedIRArchiveRootCutLoopRow{Kind:s.kind,Span:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},ContinueBlocks:[]IRBlockID{}}
        key,ok:=slot(s.key);if !ok{return fail("exact canonical loop induction slot")};row.Key=key
        writes:=map[typedIRRootCutLoopPoint]bool{}
        reads:=map[typedIRRootCutLoopPoint]bool{}
        // Every source sampled protected variable body read must retain
        // its canonical whole slot, with exactly one physical load.
        sourceReads:=map[IRSpan]IRSymbolID{}
        slots:=map[IRSymbolID]bool{key:true}
        readonly:=map[IRSymbolID]bool{}
        addReads:=func(object *types.Var,symbol IRSymbolID)bool{
            ok:=true
            ast.Inspect(s.body,func(n ast.Node)bool{if id,yes:=n.(*ast.Ident);yes&&info.Uses[id]==object{
                sp:=p.SpanNode(id);if sourceReads[sp]!=0{ok=false;return false};sourceReads[sp]=symbol
            };return ok});return ok
        }
        if !addReads(s.key,key){return fail("unique source induction samples")}
        if s.kind=="slice_pair"{
            vi,ok:=slot(s.value);src,srcOK:=slot(s.source);if !ok||!srcOK||vi==key||src==key||src==vi{return fail("distinct canonical slice range slots")}
            row.Value=vi;slots[vi]=true;readonly[src]=true
            if !addReads(s.source,src)||!addReads(s.value,vi){return fail("unique source range value samples")}
            var init,next typedIRRootCutLoopPoint;initFound,nextFound:=false,false
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
                if op.Span!=span{continue}
                switch op.Op{case IRRangeInit:if initFound{return fail("unique checked range initializer")};initFound=true;init=typedIRRootCutLoopPoint{block.ID,i}
                case IRRangeNext:if nextFound{return fail("unique checked range next")};nextFound=true;next=typedIRRootCutLoopPoint{block.ID,i}}
            }}
            if !initFound||!nextFound||init.block==next.block||init.index<1||next.index!=0{return fail("exact range initializer/header chronology")}
            pre,head:=f.Blocks[init.block],f.Blocks[next.block]
            initOp,nextOp:=pre.Instrs[init.index],head.Instrs[0]
            rangePlain:=func(op IRInstr)bool{copy:=op;copy.Index=0;return plain(copy)&&op.Index==2&&op.Symbol==0&&op.Constant==nil&&op.Token==token.ILLEGAL&&len(op.Places)==0}
            smp,ok:=load(pre.Instrs[init.index-1],src,p.SpanNode(s.sourceExpr),p.SpanNode(s.sourceExpr))
            if !ok||uses[smp]!=1||!rangePlain(initOp)||len(initOp.Inputs)!=1||initOp.Inputs[0]!=smp||len(initOp.Results)!=1||init.index+1!=len(pre.Instrs)||
                !jump(init.block,next.block,span)||!rangePlain(nextOp)||len(nextOp.Inputs)!=1||nextOp.Inputs[0]!=initOp.Results[0]||len(nextOp.Results)!=3||len(head.Instrs)!=1{
                return fail("exact once sampled range descriptor and paired iterator state")
            }
            state,t:=initOp.Results[0],initOp.Type
            if state==0||int(state)>=len(f.Values)||f.Values[state].ID!=state||f.Values[state].Span!=span||f.Values[state].Type!=t||uses[state]!=1||
                t==0||int(t)>=len(p.Types)||p.Types[t].ID!=t||p.Types[t].Kind!=IRTypeRangeState||p.Types[t].Go!=nil||nextOp.Type!=t{
                return fail("exact synthetic iterator state identity")
            }
            shape:=p.Types[t]
            if !same(shape.RangeSource,s.source.Type())||!same(shape.RangeKey,s.key.Type())||!same(shape.RangeValue,s.value.Type())||
                !value(nextOp.Results[0],types.Typ[types.Bool],span)||!value(nextOp.Results[1],s.key.Type(),span)||!value(nextOp.Results[2],s.value.Type(),span)||
                uses[nextOp.Results[0]]!=1||uses[nextOp.Results[1]]!=1||uses[nextOp.Results[2]]!=1{
                return fail("exact range state and next tuple component types")
            }
            row.Preheader,row.Header,row.Latch,row.Sample,row.State,row.Test=init.block,next.block,next.block,smp,state,nextOp.Results[0]
            term:=head.Term
            if term.Kind!=IRBranch||term.UseResultSlots||term.Span!=span||len(term.Inputs)!=1||term.Inputs[0]!=row.Test||len(term.Targets)!=2{return fail("exact range next true/false edge")}
            row.Body,row.Exit=term.Targets[0],term.Targets[1]
            if !blockValid(row.Body)||!blockValid(row.Exit){return fail("actual range body and exit blocks")}
            body:=f.Blocks[row.Body].Instrs
            if len(body)<4||!declare(body[0],key,span)||!declare(body[1],vi,span)||!store(body[2],key,nextOp.Results[1],span,span)||!store(body[3],vi,nextOp.Results[2],span,span){
                return fail("exact current range destination declarations and tuple bindings")
            }
            for i:=0;i<4;i++{writes[typedIRRootCutLoopPoint{row.Body,i}]=true}
            out.rangeOps[init]=true;out.rangeOps[next]=true
            a,e:=budget.typeText(s.source.Type());if e!=nil{return nil,e};k,e:=budget.typeText(s.key.Type());if e!=nil{return nil,e};v,e:=budget.typeText(s.value.Type());if e!=nil{return nil,e}
            name:="range_state<"+a+","+k+","+v+">"
            if previous:=out.stateTypes[t];previous!=""&&previous!=name{return fail("consistent exact iterator type display")};out.stateTypes[t]=name
        }else if s.kind=="unsigned_count"||s.kind=="unsigned_count_tuple"{
            bound,ok:=slot(s.bound);if !ok||bound==key{return fail("distinct canonical counted bound")}
            readonly[bound]=true;if !addReads(s.bound,bound){return fail("unique source counted bound samples")}
            var start IRSymbolID
            if s.kind=="unsigned_count_tuple"{
                var startOK bool;start,startOK=slot(s.start);if !startOK||start==key||start==bound||s.startBinary==nil{return fail("distinct canonical lexical counted start")}
                readonly[start]=true;row.StartSymbol=start;if !addReads(s.start,start){return fail("unique source counted start samples")}
            }
            var condition typedIRRootCutLoopPoint;conditionFound:=false
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{if op.Span==p.SpanNode(s.cond)&&op.Op==IRBinary{
                if conditionFound{return fail("unique checked counted condition")};conditionFound=true;condition=typedIRRootCutLoopPoint{block.ID,i}
            }}}
            if !conditionFound||condition.index!=2{return fail("exact sampled count header chronology")}
            head:=f.Blocks[condition.block];if len(head.Instrs)!=3{return fail("exact counted header instruction roster")}
            left,ok:=load(head.Instrs[0],key,p.SpanNode(s.cond.X),p.SpanNode(s.cond.X))
            right,ok2:=load(head.Instrs[1],bound,p.SpanNode(s.cond.Y),p.SpanNode(s.cond.Y))
            bt:=info.TypeOf(s.cond)
            test,ok3:=binary(head.Instrs[2],bt,p.SpanNode(s.cond),token.LSS,left,right)
            if !(types.Identical(bt,types.Typ[types.Bool])||types.Identical(bt,types.Typ[types.UntypedBool]))||!ok||!ok2||!ok3||uses[left]!=1||uses[right]!=1||uses[test]!=1{return fail("exact count bound/induction sampled comparison")}
            term:=head.Term
            if term.Kind!=IRBranch||term.UseResultSlots||term.Span!=span||len(term.Inputs)!=1||term.Inputs[0]!=test||len(term.Targets)!=2{return fail("exact counted true/false edge")}
            row.Header,row.Body,row.Exit,row.Test,row.Sample=condition.block,term.Targets[0],term.Targets[1],test,right
            reads[typedIRRootCutLoopPoint{row.Header,0}]=true;reads[typedIRRootCutLoopPoint{row.Header,1}]=true
            // Identify the distinct exact source preheader and fresh-cell
            // post block from their actual jumps and source spans.
            for _,candidate:=range pred[row.Header]{
                block:=f.Blocks[candidate];n:=len(block.Instrs)
                if !jump(candidate,row.Header,span){return fail("exact counted header predecessor jump")}
                if n>=3&&block.Instrs[n-2].Op==IRDeclare&&block.Instrs[n-2].Span==p.SpanNode(s.init){
                    if row.Preheader!=0{return fail("unique counted initialization predecessor")}
                    init:=p.SpanNode(s.init);var initial IRValueID
                    if s.kind=="unsigned_count_tuple"{
                        if n<5{return fail("exact sampled counted lexical start chronology")}
                        calc:=block.Instrs[n-3]
                        if len(calc.Inputs)!=2||len(calc.Results)!=1{return fail("exact counted lexical start producer")}
                        initial=calc.Results[0];lhs,rhs:=calc.Inputs[0],calc.Inputs[1]
                        lp,lOK:=points[lhs];rp,rOK:=points[rhs]
                        if !lOK||!rOK||lp.block!=candidate||rp.block!=candidate||lp.index>=rp.index||rp.index!=n-4||
                            !types.Identical(s.key.Type(),types.Typ[types.Uint16]){return fail("exact sampled counted start operands")}
                        sampled,ok:=load(lp.op,start,p.SpanNode(s.startExpr),p.SpanNode(s.startExpr))
                        checked,ok2:=binary(calc,s.key.Type(),p.SpanNode(s.startBinary),token.ADD,lhs,rhs)
                        if !ok||!ok2||sampled!=lhs||checked!=initial||uses[lhs]!=1||uses[rhs]!=1||uses[initial]!=1{return fail("exact checked wrapping uint16 counted start addition")}
                        // The prior generic recursive argument proof
                        // verifies the actual checked integer constant
                        // (including ordinary contextual conversion),
                        // while the canonical start sample above seals
                        // the exact b.locals binding and source slot.
                        last,e:=typedIRArchiveRootCutArgument(p,f,info,s.startBinary,initial,points,nil,candidate,lp.index-1,n-2)
                        if e!=nil||last!=n-3{return fail("exact checked counted start operand source")}
                        if lp.index+1!=rp.index{
                            if lp.index+2!=rp.index||rp.op.Op!=IRConvert||len(rp.op.Inputs)!=1{return fail("exact contiguous counted start expression")}
                            cp,ok:=points[rp.op.Inputs[0]];if !ok||cp.block!=candidate||cp.index!=lp.index+1||uses[rp.op.Inputs[0]]!=1{return fail("exact checked counted start constant conversion")}
                        }
                        reads[typedIRRootCutLoopPoint{candidate,lp.index}]=true;row.InitialValue=initial
                    }else{
                        var ok bool;initial,ok=constValue(block.Instrs[n-3],s.key.Type(),p.SpanNode(s.init.Rhs[0]),"0")
                        if !ok||uses[initial]!=1{return fail("exact checked counted zero initialization")}
                    }
                    if !declare(block.Instrs[n-2],key,init)||!store(block.Instrs[n-1],key,initial,init,p.SpanNode(s.keyExpr)){
                        return fail("exact checked counted zero initialization")
                    }
                    row.Preheader=candidate;writes[typedIRRootCutLoopPoint{candidate,n-2}]=true;writes[typedIRRootCutLoopPoint{candidate,n-1}]=true
                }else{
                    if row.Latch!=0||n!=7{return fail("exact distinct counted fresh iteration post")}
                    x:=block.Instrs;post:=p.SpanNode(s.post);idsp:=p.SpanNode(s.post.X)
                    old,ok:=load(x[0],key,span,span)
                    prev,ok2:=load(x[3],key,post,idsp)
                    one,ok3:=constValue(x[4],s.key.Type(),post,"1")
                    inc,ok4:=binary(x[5],s.key.Type(),post,token.ADD,prev,one)
                    if !ok||!ok2||!ok3||!ok4||uses[old]!=1||uses[prev]!=1||uses[one]!=1||uses[inc]!=1||
                        !declare(x[1],key,span)||!store(x[2],key,old,span,span)||!store(x[6],key,inc,post,idsp){
                        return fail("exact fresh counted cell and increment/backedge")
                    }
                    row.Latch=candidate
                    for _,i:=range []int{1,2,6}{writes[typedIRRootCutLoopPoint{candidate,i}]=true}
                    for _,i:=range []int{0,3}{reads[typedIRRootCutLoopPoint{candidate,i}]=true}
                }
            }
            if row.Preheader==0||row.Latch==0||row.Preheader==row.Latch||!exactPred(row.Header,map[IRBlockID]bool{row.Preheader:true,row.Latch:true}){
                return fail("exact counted preheader and increment predecessors")
            }
        }else{return fail("unknown exact loop source class")}
        if !blockValid(row.Preheader)||!blockValid(row.Header)||!blockValid(row.Body)||!blockValid(row.Exit)||!blockValid(row.Latch)||
            row.Body==row.Exit||row.Body==row.Header||row.Exit==row.Header||row.Preheader==row.Header||row.Preheader==row.Body||row.Preheader==row.Exit||
            row.Latch==row.Body||row.Latch==row.Exit||!exactPred(row.Body,map[IRBlockID]bool{row.Header:true})||(s.kind!="unsigned_count_tuple"&&!exactPred(row.Exit,map[IRBlockID]bool{row.Header:true})){
            return fail("exact distinct loop arm and exit predecessors")
        }
        // Close the body region, excluding the selected latch. An
        // internal cycle, external predecessor or bypass of the latch
        // is not a proved bounded source loop control edge.
        region:=map[IRBlockID]bool{};visiting:=map[IRBlockID]bool{};tailPred:=map[IRBlockID]bool{};seenContinue:=map[*ast.BranchStmt]bool{}
        exitPred:=map[IRBlockID]bool{row.Header:true};seenBreak:=map[*ast.BranchStmt]bool{}
        breakBySpan:=map[IRSpan]*ast.BranchStmt{};for br:=range s.breaks{breakBySpan[p.SpanNode(br)]=br}
        var flag IRSymbolID;flagOps:=map[typedIRRootCutLoopPoint]bool{};flagPlaces:=map[IRPlaceID]bool{}
        if s.kind=="unsigned_count_tuple"&&!s.structuredContinue{var ok bool;flag,ok=slot(s.breakFlag);if !ok||flag==key||readonly[flag]||!types.Identical(s.breakFlag.Type(),types.Typ[types.Bool]){return fail("exact checked counted tuple break flag slot")};row.BreakFlagSymbol=flag}
        boolConst:=func(op IRInstr,span IRSpan,want bool)(IRValueID,bool){
            if !plain(op)||op.Op!=IRConst||op.Symbol!=0||op.Token!=token.ILLEGAL||op.Constant==nil||op.Constant.Kind()!=constant.Bool||constant.BoolVal(op.Constant)!=want||op.Span!=span||!same(op.Type,types.Typ[types.Bool])||len(op.Inputs)+len(op.Places)!=0||len(op.Results)!=1||!value(op.Results[0],types.Typ[types.Bool],span){return 0,false};return op.Results[0],true
        }
        parents:=typedIRArchiveRootCutParents(s.body)
        continueBySpan:=map[IRSpan]*ast.BranchStmt{};for br:=range s.continues{continueBySpan[p.SpanNode(br)]=br}
        continueSampleMismatch:=false
        bindingForStructuredLoop:=b
        checkedGuardedBranch:=func(id IRBlockID,br *ast.BranchStmt,assign *ast.AssignStmt)bool{
            srcBlock,ok:=parents[br].(*ast.BlockStmt);guard,gOK:=parents[srcBlock].(*ast.IfStmt)
            if !ok||!gOK||len(pred[id])!=1{return false}
            arm:=f.Blocks[id]
            if assign==nil{if len(arm.Instrs)!=0{return false}}else{
                if flag==0||len(arm.Instrs)!=2{return false}
                v,ok:=boolConst(arm.Instrs[0],p.SpanNode(assign.Rhs[0]),false)
                if !ok||uses[v]!=1||!store(arm.Instrs[1],flag,v,p.SpanNode(assign),p.SpanNode(assign.Lhs[0])){return false}
                flagOps[typedIRRootCutLoopPoint{id,1}]=true;flagPlaces[arm.Instrs[1].Places[0]]=true
            }
            from:=pred[id][0];if !blockValid(from){return false};b:=f.Blocks[from];term:=b.Term
            if term.Kind!=IRBranch||term.UseResultSlots||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]!=id||term.Targets[1]==id{return false}
            v:=term.Inputs[0];point,ok:=points[v];ty:=info.TypeOf(guard.Cond)
            if !ok||point.block!=from||point.index!=len(b.Instrs)-1||point.op.Span!=p.SpanNode(guard.Cond)||len(point.op.Results)!=1||point.op.Results[0]!=v||!value(v,ty,p.SpanNode(guard.Cond))||uses[v]!=1{return false}
            if !s.structured||assign==nil{if !typedIRArchiveRootCutLoopContinueCondition(info,guard.Cond){return false}}
            // Exact ordered constant/slot/mask expression samples. A
            // contextual conversion of a checked integer constant is
            // allowed only when its exact prior constant remains joined.
            var sample func(ast.Expr,IRValueID,int,int,int)(int,bool)
            sample=func(raw ast.Expr,id IRValueID,after,before,depth int)(int,bool){
                if depth>8||raw==nil{return -1,false};expr:=ast.Unparen(raw);sp:=p.SpanNode(expr)
                pt,ok:=points[id];if !ok||pt.block!=from||pt.index<=after||pt.index>=before||id==0||int(id)>=len(f.Values)||uses[id]!=1||len(pt.op.Results)!=1||pt.op.Results[0]!=id||!plain(pt.op)||pt.op.Type!=f.Values[id].Type{return -1,false}
                op:=pt.op;tv:=info.Types[expr];t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types){return -1,false};actual:=p.Types[t].Go
                if tv.Type==nil||actual==nil||op.Symbol!=0{return -1,false}
                if !types.Identical(actual,tv.Type){
                    if tv.Value==nil||tv.Value.Kind()!=constant.Int||!irIsUntyped(tv.Type)||!types.AssignableTo(tv.Type,actual)||op.Op!=IRConvert||op.Constant!=nil||op.Token!=token.ILLEGAL||len(op.Inputs)!=1||len(op.Places)!=0||
                        (op.Span!=sp&&op.Span!=p.SpanNode(raw))||f.Values[id].Span!=op.Span{return -1,false}
                    if _,ok:=sample(expr,op.Inputs[0],after,pt.index,depth+1);!ok{return -1,false};return pt.index,true
                }
                if !value(id,tv.Type,sp)||op.Span!=sp{return -1,false}
                if tv.Value!=nil{
                    if tv.Value.Kind()!=constant.Int||op.Op!=IRConst||op.Constant==nil||op.Constant.Kind()!=constant.Int||op.Constant.ExactString()!=tv.Value.ExactString()||op.Token!=token.ILLEGAL||len(op.Inputs)!=0||len(op.Places)!=0{return -1,false};return pt.index,true
                }
                switch x:=expr.(type){
                case *ast.Ident:
                    obj,ok:=info.Uses[x].(*types.Var);if !ok{return -1,false};sym,ok:=slot(obj);if !ok{return -1,false}
                    got,ok:=load(op,sym,sp,sp);return pt.index,ok&&got==id
                case *ast.BinaryExpr:
                    if (x.Op!=token.EQL&&x.Op!=token.NEQ&&x.Op!=token.AND)||op.Op!=IRBinary||op.Token!=x.Op||op.Constant!=nil||len(op.Inputs)!=2||len(op.Places)!=0{return -1,false}
                    first,ok:=sample(x.X,op.Inputs[0],after,pt.index,depth+1);if !ok{return -1,false}
                    if _,ok:=sample(x.Y,op.Inputs[1],first,pt.index,depth+1);!ok{return -1,false};return pt.index,true
                }
                return -1,false
            }
            if s.structured&&assign!=nil{
                proof,e:=typedIRNewRootBooleanProof(p,bindingForStructuredLoop,f,info,points,nil)
                if e!=nil{continueSampleMismatch=true;return false}
                ext,ok:=proof.expression(guard.Cond,v,1,0)
                if !ok||ext.last.block!=from||ext.last.index!=len(b.Instrs)-1{continueSampleMismatch=true;return false}
            }else if _,ok:=sample(guard.Cond,v,-1,len(b.Instrs),0);!ok{continueSampleMismatch=true;return false}
            no:=term.Targets[1];if !blockValid(no)||!exactPred(no,map[IRBlockID]bool{from:true}){return false}
            falseBlock:=f.Blocks[no];if len(falseBlock.Instrs)!=0||falseBlock.Term.Kind!=IRJump||falseBlock.Term.UseResultSlots||falseBlock.Term.Span!=p.SpanNode(guard)||len(falseBlock.Term.Inputs)!=0||len(falseBlock.Term.Targets)!=1{return false}
            join:=falseBlock.Term.Targets[0];if !blockValid(join)||join==id||join==no||!exactPred(join,map[IRBlockID]bool{no:true}){return false}
            var next ast.Stmt
            for i,stmt:=range s.body.List{if stmt==guard&&i+1<len(s.body.List){next=s.body.List[i+1]}}
            if next==nil{return false};first:=f.Blocks[join].Term.Span
            if len(f.Blocks[join].Instrs)>0{first=f.Blocks[join].Instrs[0].Span}
            return in(first,p.SpanNode(next))
        }
        var walk func(IRBlockID)bool
        walk=func(id IRBlockID)bool{
            if !blockValid(id)||id==row.Preheader||id==row.Header||id==row.Exit||id==row.Latch||visiting[id]{return false}
            if region[id]{return true};visiting[id]=true
            block:=f.Blocks[id];term:=block.Term
            for i,op:=range block.Instrs{
                if !in(op.Span,extent)&&!(id==row.Body&&s.kind=="slice_pair"&&i<4&&op.Span==span){return false}
            }
            if term.UseResultSlots||(!in(term.Span,extent)&&term.Span!=span){return false}
            switch term.Kind{
            case IRReturn:if len(term.Targets)!=0||term.Span==span{return false}
            case IRJump:
                if len(term.Inputs)!=0||len(term.Targets)!=1{return false};to:=term.Targets[0]
                if to==row.Latch{
                    if term.Span==span{
                        if row.NaturalTail!=0{return false};row.NaturalTail=id
                    }else if br:=continueBySpan[term.Span];br!=nil&&!seenContinue[br]&&(s.structuredContinue||checkedGuardedBranch(id,br,nil)){
                        seenContinue[br]=true;row.ContinueBlocks=append(row.ContinueBlocks,id)
                    }else{return false}
                    tailPred[id]=true
                }else if to==row.Exit&&s.kind=="unsigned_count_tuple"{
                    br:=breakBySpan[term.Span];if br==nil||seenBreak[br]||!checkedGuardedBranch(id,br,s.breaks[br]){return false}
                    seenBreak[br]=true;row.BreakBlocks=append(row.BreakBlocks,id);exitPred[id]=true
                }else{
                    if term.Span==span||continueBySpan[term.Span]!=nil||breakBySpan[term.Span]!=nil||!walk(to){return false}
                }
            case IRBranch:
                if term.Span==span||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||!walk(term.Targets[0])||!walk(term.Targets[1]){return false}
            default:return false
            }
            delete(visiting,id);region[id]=true;return true
        }
        if !walk(row.Body)||row.NaturalTail==0&&!s.structuredContinue||len(seenContinue)!=len(s.continues)||len(seenBreak)!=len(s.breaks){
            if continueSampleMismatch{return fail("exact continue guard checked scalar token/operand sample")}
            return fail("exact source continue and natural loop tail/closed region")
        }
        for id:=range region{for _,from:=range pred[id]{if id==row.Body&&from==row.Header{continue};if !region[from]{return fail("unproved external loop body predecessor")}}}
        if s.kind=="slice_pair"{tailPred[row.Preheader]=true}
        if !exactPred(row.Latch,tailPred){return fail("exact loop latch/backedge predecessor roster")}
        if s.structuredContinue{
            if s.kind!="unsigned_count_tuple"||len(row.ContinueBlocks)==0||len(row.BreakBlocks)!=0||row.BreakFlagSymbol!=0||!exactPred(row.Exit,exitPred){return fail("exact structured terminal-or-open continue loop exit and latch roster")}
        }else if s.kind=="unsigned_count_tuple"{
            if !exactPred(row.Exit,exitPred)||len(row.BreakBlocks)!=1||s.breakInit==nil||s.breakGuard==nil||s.breakNext==nil&&(!s.structured||s.breakParentGuard==nil){return fail("exact counted tuple guarded break exit roster")}
            // Authenticate the unique original true flag initialization
            // before the actual preheader and the exact post-loop flag
            // sample/terminal true arm. No inferred fast-path state.
            var initialized typedIRRootCutLoopPoint;initFound:=false
            for _,b:=range f.Blocks[1:]{for i,op:=range b.Instrs{if op.Op==IRDeclare&&op.Symbol==flag{
                if initFound||i==0||i+1>=len(b.Instrs)||!declare(op,flag,p.SpanNode(s.breakInit)){return fail("exact checked break flag declaration")}
                v,ok:=boolConst(b.Instrs[i-1],p.SpanNode(s.breakInit.Rhs[0]),true)
                st:=b.Instrs[i+1]
                if !ok||uses[v]!=1||!store(st,flag,v,p.SpanNode(s.breakInit),p.SpanNode(s.breakInit.Lhs[0])){return fail("exact checked break flag true store")}
                initialized=typedIRRootCutLoopPoint{b.ID,i+1};initFound=true;flagOps[typedIRRootCutLoopPoint{b.ID,i}]=true;flagOps[initialized]=true;flagPlaces[st.Places[0]]=true
            }}}
            if !initFound||!typedIRRootObservationProducerDominates(f,typedIRArchiveRootCutProducer{block:initialized.block,index:initialized.index,op:f.Blocks[initialized.block].Instrs[initialized.index]},row.Preheader,len(f.Blocks[row.Preheader].Instrs)-2){return fail("exact checked break flag initial store before counted preheader")}
            exit:=f.Blocks[row.Exit];gt:=exit.Term
            if len(exit.Instrs)!=1||gt.Kind!=IRBranch||gt.UseResultSlots||gt.Span!=p.SpanNode(s.breakGuard)||len(gt.Inputs)!=1||len(gt.Targets)!=2{return fail("exact counted tuple post-loop flag branch")}
            v,ok:=load(exit.Instrs[0],flag,p.SpanNode(s.breakGuard.Cond),p.SpanNode(s.breakGuard.Cond))
            if !ok||uses[v]!=1||gt.Inputs[0]!=v{return fail("exact original counted tuple exit flag sample")}
            flagOps[typedIRRootCutLoopPoint{row.Exit,0}]=true;flagPlaces[exit.Instrs[0].Places[0]]=true
            yes,no:=gt.Targets[0],gt.Targets[1]
            if !blockValid(yes)||!blockValid(no)||yes==no||!exactPred(yes,map[IRBlockID]bool{row.Exit:true})||!exactPred(no,map[IRBlockID]bool{row.Exit:true}){return fail("exact counted tuple flag exit arms")}
            yt,nt:=f.Blocks[yes].Term,f.Blocks[no].Term
            if yt.Kind!=IRReturn||yt.UseResultSlots||len(yt.Inputs)!=3||len(yt.Targets)!=0||yt.Span!=p.SpanNode(s.breakGuard.Body.List[0])||
                len(f.Blocks[no].Instrs)!=0||nt.Kind!=IRJump||nt.UseResultSlots||nt.Span!=p.SpanNode(s.breakGuard)||len(nt.Inputs)!=0||len(nt.Targets)!=1{return fail("exact counted tuple flag terminal true arm and false continuation")}
            join:=nt.Targets[0];if !blockValid(join)||join==yes||join==no||!exactPred(join,map[IRBlockID]bool{no:true}){return fail("exact counted tuple false continuation join")}
            next:=f.Blocks[join].Term.Span;if len(f.Blocks[join].Instrs)!=0{next=f.Blocks[join].Instrs[0].Span}
            if s.breakNext!=nil{if !in(next,p.SpanNode(s.breakNext)){return fail("exact counted tuple false lexical continuation")}}else{
                jt:=f.Blocks[join].Term
                if !s.structured||s.breakParentGuard==nil||len(f.Blocks[join].Instrs)!=0||jt.Kind!=IRJump||jt.UseResultSlots||jt.Span!=p.SpanNode(s.breakParentGuard)||len(jt.Inputs)!=0||len(jt.Targets)!=1{return fail("exact checked enclosing nonterminal counted tuple continuation jump")}
            }
            for _,b:=range f.Blocks[1:]{for i,op:=range b.Instrs{touch:=op.Symbol==flag;for _,id:=range op.Places{if id==0||int(id)>=len(f.Places){return fail("actual break flag place")};touch=touch||f.Places[id].Symbol==flag};if touch&&!flagOps[typedIRRootCutLoopPoint{b.ID,i}]{return fail("complete exact break flag storage/use census")}}}
            for _,pl:=range f.Places[1:]{if pl.Symbol==flag&&!flagPlaces[pl.ID]{return fail("complete exact break flag place census")}}
        }
        // Inverse whole-slot write census and source-specific samples
        // prohibit substituted current index/value stores or stale loads.
        seenRead:=map[IRSpan]bool{}
        for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
            pos:=typedIRRootCutLoopPoint{block.ID,i}
            targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return nil,e}
            for _,target:=range targets{
                if slots[target.Symbol]&&!writes[pos]{return fail("unexpected loop induction or current range destination write")}
                if readonly[target.Symbol]&&(region[block.ID]||block.ID==row.Header||block.ID==row.Latch){return fail("unexpected loop sampled descriptor or bound write")}
            }
            for _,place:=range op.Places{
                if place==0||int(place)>=len(f.Places){return fail("actual loop place")}
                pl:=f.Places[place];if (!slots[pl.Symbol]&&!readonly[pl.Symbol])||writes[pos]||reads[pos]{continue}
                if readonly[pl.Symbol]&&!region[block.ID]{continue}
                if !region[block.ID]||sourceReads[op.Span]!=pl.Symbol||seenRead[op.Span]{return fail("exact checked loop source induction/value sample")}
                if _,ok:=load(op,pl.Symbol,op.Span,op.Span);!ok{return fail("exact canonical loop source load")}
                seenRead[op.Span]=true
            }
        }}
        if len(seenRead)!=len(sourceReads){return fail("complete checked loop induction/value load roster")}
        if e:=budget.spendReceipt(16+len(row.ContinueBlocks),row.Kind);e!=nil{return nil,e}
        out.rows=append(out.rows,row);out.bySource[s.stmt]=row
    }
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if (op.Op==IRRangeInit||op.Op==IRRangeNext)&&!out.rangeOps[typedIRRootCutLoopPoint{block.ID,i}]{return fail("complete checked physical iterator operation roster")}
        if op.Op==IRRangeFuncCall{return fail("no range function authority")}
    }}
    return out,nil
}
