package compiler

import (
    "fmt"
    "go/types"
    "path/filepath"
    "reflect"
    "strings"
    "unicode/utf8"
)

// Preserve the independently qualified embedded go_memory.rs. Only the
// actual ordinary explicit-heap integer append contacts may demand this
// derived asset. Only the exact raw predecessor may additionally avoid
// a growth source projection. The spare-capacity path remains unchanged.
const typedIRFreshGrowthOldMethod = `    pub fn append_values(
        mut self,
        values: Vec<T>,
        grow: impl FnOnce(usize, usize) -> usize,
    ) -> Self {
        if values.is_empty() {
            return self;
        }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        let _ = go_int(new_len);
        if new_len > self.cap {
            let cap = grow(self.cap, new_len);
            assert!(cap >= new_len, "invalid Go capacity policy");
            let next = Self::make(go_int(new_len), go_int(cap));
            for i in 0..self.len {
                next.backing_element(i).store(self.backing_element(i).load());
            }
            for (i, value) in values.into_iter().enumerate() {
                next.backing_element(self.len + i).store(value);
            }
            return next;
        }
        for (i, value) in values.into_iter().enumerate() {
            self.backing_element(self.len + i).store(value);
        }
        self.len = new_len;
        self
    }

`
const typedIRFreshGrowthNewMethod = `    pub fn append_values_fresh_root(
        mut self,
        values: Vec<T>,
        grow: impl FnOnce(usize, usize) -> usize,
    ) -> Self {
        if values.is_empty() {
            return self;
        }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        let _ = go_int(new_len);
        if new_len > self.cap {
            let cap = grow(self.cap, new_len);
            assert!(cap >= new_len, "invalid Go capacity policy");
            // Same checked fresh root and default backing, with its concrete
            // private Vec owner retained only for value stores during growth.
            let signed_len = go_int(new_len);
            let signed_cap = go_int(cap);
            let next_len = nonnegative(signed_len, "invalid slice length");
            let next_cap = nonnegative(signed_cap, "invalid slice capacity");
            assert!(next_len <= next_cap, "slice length exceeds capacity");
            let defaults: Vec<T> = (0..next_cap).map(|_| T::default()).collect();
            let backing = Rc::new(VecBacking { slot: Place::new(defaults) });
            let next = Self {
                backing: Some(backing.clone()),
                offset: 0,
                len: next_len,
                cap: next_cap,
            };
            for i in 0..self.len {
                let mut value = Some(self.backing_element(i).load());
                backing.slot.location.write(&mut |slots| {
                    slots[i] = value.take().expect("location write called twice");
                });
            }
            for (i, value) in values.into_iter().enumerate() {
                let dst = self.len + i;
                let mut value = Some(value);
                backing.slot.location.write(&mut |slots| {
                    slots[dst] = value.take().expect("location write called twice");
                });
            }
            return next;
        }
        for (i, value) in values.into_iter().enumerate() {
            self.backing_element(self.len + i).store(value);
        }
        self.len = new_len;
        self
    }

`
const typedIRFreshGrowthMake = `    pub fn make(len: i64, cap: i64) -> Self {
        let len = nonnegative(len, "invalid slice length");
        let cap = nonnegative(cap, "invalid slice capacity");
        assert!(len <= cap, "slice length exceeds capacity");
        let values: Vec<T> = (0..cap).map(|_| T::default()).collect();
        Self {
            backing: Some(Rc::new(VecBacking { slot: Place::new(values) })),
            offset: 0,
            len,
            cap,
        }
    }
`
const typedIRFreshGrowthStore = `    pub fn store(&self, value: T) {
        let mut value = Some(value);
        self.location.write(&mut |slot| {
            *slot = value.take().expect("location write called twice");
        });
    }
`
const typedIRFreshGrowthRootWrite = `    fn write(&self, f: &mut dyn FnMut(&mut T)) {
        f(&mut self.0.borrow_mut());
    }
`
const typedIRFreshGrowthElement = `    fn element(&self, index: usize) -> Place<T> {
        self.slot.element(index, |v, i| &v[i], |v, i| &mut v[i])
    }
`
const typedIRFreshGrowthAnchor = "    pub fn append_slice(self, tail: &Self, grow: impl FnOnce(usize, usize) -> usize) -> Self {\n"
const typedIRFreshGrowthOldToken = ".append_values("
const typedIRFreshGrowthContactName = "append_values_fresh_root"
const typedIRFreshGrowthNewToken = "."+typedIRFreshGrowthContactName+"("
const typedIRFreshGrowthHeapClassesSHA = "33796b53944ee595a2fc19067ef353ffe566b7d3a7e2447b1b8c96166066066d"
const typedIRFreshGrowthRawDestinationRuntimeSHA = "495d1f2172a3cadde09df98cbc3c8a96ce2009dffa03e4ee240f02f04c53fcbf"
const typedIRFreshGrowthRawRuntimeSHA = "757eab2810bb7e7c35255c20c39d55c1d013574c4c99a965a5479ff693344d8b"

