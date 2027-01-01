package compiler

import (
 "fmt"
 "go/types"
 "reflect"
 "sort"
 "strings"
)

// A late ordinary memory-representation derivation. The protected raw
// asset and all previously selected read/range/field/Store derivations
// remain byte-for-byte unchanged. No emitted Go instruction is replaced,
// no alias/address/borrow or startup proof is acquired here.
const typedIRIdentityPathOldBlockSHA="dd691cd3f46bf93bd8317066659d68b3d5c825d23724fdf7c2d30dab3724f0be"
const typedIRIdentityPathReplacementSHA="90f156dd037d6999fd9d52c3ebe95d0310ef43418ce809938ae2e7af5b4adc53"
const typedIRIdentityPathReplacement=`// Private experimental identity path representation. One checked projection
// stays inline; longer paths are immutable and structurally compared.
#[derive(Clone)]
enum IdentityPath {
    Empty,
    Field(u32),
    Index(usize),
    Window(usize, usize),
    Shared(Rc<[Step]>),
}

impl IdentityPath {
    fn one(step: Step) -> Self {
        match step {
            Step::Field(n) => Self::Field(n),
            Step::Index(n) => Self::Index(n),
            Step::Window(start, len) => Self::Window(start, len),
        }
    }

    // The callback is only a private path operation, not generated Go code.
    // Single-step sequences borrow a temporary scalar Step for this call.
    fn with_steps<R>(&self, f: impl FnOnce(&[Step]) -> R) -> R {
        match self {
            Self::Empty => f(&[]),
            Self::Field(n) => f(std::slice::from_ref(&Step::Field(*n))),
            Self::Index(n) => f(std::slice::from_ref(&Step::Index(*n))),
            Self::Window(start, len) => f(std::slice::from_ref(&Step::Window(*start, *len))),
            Self::Shared(steps) => f(steps.as_ref()),
        }
    }

    fn child(&self, step: Step) -> Self {
        self.with_steps(|steps| {
            let merged = match (steps.last(), &step) {
                (Some(Step::Window(start, _)), Step::Index(offset)) => {
                    Some(Step::Index(start.checked_add(*offset).expect("array window offset overflow")))
                }
                (Some(Step::Window(start, _)), Step::Window(offset, len)) => {
                    Some(Step::Window(start.checked_add(*offset).expect("array window offset overflow"), *len))
                }
                _ => None,
            };
            if steps.is_empty() {
                return Self::one(step);
            }
            if let Some(merged) = merged {
                if steps.len() == 1 {
                    return Self::one(merged);
                }
                match steps {
                    [first, _] => return Self::Shared(Rc::new([first.clone(), merged])),
                    [first, second, _] => return Self::Shared(Rc::new([first.clone(), second.clone(), merged])),
                    _ => {}
                }
                let mut copy = steps.to_vec();
                *copy.last_mut().expect("nonempty identity path") = merged;
                return Self::Shared(Rc::from(copy));
            }
            match steps {
                [first] => return Self::Shared(Rc::new([first.clone(), step])),
                [first, second] => return Self::Shared(Rc::new([first.clone(), second.clone(), step])),
                _ => {}
            }
            let mut copy = Vec::with_capacity(steps.len().checked_add(1).expect("identity path length overflow"));
            copy.extend_from_slice(steps);
            copy.push(step);
            Self::Shared(Rc::from(copy))
        })
    }

    fn same(&self, other: &Self) -> bool {
        self.with_steps(|a| other.with_steps(|b| a == b))
    }
}

impl std::hash::Hash for IdentityPath {
    fn hash<H: std::hash::Hasher>(&self, state: &mut H) {
        self.with_steps(|steps| std::hash::Hash::hash(steps, state));
    }
}

#[derive(Clone)]
struct Identity {
    root: Rc<()>,
    steps: IdentityPath,
}

impl Identity {
    fn root() -> Self {
        Self {
            root: Rc::new(()),
            steps: IdentityPath::Empty,
        }
    }

    fn child(&self, step: Step) -> Self {
        Self {
            root: self.root.clone(),
            steps: self.steps.child(step),
        }
    }

    fn same(&self, other: &Self) -> bool {
        Rc::ptr_eq(&self.root, &other.root) && self.steps.same(&other.steps)
    }
}

`

