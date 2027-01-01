package compiler

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strings"
 "testing"
 "time"
)

// Exact 5,320-byte selected Blackfriday v2.1.0 node declarations and
// AppendChild/Unlink/NewNode from the independently authenticated
// original 4c9bf951 extraction (not the complete upstream package).
const typedIRImmediateFieldReadNodeDonor = `package blackfriday

// NodeType specifies a type of a single node of a syntax tree. Usually one
// node (and its type) corresponds to a single markdown feature, e.g. emphasis
// or code block.
type NodeType int

// Constants for identifying different types of nodes. See NodeType.
const (
	Document NodeType = iota
	BlockQuote
	List
	Item
	Paragraph
	Heading
	HorizontalRule
	Emph
	Strong
	Del
	Link
	Image
	Text
	HTMLBlock
	CodeBlock
	Softbreak
	Hardbreak
	Code
	HTMLSpan
	Table
	TableCell
	TableHead
	TableBody
	TableRow
)

type ListType int

// These are the possible flag values for the ListItem renderer.
// Multiple flag values may be ORed together.
// These are mostly of interest if you are writing a new output format.
const (
	ListTypeOrdered ListType = 1 << iota
	ListTypeDefinition
	ListTypeTerm

	ListItemContainsBlock
	ListItemBeginningOfList // TODO: figure out if this is of any use now
	ListItemEndOfList
)

// CellAlignFlags holds a type of alignment in a table cell.
type CellAlignFlags int

// These are the possible flag values for the table cell renderer.
// Only a single one of these values will be used; they are not ORed together.
// These are mostly of interest if you are writing a new output format.
const (
	TableAlignmentLeft CellAlignFlags = 1 << iota
	TableAlignmentRight
	TableAlignmentCenter = (TableAlignmentLeft | TableAlignmentRight)
)

// ListData contains fields relevant to a List and Item node type.
type ListData struct {
	ListFlags       ListType
	Tight           bool   // Skip <p>s around list item data if true
	BulletChar      byte   // '*', '+' or '-' in bullet lists
	Delimiter       byte   // '.' or ')' after the number in ordered lists
	RefLink         []byte // If not nil, turns this list item into a footnote item and triggers different rendering
	IsFootnotesList bool   // This is a list of footnotes
}

// LinkData contains fields relevant to a Link node type.
type LinkData struct {
	Destination []byte // Destination is what goes into a href
	Title       []byte // Title is the tooltip thing that goes in a title attribute
	NoteID      int    // NoteID contains a serial number of a footnote, zero if it's not a footnote
	Footnote    *Node  // If it's a footnote, this is a direct link to the footnote Node. Otherwise nil.
}

// CodeBlockData contains fields relevant to a CodeBlock node type.
type CodeBlockData struct {
	IsFenced    bool   // Specifies whether it's a fenced code block or an indented one
	Info        []byte // This holds the info string
	FenceChar   byte
	FenceLength int
	FenceOffset int
}

// TableCellData contains fields relevant to a TableCell node type.
type TableCellData struct {
	IsHeader bool           // This tells if it's under the header row
	Align    CellAlignFlags // This holds the value for align attribute
}

// HeadingData contains fields relevant to a Heading node type.
type HeadingData struct {
	Level        int    // This holds the heading level number
	HeadingID    string // This might hold heading ID, if present
	IsTitleblock bool   // Specifies whether it's a title block
}

// Node is a single element in the abstract syntax tree of the parsed document.
// It holds connections to the structurally neighboring nodes and, for certain
// types of nodes, additional information that might be needed when rendering.
type Node struct {
	Type       NodeType // Determines the type of the node
	Parent     *Node    // Points to the parent
	FirstChild *Node    // Points to the first child, if any
	LastChild  *Node    // Points to the last child, if any
	Prev       *Node    // Previous sibling; nil if it's the first child
	Next       *Node    // Next sibling; nil if it's the last child

	Literal []byte // Text contents of the leaf nodes

	HeadingData   // Populated if Type is Heading
	ListData      // Populated if Type is List
	CodeBlockData // Populated if Type is CodeBlock
	LinkData      // Populated if Type is Link
	TableCellData // Populated if Type is TableCell

	content []byte // Markdown content of the block nodes
	open    bool   // Specifies an open block node that has not been finished to process yet
}

// NewNode allocates a node of a specified type.
func NewNode(typ NodeType) *Node {
	return &Node{
		Type: typ,
		open: true,
	}
}

// Unlink removes node 'n' from the tree.
// It panics if the node is nil.
func (n *Node) Unlink() {
	if n.Prev != nil {
		n.Prev.Next = n.Next
	} else if n.Parent != nil {
		n.Parent.FirstChild = n.Next
	}
	if n.Next != nil {
		n.Next.Prev = n.Prev
	} else if n.Parent != nil {
		n.Parent.LastChild = n.Prev
	}
	n.Parent = nil
	n.Next = nil
	n.Prev = nil
}

// AppendChild adds a node 'child' as a child of 'n'.
// It panics if either node is nil.
func (n *Node) AppendChild(child *Node) {
	child.Unlink()
	child.Parent = n
	if n.LastChild != nil {
		n.LastChild.Next = child
		child.Prev = n.LastChild
		n.LastChild = child
	} else {
		n.FirstChild = child
		n.LastChild = child
	}
}

// InsertBefore inserts 'sibling' immediately before 'n'.
// It panics if either node is nil.
func (n *Node) InsertBefore(sibling *Node) {
	sibling.Unlink()
	sibling.Prev = n.Prev
	if sibling.Prev != nil {
		sibling.Prev.Next = sibling
	}
	sibling.Next = n
	n.Prev = sibling
	sibling.Parent = n.Parent
	if sibling.Prev == nil {
		sibling.Parent.FirstChild = sibling
	}
}

`