func typedIRFreshGrowthRuntime(before string) (string,bool) {
    base:=typedIRManualDigest([]byte(before))
    known:=false
    // All these predecessor and successor digests already have independent
    // checked memory-owner provenance. Do not acquire a new variant by
    // recognizing an anchor in previously unauthenticated memory bytes.
    for old,next:=range typedIRProjectedArrayRuntimeAssets{if base==old||base==next{known=true;break}}
    if !known||typedIRManualDigest([]byte(typedIRFreshGrowthOldMethod))!="4a0fadebf972bba12599c073437ee73518d046769e06b7c60184f1fbe9bb09ca"||
       typedIRManualDigest([]byte(typedIRFreshGrowthNewMethod))!="8f14fe254a22671c46691bfe56274895a97587d96e5365aae2ac1505ae95826e"{return "",false}
    for _,anchor:=range []string{typedIRFreshGrowthOldMethod,typedIRFreshGrowthAnchor,typedIRFreshGrowthOldMethod+typedIRFreshGrowthAnchor,typedIRFreshGrowthMake,typedIRFreshGrowthStore,typedIRFreshGrowthRootWrite,typedIRFreshGrowthElement}{
        if strings.Count(before,anchor)!=1{return "",false}
    }
    if strings.Contains(before,"append_values_fresh_root"){return "",false}
    after:=strings.Replace(before,typedIRFreshGrowthAnchor,typedIRFreshGrowthNewMethod+typedIRFreshGrowthAnchor,1)
    if strings.Count(after,typedIRFreshGrowthNewMethod)!=1||strings.Count(after,typedIRFreshGrowthOldMethod)!=1||
       strings.Replace(after,typedIRFreshGrowthNewMethod,"",1)!=before{return "",false}
    if base==typedIRImmediateSliceReadBaseSHA {
        if typedIRManualDigest([]byte(after))!=typedIRFreshGrowthRawDestinationRuntimeSHA{return "",false}
        return typedIRFreshGrowthSourceReadRuntime(after)
    }
    // No other historical predecessor acquires this new source-read asset.
    return after,true
}

type typedIRFreshGrowthRow struct {
    e irRustEmitter
    instruction IRInstr
    start int
    old, new string
}
type typedIRFreshGrowthBody struct{
    path string
    start int
    raw, inverse string
}
type typedIRFreshGrowthPlan struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    rows map[*IRFunction][]typedIRFreshGrowthRow
    bodies map[*IRFunction]typedIRFreshGrowthBody
    finished bool
}

