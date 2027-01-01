package compiler

import (
 "fmt"
 "reflect"
 "sort"
 "strings"
)

// This derivation adds only the terminal value read. Earlier owners,
// including Identity, select their actual runtime before this transaction.
const typedIRProjectedArrayRuntimeAdditionSHA="3f25dcdc7bd8bda57f794c96f433dc81ac6dd6ccd80d91d045c5060a04990ffd"
const typedIRProjectedArrayRuntimeAddition=`    // Terminal value-only read of one already sampled array field.
    // Preserve the ordinary terminal bounds fault and selected value clone.
    // These generated projections cannot run user code or expose references.
    pub(crate) fn read_array_field_value<U: Clone + 'static, const N: usize>(
        &self, read: fn(&T) -> &Array<U, N>, index: i64,
    ) -> U {
        let i = match usize::try_from(index) {
            Ok(i) if i < N => i,
            _ => return Place::<U>::invalid("array index out of range").load(),
        };
        let mut result = None;
        self.location.read(&mut |value| result = Some(read(value).0[i].clone()));
        result.expect("location read did not produce a value")
    }

`

// Explicit predecessors from all independently pinned slice/range, field,
// Store and compact/short Identity derivations. Preparation independently
// reconstructs the current owner's actual 24 possibilities; the other
// Identity version is not a selectable predecessor for that transaction.
var typedIRProjectedArrayRuntimeAssets=map[string]string{
 "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523":"0fb5ee84877b9c16f13849e3e668a25c2b10edd8d93f0f8a2e466301fa30fe48", // raw
 "1613404501c05e63b321bcee37d5021eeae404f3d33f1ec639aec5d19829a170":"c4d7571f2a383f5bb87f40a8d878d900946fefb24cb13b34c2d950678558885c", // rawcompact
 "bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10":"e98d705dc6f6925e98e5257ff044f17fb21346e9f116eb4f46ec72fb9a29680a", // rawshort
 "2c712e64a4d58f2cd38e69ba3466bb80bd92bde65593bb0acc88c805d4afb681":"025046126cc7fd5876e01398fa823d9ece8a51eaee56d3d7e69b16fe647dcaff", // raw+field
 "d7ed66382ac2d9b8c7c559fe16bf05b51061735ccbf72e645ccb8810ab985484":"22902d213dce0391fd7f45f438d1fa7ffe4dc8c5e11bb91ad300234c77b31b24", // raw+fieldcompact
 "3f0cf5d61a1cf2ee8b60d94674806ab97fab1d5689dfeb922d7262eac7922435":"317a26df203c7dfee56fd91553ec337c3365f40958d4388568f384f068aa3e88", // raw+fieldshort
 "42366c0c59579eb94971b14eff0b958c1e9bf41855b99c782b0562e39e81a2e3":"a3a3673b4883bdc4d052b33a8a696ac6edd1dc68e97faa72b873e6ff1c358c93", // raw+store
 "df0edabaced931f07fe0442d8e0a3e1865f3782bd8636d70b62e06626d7d0a5d":"06a1ca0f664064eec083b045d963360f4640de347723700ac94c0696fcb63603", // raw+storecompact
 "93fe7dd13ecb9bc96624eda27d5ddb5eb9b77ee86498b363c62e838a39a4a816":"50f46518f65ac35cfeeb6fcd9611efed3efcb35fbeaea597eed359c3039b10e9", // raw+storeshort
 "be1c7c2bc49d8604a409d366ad358df943175a12e508c5b3d1267818fe80b456":"6f9c15c0e9ec4e7ba19c393363439aa9ce405f6c4dc7fd37c598dab6995b135e", // raw+field+store
 "c80ae641d151f0290ba09b1dcc75729fc19c5138ad7473920c34fa0750c6072b":"ac28b8488324a63f04f558f149ba3f515ac41fc964085975dd6711aee107d6f6", // raw+field+storecompact
 "54bc73c1c02882710bd988c19d6028355685b5bb4af3e7dbeeb7c95145a848e6":"a9621ee6899c3495ce8e3fd725f2fe5c2c65b88709969110646f32801cb5a4a2", // raw+field+storeshort
 "375ad39fc1059fea7076ba17b669177f4b64c0b7c032e718cf86a11d00eb098f":"c048aacc11eec79bbc2b239fb268fc63bb2b888d5a567be75d868a722cc0d5a7", // direct
 "af7946723948cd02d1c4993282b2dbb373045b5407ff370b17943f75fc0abcec":"558bb03950298d498317b69cafa6a257fff52086a292f0af99596fc6e945dea7", // directcompact
 "f8cdf706e357c4c7e479efce25f8cef9f4e924b2d7b37b91f68c7ccf20c7f412":"1158b59a62c63446eaf4ec3762bac836b9d5870f67c9b9058d5a41f2f7e2d657", // directshort
 "cfd74297e7117220c3ee2141bf98e6a69381eacae9b98de3b983c8bef6a35322":"de5f3f01cf68a73f8e4ff12c332c157ede29c2efc780dc1206d9811ee0cb94f0", // direct+field
 "f77376c3e1b370b95d931e47891e7e9501f237ce01dd15ab2f6bcc239478bc18":"8ebd4caa3fe4c7d5b4d37f9a3d68eb481ebed564037cf1a72bb3594d7a5cbd9f", // direct+fieldcompact
 "6556bee3159e11eb4d216da14e84f9a6618ecead7de70b70aaae17683f0af7c1":"42e6e72d68ae69a1947c898d56c77f81f0aefb04e72265bf1a0c59fb093d9a6e", // direct+fieldshort
 "c169614665a3780234fa337e1d16b24c201943ba8da8ee5c71b2435a83c21356":"9c0dabbc296e8f1744f1560ea5df0754bfb393119fc5dc9c7b11469b75748350", // direct+store
 "54b39e2c8da4b0a878b3b0853253756cae6259408f3030219e41ef0d26f70b57":"49d12e74f4589b597edf7f9b9d5f2a130043941a5756ae0d74662732e273d8a3", // direct+storecompact
 "ec5d4d2b85debcf7c0ce431347ae79d8109591e04e11a1252649a1995c9f0cba":"1902b4da0af596b2557dc382ba0be263178a0b6fd36c480a7709d0883fc6f092", // direct+storeshort
 "209316fc2186b4799cbba089821f2802368d069fe1682df19f8ae618e67457e3":"d3d053c5a32b716d97b817a7ed677f3c2ada95ce454434c476ca3b3124c5d055", // direct+field+store
 "08ab40c6c1181289ad41cf324426d3a2151544ba364ba46b4d8c349d5ac02fc3":"30c94e49c3f86a8cdddcf7ee9807c5f674c32a379710801c0109c7a9482a17d3", // direct+field+storecompact
 "a06ed76741a3d5167dbbe5e40a8ecb10f34a7bbf911e50cd0568383d0dd0ecc1":"100175082d60f720cf1c6b11bb370aed553c6c91c849297bdd1bd62cadfc4084", // direct+field+storeshort
 "0d8042aa61cf2f64632301854bef36851dc1b5e7db12ef0bfec7a55bfe1bea11":"da6e89a6888c731283f807eb968e96820d3664e069637351b34c0d206867dc6f", // range
 "6e8d3a7062639d49b5f3b54ad79e4090866ca7d0ef94f2112439938925161e57":"0d4a8ab62a74db4875219afb5a996f8db5db09fe929c1c531fc8193b0da2c036", // rangecompact
 "fcb22c87a493829916f4241f464eb45bd0a684b3cf9391304dc318cca93ce284":"44c07cb8b23fcca2bb5659b393385080bb6f9eadbb0d5cdf3241826bb1f296b9", // rangeshort
 "622c967312b0c9bcce006f24d877206c59720cee508aa8e73e33664cbe2d0e55":"2975e2ffeb837d7126fb801ade404d6d7f434c1cfde5669752c7b0b9cf74daff", // range+field
 "397e70a36516e81a59cce1730479f01d8ee2c1cd4b24a0400c1ae37e08ea9d7e":"ee96e769f89f6ffdb684cba44f8d249430547070806d8c86aaeabe65079beeb8", // range+fieldcompact
 "a4ed1aca1a01e08031244ea334f0d05329748c2f895534481fb5d3bac9a1d163":"21a8b1d47ea64c35a85b3f7852e4e3f458c580843eee6d35e2d4019047602634", // range+fieldshort
 "7b91923bc8ccff9a3728f854e03c2b2b80406c84f8623b93048eee6a52b2883e":"843718d5517aa1a820329409dccdf028e339003db68bfe730d7907e0ab8888b8", // range+store
 "b5b343eab05df2d97c4678cc87142a8c38d93d518b3b05af5702bc5b05fa6b3f":"b93190620400075f67b1a5e3b4a67f5f8517c3ebab4f94f19eeb1ebfe08057bc", // range+storecompact
 "b8f08bdd6c5ccf9cc3e883fb491df4485ee69802c06d3d62727110e195a1e15f":"3bc58e38b5c9abcbd9b53c987446b2d5a285697ee8a27283f3141466f2565301", // range+storeshort
 "7d4531051f67dae6d9b7d4a20bca220f4d39c9f97cb275ca9cd9d83c3b4f8e4f":"3a9782b6d80df3a9bffe2570a98e24b3b58eef9a9f4fe74a482f42e58a6639c8", // range+field+store
 "efbeca119d3244826b818a910a3c32364e29cc63b5cdd69743728c749335a4ce":"83b0541be2c55b7c708d9046db9e38544e28119841f2f1b23d0d9f60507467bb", // range+field+storecompact
 "e08018b82d41c657541d6f8d9d26ecc531d9eac524f417f0e0a06b804a8554b9":"fa9f53f5264e65c0329e7187d893075c12cc6ffa8ab37444096c1145471bf167", // range+field+storeshort
}