func TestTypedIRImmediateFieldReadOriginalNodeSourceFirst(t *testing.T){
 const module="example.invalid/immediate-node-field-value"
 const mainSource=`package main
import bf "example.invalid/immediate-node-field-value/blackfriday"
func main(){
 p,q:=bf.NewNode(bf.Paragraph),bf.NewNode(bf.Paragraph)
 a,b:=bf.NewNode(bf.Text),bf.NewNode(bf.Text)
 p.AppendChild(a);p.AppendChild(b)
 println(p.FirstChild==a,p.LastChild==b,a.Next==b,b.Prev==a)
 q.AppendChild(a)
 println(p.FirstChild==b,p.LastChild==b,b.Prev==nil,q.FirstChild==a,q.LastChild==a,a.Parent==q)
 p.AppendChild(a)
 println(p.FirstChild==b,p.LastChild==a,b.Next==a,a.Prev==b,q.FirstChild==nil,q.LastChild==nil)
 a.Unlink()
 println(p.FirstChild==b,p.LastChild==b,b.Next==nil,a.Parent==nil,a.Next==nil,a.Prev==nil)
}
`
 const tape="true true true true\ntrue true true true true true\ntrue true true true true true\ntrue true true true true true\n"
 if len(typedIRImmediateFieldReadNodeDonor)!=5320||fmt.Sprintf("%x",sha256.Sum256([]byte(typedIRImmediateFieldReadNodeDonor)))!="bf61fd984c17654a1c99e73a2da902a78e5c9c2bf0cf6de208da0a5c4849d33a"{
  t.Fatal("different exact independently authenticated extracted Node donor bytes")
 }
 expected:=tape
 typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,4,"",&expected,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
  root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical Node fixture root",err)}
  if err:=os.Mkdir(filepath.Join(root,"blackfriday"),0700);err!=nil{t.Fatal(err)}
  src:=map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":mainSource,"blackfriday/node.go":typedIRImmediateFieldReadNodeDonor}
  inputs:=map[string][]byte{}
  for name,body:=range src{path:=filepath.Join(root,name);inputs[path]=[]byte(body);if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}}
  return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs","src/go/blackfriday/node.rs"},verifyEmission:func(t *testing.T,generated string){
   raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
   var m struct{Schema,Backend string;Files []Entry}
   if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=2{t.Fatal("different exact original Node source manifestation",err)}
   seen:=map[string]bool{}
   for _,r:=range m.Files{
    body,ok:=src[r.Go];pkg:=module;if r.Go=="blackfriday/node.go"{pkg+="/blackfriday"}
    if !ok||seen[r.Go]||r.Go=="go.mod"||r.Package!=pkg||r.Role!="production"||
     r.Rust!="src/go/"+strings.TrimSuffix(r.Go,".go")+".rs"||r.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(body))){t.Fatal("different genuine extracted Node counterpart",r)}
    seen[r.Go]=true
   }
   raw,err=os.ReadFile(filepath.Join(generated,"src/go/blackfriday/node.rs"));if err!=nil{t.Fatal(err)}
   body:=string(raw)
   if len(typedIRImmediateFieldReadRow.FindAllStringIndex(body,-1))!=15{t.Fatal("different real original Node 15 immediate field value sites")}
   // Retain every one of the original 13 writes, now through the
   // separately checked immediate Store owner. The old 15 read rows
   // and actual method source/alias oracle remain exact.
   if len(typedIRImmediateFieldStoreRow.FindAllStringIndex(body,-1))!=13||
    len(regexp.MustCompile(`(?m)^.*\.field\([^\n]+\)\.store\([^\n]+\);$`).FindAllStringIndex(body,-1))!=0{
    t.Fatal("different actual original Node immediate Store roster")
   }
   for name,want:=range map[string]struct{reads,stores int}{"AppendChild":{3,6},"Unlink":{12,7}}{
    row:=regexp.MustCompile(`(?m)^pub fn s_[0-9]+_g_`+name+`\(`).FindAllStringIndex(body,-1)
    if len(row)!=1{t.Fatal("missing unique original Node method",name)}
    frame:=body[row[0][0]:];if next:=strings.Index(frame[1:],"\npub fn ");next>=0{frame=frame[:next+1]}
    if len(typedIRImmediateFieldReadRow.FindAllStringIndex(frame,-1))!=want.reads||len(typedIRImmediateFieldStoreRow.FindAllStringIndex(frame,-1))!=want.stores{t.Fatal("different exact original method read/Store field census",name)}
   }
   runtime,ok:=typedIRImmediateFieldReadRuntime(genericMemoryRuntime)
   if !ok{t.Fatal("different actual field-read predecessor")}
   runtime,ok=typedIRImmediateFieldStoreRuntime(runtime)
   actual,err:=os.ReadFile(filepath.Join(generated,"src/go_memory.rs"))
   if !ok||err!=nil||string(actual)!=runtime{t.Fatal("different actual field-only runtime",err)}
  }}
 })
}