func typedIRFreshGrowthOrdinaryProfile(e irRustEmitter)bool{
    p,q:=e.p,e.interfaces
    if p==nil||p.Compiler==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.familyBindings.Graph.expanded!=len(q.familyBindings.Graph.instances)||q.stock==nil||q.stock.bindings!=q.familyBindings||!q.stock.matches(p,q)||p.Entry==0||p.IntBits!=64||p.GoSizes==nil||
       p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
       len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.pureSDKDiagnostic!=nil||!p.constantEarlyReturnExplicitAppend||p.exampleCapture!=nil||p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
       p.manualPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||
       p.externalPlan!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||p.dependencyCapsuleProgram!=nil||p.dependencyCapsuleInput!=nil||p.capsuleProgress!=nil||p.localSourceDisposition!=nil||p.selectedSourceModules!=nil||p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||p.manualLocalResourceSource!=nil||p.manualManifestPath!=""||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||len(p.manualInitializerOwners)!=0||p.manualUnsafeRegions!=nil||p.Compiler.selectedLibrary!=nil||
       p.selectedSourceDispositions!=nil||p.selectedSourceUse!=nil||p.privateInitializerPartition!=nil||
       p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||
       e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.privateAppend!=nil||e.privateAppendPhases!=nil||e.ordinaryResource!=nil||
       e.sharedPointers!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||e.complexScalars||e.recursiveSlices!=nil||e.recursiveCallables!=nil||
       e.recoverPlan!=nil||e.fmtRecovery!=nil||e.negativeShift!=nil||e.byteRegion!=nil||e.byteSkip!=nil||e.byteCapture!=nil||
       e.readableLocals||p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||p.readableModulePlan!=nil||
       e.focusedLocalFragment!=nil||e.focusedMethodBinarySearch!=nil||e.focusedEndianAppend!=nil||e.focusedEndianRead!=nil||
       e.focusedScalarStock!=nil||e.focusedFunctionClosure!=nil||e.focusedClosureNilPredicate!=nil||e.focusedRootCutFragment!=nil{return false}
    c:=p.Compiler
    return c.heapProfileName==heapMode&&filepath.IsAbs(c.heapGoRoot)&&c.heapGoRoot==p.StockProfile.GoRoot&&
        typedIRManualDigest([]byte(c.heapClasses))==typedIRFreshGrowthHeapClassesSHA
}

func newTypedIRFreshGrowthPlan(e irRustEmitter)*typedIRFreshGrowthPlan{
    if !typedIRFreshGrowthOrdinaryProfile(e){return nil}
    if _,ok:=typedIRFreshGrowthRuntime(genericMemoryRuntime);!ok{return nil}
    if verifyTypedIR(e.p)!=nil||e.p.checkSourceSnapshot()!=nil{return nil}
    return &typedIRFreshGrowthPlan{program:e.p,planner:e.interfaces,rows:map[*IRFunction][]typedIRFreshGrowthRow{},bodies:map[*IRFunction]typedIRFreshGrowthBody{}}
}

func typedIRFreshGrowthOldRow(e irRustEmitter,i IRInstr)(string,bool){
    if !typedIRFreshGrowthOrdinaryProfile(e)||i.Op!=IRAppend||i.Spread||i.Ellipsis||
       len(i.Inputs)<2||len(i.Results)!=1||!typedIRNoGrowthIRBuiltin(e.p,i,"append")||
       !reflect.DeepEqual(i,IRInstr{Op:IRAppend,Type:i.Type,Symbol:i.Symbol,Span:i.Span,Inputs:i.Inputs,Results:i.Results}){return "",false}
    p,f:=e.p,e.fn
    if f==nil||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||f.ManualAdapter!=0||f.localResource!=nil||
       f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Source==nil||
       i.Span.File!=f.File||i.Span.Start<0||i.Span.End<=i.Span.Start||i.Span.End>len(p.Files[f.File].Source)||
       e.block==0||int(e.block)>=len(f.Blocks)||f.Blocks[e.block].ID!=e.block||
       e.instructionIndex<0||e.instructionIndex>=len(f.Blocks[e.block].Instrs)||
       !reflect.DeepEqual(i,f.Blocks[e.block].Instrs[e.instructionIndex]){return "",false}
    count:=0;for _,x:=range p.Functions{if x==f{count++}}
    if count!=1{return "",false}
    x,ok:=e.memoryShape(i.Type);if !ok||x.Kind!=IRTypeSlice||x.Elem==0||int(x.Elem)>=len(p.Types){return "",false}
    el:=p.Types[x.Elem]
    if el.ID!=x.Elem||el.Kind!=IRTypeBasic||el.Basic!=types.Int||el.Go==nil||!types.Identical(el.Go,types.Typ[types.Int])||
       p.GoSizes.Sizeof(el.Go)!=8{return "",false}
    layout,ok:=concreteGoMemoryLayout(el.Go,types.SizesFor("gc","amd64"));if !ok||layout.Width!=8||layout.Scan{return "",false}
    dst,ok:=e.memoryValueType(i.Results[0]);if !ok||dst!=i.Type{return "",false}
    base,ok:=e.memoryValueType(i.Inputs[0]);if !ok{return "",false}
    bs,ok:=e.memoryShape(base);if !ok||bs.Kind!=IRTypeSlice||bs.Elem!=x.Elem{return "",false}
    for _,id:=range i.Inputs[1:]{ty,ok:=e.memoryValueType(id);if !ok||ty!=x.Elem{return "",false}}
    expr,handled,err:=e.memoryAppend(i);if err!=nil||!handled||
       strings.Count(expr,typedIRFreshGrowthOldToken)!=1||strings.Contains(expr,typedIRFreshGrowthNewToken)||
       !strings.Contains(expr,"|old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, 8, false, &["+p.Compiler.heapClasses+"])"){return "",false}
    return e.value(i.Results[0])+" = "+expr+";\n\n",true
}