// Exact protected predecessor combinations after existing runtime finish
// stages. Each expected digest is the uniquely replaced complete asset,
// not an input derived from the candidate output.
var typedIRIdentityPathAssets=map[string]string{
 "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523":"bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10", // raw
 "375ad39fc1059fea7076ba17b669177f4b64c0b7c032e718cf86a11d00eb098f":"f8cdf706e357c4c7e479efce25f8cef9f4e924b2d7b37b91f68c7ccf20c7f412", // direct
 "0d8042aa61cf2f64632301854bef36851dc1b5e7db12ef0bfec7a55bfe1bea11":"fcb22c87a493829916f4241f464eb45bd0a684b3cf9391304dc318cca93ce284", // range
 "2c712e64a4d58f2cd38e69ba3466bb80bd92bde65593bb0acc88c805d4afb681":"3f0cf5d61a1cf2ee8b60d94674806ab97fab1d5689dfeb922d7262eac7922435", // raw+field
 "cfd74297e7117220c3ee2141bf98e6a69381eacae9b98de3b983c8bef6a35322":"6556bee3159e11eb4d216da14e84f9a6618ecead7de70b70aaae17683f0af7c1", // direct+field
 "622c967312b0c9bcce006f24d877206c59720cee508aa8e73e33664cbe2d0e55":"a4ed1aca1a01e08031244ea334f0d05329748c2f895534481fb5d3bac9a1d163", // range+field
 "42366c0c59579eb94971b14eff0b958c1e9bf41855b99c782b0562e39e81a2e3":"93fe7dd13ecb9bc96624eda27d5ddb5eb9b77ee86498b363c62e838a39a4a816", // raw+store
 "c169614665a3780234fa337e1d16b24c201943ba8da8ee5c71b2435a83c21356":"ec5d4d2b85debcf7c0ce431347ae79d8109591e04e11a1252649a1995c9f0cba", // direct+store
 "7b91923bc8ccff9a3728f854e03c2b2b80406c84f8623b93048eee6a52b2883e":"b8f08bdd6c5ccf9cc3e883fb491df4485ee69802c06d3d62727110e195a1e15f", // range+store
 "be1c7c2bc49d8604a409d366ad358df943175a12e508c5b3d1267818fe80b456":"54bc73c1c02882710bd988c19d6028355685b5bb4af3e7dbeeb7c95145a848e6", // raw+field+store
 "209316fc2186b4799cbba089821f2802368d069fe1682df19f8ae618e67457e3":"a06ed76741a3d5167dbbe5e40a8ecb10f34a7bbf911e50cd0568383d0dd0ecc1", // direct+field+store
 "7d4531051f67dae6d9b7d4a20bca220f4d39c9f97cb275ca9cd9d83c3b4f8e4f":"e08018b82d41c657541d6f8d9d26ecc531d9eac524f417f0e0a06b804a8554b9", // range+field+store
}

func typedIRIdentityPathRuntime(before string)(string,bool){
 want:=typedIRIdentityPathAssets[typedIRManualDigest([]byte(before))]
 if want==""||len(typedIRIdentityPathReplacement)!=3683||
  typedIRManualDigest([]byte(typedIRIdentityPathReplacement))!=typedIRIdentityPathReplacementSHA{return "",false}
 const start=1053
 const end=2307
 const begin="#[derive(Clone)]\nstruct Identity {"
 const after="// Object-safe scoped visitation"
 if len(before)<=end||!strings.HasPrefix(before[start:],begin)||!strings.HasPrefix(before[end:],after)||
  strings.Count(before,begin)!=1||strings.Count(before,after)!=1||
  typedIRManualDigest([]byte(before[start:end]))!=typedIRIdentityPathOldBlockSHA||
  strings.Count(before,before[start:end])!=1||strings.Contains(before,typedIRIdentityPathReplacement){return "",false}
 result:=before[:start]+typedIRIdentityPathReplacement+before[end:]
 if typedIRManualDigest([]byte(result))!=want||
  result[:start]+before[start:end]+result[start+len(typedIRIdentityPathReplacement):]!=before{return "",false}
 return result,true
}

type typedIRIdentityPathPlace struct{
 place IRPlace
}
type typedIRIdentityPathSite struct{
 f *IRFunction
 block IRBlockID
 index int
}
type typedIRIdentityPathRow struct{
 site typedIRIdentityPathSite
 instruction IRInstr
 chain []typedIRIdentityPathPlace
 start,end int // actual final function-relative emitted instruction bytes
 text string
}
type typedIRIdentityPathBody struct{
 f *IRFunction
 path string
 start,end int // exact final source counterpart range
 digest string
 file IRFileID
 source *Package
 sourceDigest string
}
type typedIRIdentityPathPlan struct{
 p *IRProgram
 q *typedIRInterfacePlanner
 b *typedIRInstanceBindings
 rows map[typedIRIdentityPathSite]*typedIRIdentityPathRow
 bodies map[*IRFunction]typedIRIdentityPathBody
}