func TestTypedIRImmediateFieldReadSourceScope(t *testing.T){
 for _,tc:=range []struct{name,source string;field,direct,stores int}{
  {"field-only",`package main
type N struct{Next,Other *N}
func get(p *N)*N{return p.Next}
func main(){n:=&N{};println(get(n)==nil)}
`,1,0,0},
  {"field-and-direct-slice",`package main
type N struct{Next *N}
func get(p *N,s []byte)*N{println(s[0]);return p.Next}
func main(){println(get(&N{},[]byte{3})==nil)}
`,1,1,0},
  {"no-read-one-store-demand",`package main
type N struct{Next *N}
func main(){p:=&N{};q:=&N{};p.Next=q;slot:=&p.Next;*slot=nil;println(*slot==nil)}
`,0,0,1},
  {"no-demand",`package main
type N struct{Next *N}
func main(){p:=&N{};q:=&N{};slot:=&p.Next;*slot=q;*slot=nil;println(*slot==nil)}
`,0,0,0},
  {"generic-frame",`package main
type N struct{Next *N}
func get[T any](p *N,unused T)*N{return p.Next}
func main(){p:=&N{};println(get(p,1)==nil,get(p,true)==nil)}
`,0,0,0},
  {"value-struct",`package main
type N struct{Next *N}
func get(p N)*N{return p.Next}
func main(){println(get(N{})==nil)}
`,0,0,0},
  {"nonpointer-field",`package main
type N struct{Count int}
func get(p *N)int{return p.Count}
func main(){println(get(&N{})==0)}
`,0,0,0},
  {"promoted-field",`package main
type N struct{Next *N}
type Wrap struct{*N}
func get(p *Wrap)*N{return p.Next}
func main(){println(get(&Wrap{&N{}})==nil)}
`,0,0,0},
  {"nested-field",`package main
type N struct{Next *N}
func get(p *N)*N{return p.Next.Next}
func main(){println(get(&N{Next:&N{}})==nil)}
`,1,0,0},
 }{t.Run(tc.name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,tc.source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil{t.Fatal("actual ordinary field source",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary field emission",err)}
  body:=string(p.Compiler.files["src/go/main.rs"])
  if len(typedIRImmediateFieldReadRow.FindAllStringIndex(body,-1))!=tc.field||
   len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=tc.direct||len(typedIRImmediateFieldStoreRow.FindAllStringIndex(body,-1))!=tc.stores{
   t.Fatal("different exact field/direct/Store source census",tc.field,tc.direct,tc.stores)
  }
  want:=genericMemoryRuntime
  if tc.direct!=0{var ok bool;want,ok=typedIRImmediateSliceReadRuntime(want);if !ok{t.Fatal("missing exact previous direct asset")}}
  if tc.field!=0{var ok bool;want,ok=typedIRImmediateFieldReadRuntime(want);if !ok{t.Fatal("missing exact field-only composition")}}
  if tc.stores!=0{var ok bool;want,ok=typedIRImmediateFieldStoreRuntime(want);if !ok{t.Fatal("missing exact field Store composition")}}
  // Only the residual predeclared-int field in this source matrix
  // activates the new representation. All pointer-only, by-value,
  // already elided read/Store predecessors remain exact.
  if tc.name=="nonpointer-field"{
   var ok bool
   want,ok=typedIRIdentityPathRuntime(want)
   if !ok||typedIRManualDigest([]byte(want))!="bbca6cf30267dc169171cf37f7a39e3e709f97ec155b9467be231e9cab972c10"{t.Fatal("different independently expected residual scalar Identity asset")}
  }
  if string(p.Compiler.files["src/go_memory.rs"])!=want{t.Fatal("different exact activated/old runtime")}
 })}
 if _,ok:=typedIRImmediateFieldReadRuntime(genericMemoryRuntime+"\n");ok{t.Fatal("different predecessor asset admitted")}
}

// Generically valid copied same-type field/receiver retargets and a
// newly reused field identity must not inherit the original source proof.
func TestTypedIRImmediateFieldReadCopiedRetargetRefuses(t *testing.T){
 const source=`package main
type N struct{Next,Other *N}
func pick(p,q *N)*N{_=q;v:=p.Next;_=&q.Next;return v}
func main(){println(pick(&N{},&N{})==nil)}
`
 p:=typedIRStringIndexTestProgram(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{t.Fatal("actual ordinary copied-control source",err)}
 var f *IRFunction
 for _,r:=range p.Functions{if r!=nil&&r.Decl!=nil&&r.Decl.Name.Name=="pick"{f=r}}
 if f==nil||len(f.Params)!=2{t.Fatal("missing actual same-type formals")}
 var block IRBlockID;at:=-1;var address *IRInstr
 for _,b:=range f.Blocks[1:]{for j:=range b.Instrs{
  op:=&f.Blocks[b.ID].Instrs[j]
  if op.Op==IRAddress&&len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceField{address=op}
  if op.Op==IRLoad&&len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceField{
   if at!=-1{t.Fatal("ambiguous actual chosen field")};block=b.ID;at=j
  }
 }}
 if block==0||at<1||address==nil{t.Fatal("missing actual sampled field and later address")}
 op:=&f.Blocks[block].Instrs[at]
 field:=&f.Places[op.Places[0]];parent:=&f.Places[field.Parent]
 sample:=&f.Blocks[block].Instrs[at-1]
 if len(sample.Places)!=1||sample.Results[0]!=parent.Base{t.Fatal("missing actual adjacent pointer sample")}
 slot:=&f.Places[sample.Places[0]]
 if slot.Symbol!=f.Params[0]||p.Symbols[f.Params[0]].Type!=p.Symbols[f.Params[1]].Type{t.Fatal("missing actual same-type source cell")}
 allowed:=func()bool{
  e:=irRustEmitter{p:p,fn:f,interfaces:q,block:block,instructionIndex:at}
  e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)
  e.immediateFieldReads=newTypedIRImmediateFieldReadPlan(e)
  if e.immediateFieldReads==nil{t.Fatal("missing actual ordinary field scope")}
  old,handled,err:=e.memoryPlaceLoad(op.Places[0])
  if err!=nil||!handled{t.Fatal("actual old field value row",err)}
  _,ok:=e.memoryImmediateFieldRead(*op,old);return ok
 }
 if !allowed(){t.Fatal("original exact source pointer field refused")}
 fieldIndex:=field.Field
 field.Field=[]int{1}
 if err=verifyTypedIR(p);err!=nil{field.Field=fieldIndex;t.Fatal("copied same-type field must be generically valid",err)}
 bad:=allowed();field.Field=fieldIndex;if bad{t.Fatal("copied unrelated field granted")}
 oldSymbol:=slot.Symbol;slot.Symbol=f.Params[1]
 if err=verifyTypedIR(p);err!=nil{slot.Symbol=oldSymbol;t.Fatal("copied same-type receiver must be generically valid",err)}
 bad=allowed();slot.Symbol=oldSymbol;if bad{t.Fatal("copied unrelated receiver permitted")}
 saved:=address.Places;address.Places=[]IRPlaceID{field.ID}
 if err=verifyTypedIR(p);err!=nil{address.Places=saved;t.Fatal("copied dominating field address must be generically valid",err)}
 bad=allowed();address.Places=saved;if bad{t.Fatal("copied addressed field identity authorized")}
 if err=verifyTypedIR(p);err!=nil||!allowed(){t.Fatal("restored actual source proof",err)}
}

// Preserve the exact bare-selector source from the first actual native
// control. Go's usual operand order does not specify the ordinary pointer
// variable read relative to the RHS call; selected stock Go1.26.3 reads
// the rebinding pointer afterward. This is a separate existing compiler
// ordering boundary, not a permission for this immediate field-load plan.
func TestTypedIRImmediateFieldReadAliasLateStoreParity(t *testing.T){
 const bare=`package main
type N struct{Next,Other *N}
func rebind(slot **N,v,w *N)*N{*slot=v;return w}
func main(){
 a,b,c,d:=&N{},&N{},&N{},&N{}
 a.Next=c;b.Next=c
 alias:=&a.Next
 *alias=d
 observed:=a.Next
 *alias=c
 p:=a
 p.Next=rebind(&p,b,d)
 println(observed==d,*alias==d,a.Next==d,p==b,b.Next==c)
}
`
 const bareWant="true false false true false\n"
 const earlyWant="true true true true true\n"
 if len(bare)!=295||fmt.Sprintf("%x",sha256.Sum256([]byte(bare)))!="cb3c63ab7047ea69622a9cdd9999467a5e950fe5e9024a82a581ec83ee24e62a"||
  strings.Count(bare," p.Next=rebind(&p,b,d)")!=1{t.Fatal("different exact prior bare receiver control")}
 early:=strings.Replace(bare," p.Next=rebind(&p,b,d)"," sampled:=p\n sampled.Next=rebind(&p,b,d)",1)
 if len(early)!=313||fmt.Sprintf("%x",sha256.Sum256([]byte(early)))!="1be7d342300806c1815984010c5ef4e47a06e168dd5f5490eafb59fe803689ef"{t.Fatal("different exact explicit sampled receiver control")}
 t.Run("bare-selected-native-order",func(t *testing.T){
  // Native-only boundary observation. Do not label the bare form a
  // translated parity success: the existing LHS IR samples before RHS.
  // This checks the same selected stock Go profile, including the wrong
  // previous all-true expectation as a real negative control.
  goTool,err:=exec.LookPath("go");if err!=nil{t.Fatal("missing actual stock Go tool",err)}
  ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64")
  raw,err:=cmd.CombinedOutput()
  if err!=nil||string(raw)!="go1.26.3\nlinux\namd64\nv1\n"{t.Fatal("different actual selected stock profile",err,string(raw))}
  root:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.invalid/immediate-field-late-store\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(bare),0600);err!=nil{t.Fatal(err)}
  native:=filepath.Join(root,"native")
  cmd=exec.CommandContext(ctx,goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".")
  cmd.Dir=root
  if raw,err:=cmd.CombinedOutput();err!=nil{t.Fatal("actual selected bare native build",err,string(raw))}
  execCtx,execCancel:=context.WithTimeout(context.Background(),12*time.Second);defer execCancel()
  cmd=exec.CommandContext(execCtx,native);cmd.Dir=root
  cmd.Env=[]string{"PATH=","HOME="+root,"TMPDIR="+root,"LC_ALL=C","LANG=C"}
  var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
  if err:=cmd.Run();err!=nil||stdout.Len()!=0||stderr.String()!=bareWant||stderr.String()==earlyWant{
   t.Fatal("different actual selected bare order or old wrong expectation accepted",err,stdout.String(),stderr.String())
  }
  t.Logf("actual selected bare native receiver order only: %q",stderr.String())
 })
 t.Run("explicit-sampled-receiver-parity",func(t *testing.T){
  // Explicitly sample the receiver in a separate statement before the
  // RHS can rebind p. This is the defined early-sample case, with the
  // original observed field values/alias and the field store preserved.
  typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/immediate-field-late-store",func(*testing.T)string{return early},"",earlyWant)
 })
}