func(s *typedIRFreshGrowthPlan) row(e irRustEmitter,i IRInstr,start int,old string,blocked bool)(string,error){
    if s==nil||blocked||i.Op!=IRAppend{return old,nil}
    if s.finished||s.program!=e.p||s.planner!=e.interfaces||e.freshGrowth!=s||start<0{return "",fmt.Errorf("different fresh growth emission owner")}
    expected,ok:=typedIRFreshGrowthOldRow(e,i);if !ok||old!=expected{return old,nil}
    for _,r:=range s.rows[e.fn]{if r.e.block==e.block&&r.e.instructionIndex==e.instructionIndex{return "",fmt.Errorf("duplicate fresh growth physical instruction")}}
    next:=strings.Replace(old,typedIRFreshGrowthOldToken,typedIRFreshGrowthNewToken,1)
    if strings.Count(next,typedIRFreshGrowthNewToken)!=1||strings.Replace(next,typedIRFreshGrowthNewToken,typedIRFreshGrowthOldToken,1)!=old{return "",fmt.Errorf("different fresh growth row inverse")}
    // Copy the only nonnil variable-length fields in the exact accepted row,
    // so a subsequent mutation cannot silently replace the proof contact.
    i.Inputs=append([]IRValueID(nil),i.Inputs...);i.Results=append([]IRValueID(nil),i.Results...)
    s.rows[e.fn]=append(s.rows[e.fn],typedIRFreshGrowthRow{e:e,instruction:i,start:start,old:old,new:next})
    return next,nil
}

// Locate the reserved generated method identifier only in executable Rust
// token text. Literal and comment bytes are never emitted-method authority.
// A standalone use (including noncanonical associated/raw-identifier forms)
// outside a recorded exact append row must still fail the transaction.
func typedIRFreshGrowthContacts(raw string)([]int,error){
    if !strings.Contains(raw,typedIRFreshGrowthContactName){return nil,nil}
    code,err:=typedIRRustCodeOnlyEmitted(raw);if err!=nil{return nil,err}
    var contacts []int
    for at:=0;at<len(code);{
        n:=strings.Index(code[at:],typedIRFreshGrowthContactName);if n<0{break}
        start:=at+n;at=start+len(typedIRFreshGrowthContactName)
        if !typedIRRustTokenStart(code,start){continue}
        if at<len(code){next,_:=utf8.DecodeRuneInString(code[at:]);if typedIRRustIdentifierContinue(next){continue}}
        contacts=append(contacts,start)
    }
    return contacts,nil
}

// The recorded row is already the exact physical renderer inverse; this
// offset is the identifier within that one canonical method-call spelling.
func typedIRFreshGrowthOwnedContact(row string)(int,bool){
    if strings.Count(row,typedIRFreshGrowthNewToken)!=1{return 0,false}
    return strings.Index(row,typedIRFreshGrowthNewToken)+1,true
}