func newTypedIRIdentityPathPlan(e irRustEmitter)*typedIRIdentityPathPlan{
 if e.byteRegion!=nil||!typedIRImmediateFieldStoreOrdinary(e)||e.p.pureSDKDiagnostic!=nil||
  len(e.p.Functions)>128{return nil}
 // Validate every currently possible earlier derivation using its own
 // existing authenticated implementation. No earlier plan is modified.
 seen:=map[string]bool{}
 for _,base:=range []string{genericMemoryRuntime,e.immediateSliceReads.runtime,e.immediateSliceReads.rangeRuntime}{
  field,ok:=typedIRImmediateFieldReadRuntime(base);if !ok{return nil}
  store,ok:=typedIRImmediateFieldStoreRuntime(base);if !ok{return nil}
  both,ok:=typedIRImmediateFieldStoreRuntime(field);if !ok{return nil}
  for _,before:=range []string{base,field,store,both}{
   id:=typedIRManualDigest([]byte(before))
   if _,ok:=typedIRIdentityPathRuntime(before);!ok||seen[id]{return nil}
   seen[id]=true
  }
 }
 if len(seen)!=len(typedIRIdentityPathAssets){return nil}
 return &typedIRIdentityPathPlan{p:e.p,q:e.interfaces,b:e.interfaces.familyBindings,
  rows:map[typedIRIdentityPathSite]*typedIRIdentityPathRow{},bodies:map[*IRFunction]typedIRIdentityPathBody{}}
}

// Initial demand: a real addressable ordinary Field path which is still
// rendered as a generic projected Place. Qualify an exact predeclared int
// leaf (measured shallow case), or a genuine nested Field/Index chain.
// A shallow pointer-only projection, index-only path, by-value snapshot,
// or already elided value operation does not activate the representation.
func typedIRIdentityPathChain(p *IRProgram,f *IRFunction,id IRPlaceID)([]typedIRIdentityPathPlace,bool){
 if p==nil||f==nil||id==0||int(id)>=len(f.Places){return nil,false}
 validType:=func(id IRTypeID)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil}
 valueType:=func(id IRValueID)(types.Type,bool){
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||!validType(f.Values[id].Type){return nil,false}
  return p.Types[f.Values[id].Type].Go,true
 }
 same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
 if !validType(f.Places[id].Type){return nil,false}
 scalar:=same(p.Types[f.Places[id].Type].Go,types.Typ[types.Int])
 var chain []typedIRIdentityPathPlace
 field,depth:=false,0
 for id!=0{
  if int(id)>=len(f.Places)||len(chain)>32{return nil,false}
  x:=f.Places[id]
  if x.ID!=id||!validType(x.Type){return nil,false}
  typ:=p.Types[x.Type].Go
  row:=x;row.Field=append([]int(nil),x.Field...)
  chain=append(chain,typedIRIdentityPathPlace{row})
  switch x.Kind{
  case IRPlaceField:
   if x.Parent==0||x.Parent>=id||x.Base!=0||x.Index!=0||x.Symbol!=0||len(x.Field)!=1||
    !validType(f.Places[x.Parent].Type){return nil,false}
   rec,ok:=p.Types[f.Places[x.Parent].Type].Go.Underlying().(*types.Struct)
   k:=x.Field[0]
   if !ok||k<0||k>=rec.NumFields()||!same(rec.Field(k).Type(),typ){return nil,false}
   field=true;depth++;id=x.Parent
  case IRPlaceIndex:
   index,ok:=valueType(x.Index)
   if !ok||x.Symbol!=0||len(x.Field)!=0{return nil,false}
   it,ok:=index.Underlying().(*types.Basic)
   if !ok||it.Info()&types.IsInteger==0{return nil,false}
   depth++
   if x.Parent!=0{
    if x.Parent>=id||x.Base!=0||!validType(f.Places[x.Parent].Type){return nil,false}
    a,ok:=p.Types[f.Places[x.Parent].Type].Go.Underlying().(*types.Array)
    if !ok||!same(a.Elem(),typ){return nil,false}
    id=x.Parent
   }else{
    base,ok:=valueType(x.Base);if !ok{return nil,false}
    s,ok:=base.Underlying().(*types.Slice)
    if !ok||!same(s.Elem(),typ){return nil,false}
    id=0
   }
  case IRPlaceDeref:
   if x.Parent!=0||x.Index!=0||x.Symbol!=0||len(x.Field)!=0{return nil,false}
   base,ok:=valueType(x.Base);if !ok{return nil,false}
   ptr,ok:=types.Unalias(base).(*types.Pointer)
   if !ok||!same(ptr.Elem(),typ){return nil,false}
   id=0
  case IRPlaceSymbol:
   if x.Parent!=0||x.Base!=0||x.Index!=0||len(x.Field)!=0||x.Symbol==0||int(x.Symbol)>=len(p.Symbols){return nil,false}
   sym:=p.Symbols[x.Symbol]
   if sym.ID!=x.Symbol||sym.Kind!=IRSymbolVar||sym.External||!validType(sym.Type)||!same(p.Types[sym.Type].Go,typ){return nil,false}
   id=0
  default:return nil,false
  }
 }
 if !field||(!scalar&&depth<2){return nil,false}
 return chain,true
}