func typedIRProjectedArrayRuntime(before string)(string,bool){
 const anchor="    pub fn field<U: 'static>(\n"
 want:=typedIRProjectedArrayRuntimeAssets[typedIRManualDigest([]byte(before))]
 if want==""||len(typedIRProjectedArrayRuntimeAddition)!=725||
  typedIRManualDigest([]byte(typedIRProjectedArrayRuntimeAddition))!=typedIRProjectedArrayRuntimeAdditionSHA||
  strings.Count(before,anchor)!=1||strings.Contains(before,typedIRProjectedArrayRuntimeAddition){return "",false}
 at:=strings.Index(before,anchor)
 after:=before[:at]+typedIRProjectedArrayRuntimeAddition+before[at:]
 if typedIRManualDigest([]byte(after))!=want||
  after[:at]+after[at+len(typedIRProjectedArrayRuntimeAddition):]!=before{return "",false}
 return after,true
}

type typedIRProjectedArraySite struct{
 f *IRFunction
 block IRBlockID
 index int
}
type typedIRProjectedArrayEmissionRow struct{
 local irRustEmitter
 instruction IRInstr
 proof *typedIRProjectedArrayProof
 expected string
 start,end int
}
type typedIRProjectedArrayEmissionBody struct{
 path string
 start,end int
 digest string
 file IRFileID
 source *Package
 sourceDigest string
}
type typedIRProjectedArrayEmission struct{
 p *IRProgram
 q *typedIRInterfacePlanner
 b *typedIRInstanceBindings
 allowed map[string]string
 rows map[typedIRProjectedArraySite]*typedIRProjectedArrayEmissionRow
 bodies map[*IRFunction]typedIRProjectedArrayEmissionBody
}