func typedIRFreshGrowthBodyInverse(rows []typedIRFreshGrowthRow,raw string)(string,bool){
    contacts,err:=typedIRFreshGrowthContacts(raw)
    if err!=nil||len(rows)==0||len(contacts)!=len(rows){return "",false}
    last:=0
    for j,r:=range rows{
        expected,ok:=typedIRFreshGrowthOldRow(r.e,r.instruction)
        at,hasContact:=typedIRFreshGrowthOwnedContact(r.new)
        if !ok||!hasContact||expected!=r.old||r.start<last||r.start+len(r.new)>len(raw)||raw[r.start:r.start+len(r.new)]!=r.new||
           contacts[j]!=r.start+at||strings.Replace(r.new,typedIRFreshGrowthNewToken,typedIRFreshGrowthOldToken,1)!=r.old{return "",false}
        last=r.start+len(r.new)
    }
    inverse:=raw
    for j:=len(rows)-1;j>=0;j--{r:=rows[j];inverse=inverse[:r.start]+r.old+inverse[r.start+len(r.new):]}
    rebuilt:=inverse;delta:=0
    for _,r:=range rows{at:=r.start-delta;if at<0||at+len(r.old)>len(inverse)||inverse[at:at+len(r.old)]!=r.old{return "",false};rebuilt=rebuilt[:r.start]+r.new+rebuilt[r.start+len(r.old):];delta+=len(r.new)-len(r.old)}
    return inverse,rebuilt==raw
}

func(s *typedIRFreshGrowthPlan) recordBody(f *IRFunction,path string,start int,raw string)error{
    if s==nil{return nil}
    rows:=s.rows[f]
    if len(rows)==0{
        contacts,err:=typedIRFreshGrowthContacts(raw)
        if err!=nil||len(contacts)!=0{return fmt.Errorf("unowned fresh growth method contact")}
        return nil
    }
    if s.finished||start<0||path==""{return fmt.Errorf("different fresh growth final body")}
    if _,ok:=s.bodies[f];ok{return fmt.Errorf("duplicate fresh growth body")}
    inv,ok:=typedIRFreshGrowthBodyInverse(rows,raw);if !ok{return fmt.Errorf("different final fresh growth body inverse")}
    s.bodies[f]=typedIRFreshGrowthBody{path:path,start:start,raw:raw,inverse:inv}
    return nil
}

func(s *typedIRFreshGrowthPlan) finish(e irRustEmitter,out map[string][]byte)error{
    if s==nil{return nil}
    if s.finished||e.freshGrowth!=s||s.program!=e.p||s.planner!=e.interfaces||!typedIRFreshGrowthOrdinaryProfile(e){return fmt.Errorf("different fresh growth runtime transaction")}
    // Join every executable contact to its exact source-body and recorded
    // instruction position in the final file, not to an aggregate count.
    expected:=map[string]map[int]bool{}
    for f,rows:=range s.rows{
        b,ok:=s.bodies[f];actual:=string(out[b.path])
        if !ok||b.start<0||b.start+len(b.raw)>len(actual)||actual[b.start:b.start+len(b.raw)]!=b.raw{return fmt.Errorf("different actual fresh growth final body placement")}
        inv,ok:=typedIRFreshGrowthBodyInverse(rows,b.raw);if !ok||inv!=b.inverse{return fmt.Errorf("changed fresh growth body inverse")}
        if expected[b.path]==nil{expected[b.path]=map[int]bool{}}
        for _,r:=range rows{
            at,ok:=typedIRFreshGrowthOwnedContact(r.new)
            pos:=b.start+r.start+at
            if !ok||expected[b.path][pos]{return fmt.Errorf("different complete actual fresh growth contacts or source")}
            expected[b.path][pos]=true
        }
    }
    for path,body:=range out{
        if path=="src/go_memory.rs"||!strings.HasSuffix(path,".rs"){continue}
        contacts,err:=typedIRFreshGrowthContacts(string(body));want:=expected[path]
        if err!=nil||len(contacts)!=len(want){return fmt.Errorf("unowned final fresh growth method")}
        for _,at:=range contacts{if !want[at]{return fmt.Errorf("unowned final fresh growth method")}}
        delete(expected,path)
    }
    if len(expected)!=0||len(s.bodies)!=len(s.rows){return fmt.Errorf("different complete actual fresh growth contacts or source")}
    if len(s.rows)==0{s.finished=true;return nil}
    if verifyTypedIR(e.p)!=nil||e.p.checkSourceSnapshot()!=nil{return fmt.Errorf("different complete actual fresh growth contacts or source")}
    before,ok:=out["src/go_memory.rs"];if !ok{return fmt.Errorf("missing fresh growth memory predecessor")}
    next,ok:=typedIRFreshGrowthRuntime(string(before));if !ok{return fmt.Errorf("unproved fresh growth runtime predecessor")}
    out["src/go_memory.rs"]=[]byte(next);s.finished=true
    return nil
}