func(s *typedIRIdentityPathPlan) sourceFrame(f *IRFunction)bool{
 if s==nil||f==nil||s.p.Function(f.Symbol)!=f||f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||
  f.Decl.Body!=f.Body||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Instance==0{return false}
 pkg,inst,roots:=typedIRMethodSiteSourceRoots(s.b,f)
 if pkg==nil||pkg.Info==nil||inst==nil||inst.ID!=f.Instance||inst.External||inst.Origin==nil||
  inst.Signature==nil||inst.Decl!=f.Decl||f.Decl.Name==nil||pkg.Info.Defs[f.Decl.Name]!=inst.Origin||
  f.Symbol==0||int(f.Symbol)>=len(s.p.Symbols)||s.p.Symbols[f.Symbol].Object!=inst.Origin||
  s.b.functions[f.Instance]!=f.Symbol||len(inst.Args)!=0||len(roots)!=1||roots[0]!=f.Body{return false}
 sig,ok:=inst.Origin.Type().(*types.Signature)
 return ok&&(sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&
  (sig.RecvTypeParams()==nil||sig.RecvTypeParams().Len()==0)
}

// Observe the actual selected physical instruction only AFTER normal
// rendering and any previously owned direct read/Store substitution.
// The field spelling is corroboration of a real verified IR chain
// and its surviving emitted row, never standalone source authority.
func(s *typedIRIdentityPathPlan) record(e irRustEmitter,block IRBlockID,index int,i IRInstr,start int,x string)error{
 if s==nil{return nil}
 if s.p!=e.p||s.q!=e.interfaces||e.identityPaths!=s{return fmt.Errorf("different actual Identity emission owner")}
 if (i.Op!=IRLoad&&i.Op!=IRStore)||len(i.Places)!=1{return nil}
 if i.Op==IRLoad&&(len(i.Results)!=1||len(i.Inputs)!=0||!strings.Contains(x,").load()")){return nil}
 if i.Op==IRStore&&(len(i.Inputs)!=1||len(i.Results)!=0||!strings.Contains(x,").store(")){return nil}
 if !strings.Contains(x,").field(")||!s.sourceFrame(e.fn){return nil}
 chain,ok:=typedIRIdentityPathChain(s.p,e.fn,i.Places[0]);if !ok{return nil}
 if start<0||block==0||int(block)>=len(e.fn.Blocks)||e.fn.Blocks[block].ID!=block||
  index<0||index>=len(e.fn.Blocks[block].Instrs)||!reflect.DeepEqual(e.fn.Blocks[block].Instrs[index],i){
  return fmt.Errorf("different physical Identity instruction")
 }
 site:=typedIRIdentityPathSite{e.fn,block,index}
 if s.rows[site]!=nil{return fmt.Errorf("duplicate actual Identity demand instruction")}
 s.rows[site]=&typedIRIdentityPathRow{site:site,instruction:typedIRInterfaceInventoryCloneInstruction(i),chain:chain,
  start:start,end:start+len(x),text:x}
 return nil
}

// Join actual final emitted function bodies before adding them to their
// real source counterpart. Distinct paths and final ranges are checked
// again on the complete ordinary output. No function is re-rendered.
func(s *typedIRIdentityPathPlan) recordBody(f *IRFunction,path string,start int,body string)error{
 if s==nil{return nil}
 if f==nil||s.p.Function(f.Symbol)!=f||f.File==0||int(f.File)>=len(s.p.Files)||start<0||len(body)==0{
  return fmt.Errorf("different actual Identity function body")
 }
 file:=s.p.Files[f.File];pkg:=s.p.SourcePackage(f.Package)
 if file.ID!=f.File||file.Package!=f.Package||file.Source==nil||file.AST==nil||pkg==nil||pkg.Type==nil||
  path!="src/go/"+strings.TrimSuffix(file.Path,".go")+".rs"{return fmt.Errorf("different actual Identity source counterpart")}
 if _,exists:=s.bodies[f];exists{return fmt.Errorf("duplicate actual Identity function body")}
 for site,r:=range s.rows{
  if site.f!=f{continue}
  if r==nil||r.start<0||r.end>len(body)||r.start>=r.end||body[r.start:r.end]!=r.text{
   return fmt.Errorf("different final emitted Identity demand row")
  }
 }
 s.bodies[f]=typedIRIdentityPathBody{f:f,path:path,start:start,end:start+len(body),digest:typedIRManualDigest([]byte(body)),
  file:f.File,source:pkg,sourceDigest:typedIRManualDigest(file.Source)}
 return nil
}

func(s *typedIRIdentityPathPlan) finish(e irRustEmitter,out map[string][]byte)error{
 if s==nil||len(s.rows)==0{return nil}
 if e.byteRegion!=nil||e.identityPaths!=s||e.p!=s.p||e.interfaces!=s.q||s.b!=s.q.familyBindings||
  !typedIRImmediateFieldStoreOrdinary(e)||s.p.pureSDKDiagnostic!=nil||len(s.bodies)!=len(s.p.Functions){
  return fmt.Errorf("different final ordinary Identity transaction")
 }
 bodies:=make([]typedIRIdentityPathBody,0,len(s.bodies))
 for _,f:=range s.p.Functions{
  b,ok:=s.bodies[f]
  if !ok||b.f!=f||s.p.Function(f.Symbol)!=f||b.file!=f.File||b.source!=s.p.SourcePackage(f.Package)||
   b.file==0||int(b.file)>=len(s.p.Files)||typedIRManualDigest(s.p.Files[b.file].Source)!=b.sourceDigest{
   return fmt.Errorf("missing exact Identity function/source receipt")
  }
  raw:=out[b.path]
  if b.start<0||b.end>len(raw)||b.start>=b.end||typedIRManualDigest(raw[b.start:b.end])!=b.digest{
   return fmt.Errorf("different actual Identity body range")
  }
  bodies=append(bodies,b)
 }
 sort.Slice(bodies,func(i,j int)bool{
  if bodies[i].path!=bodies[j].path{return bodies[i].path<bodies[j].path}
  return bodies[i].start<bodies[j].start
 })
 for j:=1;j<len(bodies);j++{if bodies[j].path==bodies[j-1].path&&bodies[j].start<bodies[j-1].end{return fmt.Errorf("overlapping actual Identity body ranges")}}
 for site,r:=range s.rows{
  if r==nil||r.site!=site||!s.sourceFrame(site.f)||site.block==0||int(site.block)>=len(site.f.Blocks)||
   site.index<0||site.index>=len(site.f.Blocks[site.block].Instrs)||len(r.instruction.Places)!=1||
   !reflect.DeepEqual(site.f.Blocks[site.block].Instrs[site.index],r.instruction){
   return fmt.Errorf("stale actual Identity instruction receipt")
  }
  chain,ok:=typedIRIdentityPathChain(s.p,site.f,r.instruction.Places[0])
  if !ok||!reflect.DeepEqual(chain,r.chain){return fmt.Errorf("different actual Identity place chain")}
  body:=s.bodies[site.f];raw:=out[body.path]
  if r.start<0||r.end>body.end-body.start||r.start>=r.end||
   string(raw[body.start+r.start:body.start+r.end])!=r.text{return fmt.Errorf("different actual Identity physical source row")}
 }
 before,ok:=out["src/go_memory.rs"];if !ok{return fmt.Errorf("missing actual ordinary Identity predecessor")}
 after,ok:=typedIRIdentityPathRuntime(string(before))
 if !ok{return fmt.Errorf("different actual ordinary Identity predecessor")}
 out["src/go_memory.rs"]=[]byte(after)
 return nil
}