func prepareTypedIRProjectedArrayEmission(e irRustEmitter)*typedIRProjectedArrayEmission{
 if e.byteRegion!=nil||!typedIRImmediateFieldStoreOrdinary(e)||e.p.pureSDKDiagnostic!=nil||
  e.identityPaths==nil{return nil}
 allowed:=map[string]string{}
 for _,base:=range []string{genericMemoryRuntime,e.immediateSliceReads.runtime,e.immediateSliceReads.rangeRuntime}{
  field,ok:=typedIRImmediateFieldReadRuntime(base);if !ok{return nil}
  store,ok:=typedIRImmediateFieldStoreRuntime(base);if !ok{return nil}
  both,ok:=typedIRImmediateFieldStoreRuntime(field);if !ok{return nil}
  for _,before:=range []string{base,field,store,both}{
   identity,ok:=typedIRIdentityPathRuntime(before);if !ok{return nil}
   for _,actual:=range []string{before,identity}{
    digest:=typedIRManualDigest([]byte(actual))
    _,exists:=allowed[digest]
    after,ok:=typedIRProjectedArrayRuntime(actual)
    if exists||!ok{return nil}
    allowed[digest]=typedIRManualDigest([]byte(after))
   }
  }
 }
 if len(allowed)!=24{return nil}
 return &typedIRProjectedArrayEmission{p:e.p,q:e.interfaces,b:e.interfaces.familyBindings,
  allowed:allowed,rows:map[typedIRProjectedArraySite]*typedIRProjectedArrayEmissionRow{},
  bodies:map[*IRFunction]typedIRProjectedArrayEmissionBody{}}
}