const typedIRImmediateFieldRangeLiveSource=`package main
type N struct{Next *N}
func get(p *N,s []byte)*N{
 observed:=p.Next
 n:=int(s[0])
 for i,v:=range s{
  n+=int(v)
  if i==0{s[1]=9;p.Next=nil}
 }
 println(n,observed!=nil,p.Next==nil)
 return observed
}
func main(){a,b:=&N{},&N{};a.Next=b;println(get(a,[]byte{2,3})==b)}
`

// Composition with the independently selected range asset must not
// change its predecessor when there is no actual immediate field read.
func TestTypedIRImmediateFieldReadRangeAssetComposition(t *testing.T){
 for _,tc:=range []struct{name,source string;field,direct,steps,stores int}{
  {"range-only",`package main
func count(s []byte)int{n:=0;for _,v:=range s{n+=int(v)};return n}
func main(){println(count([]byte{3,4}))}
`,0,0,1,0},
  {"field-range",`package main
type N struct{Next *N}
func get(p *N,s []byte)*N{for _,v:=range s{println(v)};return p.Next}
func main(){println(get(&N{},[]byte{3})==nil)}
`,1,0,1,0},
  {"field-direct-range-live",typedIRImmediateFieldRangeLiveSource,2,1,1,2},
 }{t.Run(tc.name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,tc.source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil{t.Fatal("actual ordinary range field source",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary range field emission",err)}
  body:=string(p.Compiler.files["src/go/main.rs"])
  if len(typedIRImmediateFieldReadRow.FindAllStringIndex(body,-1))!=tc.field||
   len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=tc.direct||
   len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(body,-1))!=tc.steps||len(typedIRImmediateFieldStoreRow.FindAllStringIndex(body,-1))!=tc.stores{
   t.Fatal("different actual field/direct/range row census")
  }
  direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
  if !ok{t.Fatal("missing exact direct predecessor")}
  want,ok:=typedIRImmediateSliceRangeReadRuntime(direct)
  if !ok||typedIRManualDigest([]byte(want))!=typedIRImmediateSliceRangeReadV1SHA{
   t.Fatal("missing exact range predecessor")
  }
  if tc.field!=0{want,ok=typedIRImmediateFieldReadRuntime(want);if !ok{t.Fatal("missing exact field/range composition")}}
  if tc.stores!=0{want,ok=typedIRImmediateFieldStoreRuntime(want);if !ok{t.Fatal("missing exact field/range/Store composition")}}
  if string(p.Compiler.files["src/go_memory.rs"])!=want{t.Fatal("different exact range/field runtime")}
 })}
}

func TestTypedIRImmediateFieldReadRangeLiveParity(t *testing.T){
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/immediate-field-range-live",
  func(*testing.T)string{return typedIRImmediateFieldRangeLiveSource},"","13 true true\ntrue\n")
}