func (e irRustEmitter) memoryImmediateProjectedArrayRead(i IRInstr,legacy string)(string,bool,error){
 s:=e.projectedArrayReads
 if s==nil{return "",false,nil}
 if s.p!=e.p||s.q!=e.interfaces||s.b!=e.interfaces.familyBindings||e.byteRegion!=nil{
  return "",true,fmt.Errorf("different actual projected array transaction")
 }
 a:=typedIRProjectedArrayValueProof(e,i,legacy)
 if a==nil{return "",false,nil}
 ptr:="("+e.value(a.pointer)+").deref_place()"
 expr:="("+ptr+").read_array_field_value(|v| &v."+a.fieldName+", "+a.indexText+")"
 site:=typedIRProjectedArraySite{e.fn,e.block,e.instructionIndex}
 if s.rows[site]!=nil{return "",true,fmt.Errorf("duplicate actual projected array value instruction")}
 s.rows[site]=&typedIRProjectedArrayEmissionRow{local:e,instruction:typedIRInterfaceInventoryCloneInstruction(i),
  proof:a,expected:e.value(a.result)+" = "+expr+";\n\n",start:-1,end:-1}
 return expr,true,nil
}

// Observe the successful final physical row, never a pre-rendered template.
func(s *typedIRProjectedArrayEmission)record(e irRustEmitter,block IRBlockID,index int,i IRInstr,start int,x string)error{
 if s==nil{return nil}
 if s!=e.projectedArrayReads||s.p!=e.p||s.q!=e.interfaces{return fmt.Errorf("different actual projected array owner")}
 site:=typedIRProjectedArraySite{e.fn,block,index}
 r:=s.rows[site]
 if r==nil{
  if strings.Contains(x,".read_array_field_value("){return fmt.Errorf("unowned actual projected array row")}
  return nil
 }
 if r.start!=-1||start<0||x!=r.expected||!reflect.DeepEqual(i,r.instruction){
  return fmt.Errorf("different actual projected array row")
 }
 r.start,r.end=start,start+len(x)
 return nil
}

func(s *typedIRProjectedArrayEmission)recordBody(f *IRFunction,path string,start int,body string)error{
 if s==nil{return nil}
 active:=false
 for site,r:=range s.rows{
  if site.f!=f{continue}
  active=true
  if r==nil||r.start<0||r.end>len(body)||r.start>=r.end||body[r.start:r.end]!=r.expected{
   return fmt.Errorf("different actual projected array body row")
  }
 }
 if !active{return nil}
 if f==nil||s.p.Function(f.Symbol)!=f||f.File==0||int(f.File)>=len(s.p.Files)||start<0||len(body)==0{
  return fmt.Errorf("different actual projected array body")
 }
 file:=s.p.Files[f.File];pkg:=s.p.SourcePackage(f.Package)
 if file.ID!=f.File||file.Package!=f.Package||file.Source==nil||file.AST==nil||pkg==nil||pkg.Type==nil||
  path!="src/go/"+strings.TrimSuffix(file.Path,".go")+".rs"{return fmt.Errorf("different actual projected array source counterpart")}
 if _,exists:=s.bodies[f];exists{return fmt.Errorf("duplicate actual projected array body")}
 s.bodies[f]=typedIRProjectedArrayEmissionBody{path:path,start:start,end:start+len(body),digest:typedIRManualDigest([]byte(body)),
  file:f.File,source:pkg,sourceDigest:typedIRManualDigest(file.Source)}
 return nil
}

func(s *typedIRProjectedArrayEmission)finish(e irRustEmitter,out map[string][]byte)error{
 if s==nil{return nil}
 actual:=0
 for path,raw:=range out{
  if strings.HasSuffix(path,".rs")&&path!="src/go_memory.rs"{actual+=strings.Count(string(raw),".read_array_field_value(")}
 }
 if actual!=len(s.rows){return fmt.Errorf("different final projected array value census")}
 if actual==0{return nil}
 if e.projectedArrayReads!=s||e.byteRegion!=nil||e.p!=s.p||e.interfaces!=s.q||s.b!=s.q.familyBindings||
  !typedIRImmediateFieldStoreOrdinary(e)||s.p.pureSDKDiagnostic!=nil{return fmt.Errorf("different final projected array transaction")}
 bodies:=make([]typedIRProjectedArrayEmissionBody,0,len(s.bodies))
 for f,b:=range s.bodies{
  if s.p.Function(f.Symbol)!=f||b.file!=f.File||b.source!=s.p.SourcePackage(f.Package)||
   b.file==0||int(b.file)>=len(s.p.Files)||typedIRManualDigest(s.p.Files[b.file].Source)!=b.sourceDigest{
   return fmt.Errorf("stale projected array source custody")
  }
  raw:=out[b.path]
  if b.start<0||b.end>len(raw)||b.start>=b.end||typedIRManualDigest(raw[b.start:b.end])!=b.digest{
   return fmt.Errorf("different final projected array body")
  }
  bodies=append(bodies,b)
 }
 sort.Slice(bodies,func(i,j int)bool{if bodies[i].path!=bodies[j].path{return bodies[i].path<bodies[j].path};return bodies[i].start<bodies[j].start})
 for j:=1;j<len(bodies);j++{if bodies[j].path==bodies[j-1].path&&bodies[j].start<bodies[j-1].end{return fmt.Errorf("overlapping projected array body receipts")}}
 for site,r:=range s.rows{
  if r==nil||r.proof==nil||site.f==nil||len(r.instruction.Places)!=1||r.local.fn!=site.f||r.local.block!=site.block||r.local.instructionIndex!=site.index||
   r.local.p!=s.p||r.local.interfaces!=s.q||r.local.projectedArrayReads!=s||
   s.p.Function(site.f.Symbol)!=site.f||site.block==0||int(site.block)>=len(site.f.Blocks)||
   site.index<0||site.index>=len(site.f.Blocks[site.block].Instrs)||
   !reflect.DeepEqual(site.f.Blocks[site.block].Instrs[site.index],r.instruction){
   return fmt.Errorf("stale actual projected array instruction")
  }
  old,handled,err:=r.local.memoryPlaceLoad(r.instruction.Places[0])
  if err!=nil||!handled||old!=r.proof.legacy{return fmt.Errorf("different original projected array render")}
  now:=typedIRProjectedArrayValueProof(r.local,r.instruction,old)
  if now==nil||!reflect.DeepEqual(now,r.proof){return fmt.Errorf("stale projected array source proof")}
  ptr:="("+r.local.value(now.pointer)+").deref_place()"
  expected:=r.local.value(now.result)+" = ("+ptr+").read_array_field_value(|v| &v."+now.fieldName+", "+now.indexText+");\n\n"
  b,ok:=s.bodies[site.f];raw:=out[b.path]
  if !ok||r.expected!=expected||r.start<0||r.end>b.end-b.start||r.start>=r.end||
   string(raw[b.start+r.start:b.start+r.end])!=expected{return fmt.Errorf("different actual final projected array row")}
 }
 before,ok:=out["src/go_memory.rs"]
 if !ok{return fmt.Errorf("missing actual projected array runtime predecessor")}
 expected:=s.allowed[typedIRManualDigest(before)]
 after,ok:=typedIRProjectedArrayRuntime(string(before))
 if expected==""||!ok||typedIRManualDigest([]byte(after))!=expected{return fmt.Errorf("different actual projected array runtime predecessor")}
 out["src/go_memory.rs"]=[]byte(after)
 return nil
}
