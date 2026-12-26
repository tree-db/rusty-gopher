package compiler

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A readable local template is owned by one emitted IR function. Each use of
// local() issues a distinct typed identifier hole. This is not a textual name
// substitution: all ordinary Rust text is copied exactly, regardless of its
// spelling, and only these registered occurrences can be interpolated.
type typedIRReadableLocalTemplate struct {
	owner *IRFunction
	issued []IRSymbolID
	badOwner bool
	staticNames map[string]bool // immutable actual package set, not per-function copy
}

const readableLocalFramePrefix = "rg_local:"

func (t *typedIRReadableLocalTemplate) issue(fn *IRFunction, id IRSymbolID) string {
	if t.owner == nil || fn != t.owner || id == 0 {
		t.badOwner = true
	}
	t.issued = append(t.issued, id)
	return fmt.Sprintf("\x00%s%d:%d\x00", readableLocalFramePrefix, len(t.issued), id)
}

func readableLocalIdentifierByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func readableLocalIdentifierStart(c byte) bool {
	return readableLocalIdentifierByte(c) && !(c >= '0' && c <= '9')
}

// Reserve all identifier-like words in literal template text. Scanning words
// inside strings and comments as well only over-reserves names; it cannot
// introduce capture (notably, Rust format strings can capture bare names).
func readableLocalReserve(text string, reserved map[string]bool) {
	for i := 0; i < len(text); {
		if !readableLocalIdentifierStart(text[i]) {
			i++
			continue
		}
		start := i
		i++
		for i < len(text) && readableLocalIdentifierByte(text[i]) {
			i++
		}
		reserved[text[start:i]] = true
	}
}

// The narrow lexical guard only distinguishes Rust non-code tokens from code
// so an issued identifier hole cannot occur inside a literal or comment. The
// input is compiler-authored ordinary Rust, not an arbitrary Rust formatter.
// Unknown/malformed quotation or comment boundaries fail closed.
func readableLocalNonCodeToken(text string, i int) (int, bool, error) {
	if strings.HasPrefix(text[i:], "//") {
		end := strings.IndexByte(text[i:], '\n')
		if end < 0 { return len(text), true, nil }
		return i+end, true, nil
	}
	if strings.HasPrefix(text[i:], "/*") {
		depth,j := 1,i+2
		for j<len(text) {
			if strings.HasPrefix(text[j:], "/*") { depth++;j+=2;continue }
			if strings.HasPrefix(text[j:], "*/") {
				depth--;j+=2
				if depth==0{return j,true,nil}
				continue
			}
			j++
		}
		return 0,true,fmt.Errorf("unclosed Rust template block comment")
	}
	// Includes br and cr raw strings: their prefix byte is traversed as
	// ordinary code, and the 'r' introduces the raw string boundary.
	if text[i]=='r' {
		j:=i+1
		for j<len(text)&&text[j]=='#'{j++}
		if j<len(text)&&text[j]=='"' {
			endToken:="\""+strings.Repeat("#",j-i-1)
			at:=strings.Index(text[j+1:],endToken)
			if at<0{return 0,true,fmt.Errorf("unclosed Rust template raw string")}
			return j+1+at+len(endToken),true,nil
		}
	}
	if text[i]=='"' {
		for j:=i+1;j<len(text);j++{
			if text[j]=='\\' {j++;continue}
			if text[j]=='"'{return j+1,true,nil}
		}
		return 0,true,fmt.Errorf("unclosed Rust template quoted string")
	}
	if text[i]=='\'' {
		// Either a single scalar/escape character, or an identifier-shaped
		// lifetime/label. We need not parse its value, just its boundary.
		j:=i+1
		if j>=len(text){return 0,true,fmt.Errorf("incomplete Rust template apostrophe")}
		if text[j]=='\\'{
			j++
			if j>=len(text){return 0,true,fmt.Errorf("incomplete Rust template character escape")}
			switch text[j]{
			case 'x':j+=3
			case 'u':
				if j+1>=len(text)||text[j+1]!='{'{return 0,true,fmt.Errorf("malformed Rust template scalar escape")}
				end:=strings.IndexByte(text[j+2:],'}')
				if end<0{return 0,true,fmt.Errorf("unclosed Rust template scalar escape")}
				j=j+2+end+1
			default:j++
			}
			if j>=len(text)||text[j]!='\''{return 0,true,fmt.Errorf("unclosed Rust template character escape")}
			return j+1,true,nil
		}
		r,n:=utf8.DecodeRuneInString(text[j:])
		if r==utf8.RuneError&&n==1{return 0,true,fmt.Errorf("invalid Rust template character")}
		if j+n<len(text)&&text[j+n]=='\''{return j+n+1,true,nil}
		if r=='_'||unicode.IsLetter(r){return i+1,false,nil}
		return 0,true,fmt.Errorf("unknown Rust template apostrophe boundary")
	}
	return i,false,nil
}

// Only compiler-authored byte/C strings, character literals and comments
// are proven inert with respect to Rust's implicit format capture. Ordinary
// and raw string literals remain conservative hard reservations.
func readableLocalProvenDataToken(text string,i int)bool{
	if strings.HasPrefix(text[i:],"//")||strings.HasPrefix(text[i:],"/*")||text[i]=='\''{
		return true
	}
	if text[i]!='"'&&text[i]!='r'{return false}
	if i==0||(text[i-1]!='b'&&text[i-1]!='c'){return false}
	return i==1||(!readableLocalIdentifierByte(text[i-2])&&text[i-2]<128)
}

func readableLocalRawControl(text string) bool {
	for i:=0;i<len(text);i++{
		c:=text[i]
		if c<32&&c!='\n'&&c!='\r'&&c!='\t'||c==127{return true}
	}
	return false
}

func readableLocalCanonicalUint(s string,bits int)(uint64,error){
	n,err:=strconv.ParseUint(s,10,bits)
	if err!=nil||n==0||strconv.FormatUint(n,10)!=s{
		return 0,fmt.Errorf("noncanonical readable local frame number")
	}
	return n,nil
}

// Rust rejects a local binding that shadows a module static, even if the
// current function never references that static. Prepare the actual checked
// package reservation once, before any function is emitted; each function
// consults its shared read-only set in constant time.
type typedIRReadableStaticSet struct {
	names map[string]bool
}
type typedIRReadableStaticNames struct {
	program *IRProgram
	packages map[IRPackageID]*typedIRReadableStaticSet
	fileOwners map[IRFileID]IRPackageID
}
func prepareTypedIRReadableStaticNames(p *IRProgram)(*typedIRReadableStaticNames,error){
	if p==nil||len(p.Packages)<=1{return nil,fmt.Errorf("readable local template has no actual packages")}
	out:=&typedIRReadableStaticNames{program:p,packages:make(map[IRPackageID]*typedIRReadableStaticSet),fileOwners:make(map[IRFileID]IRPackageID)}
	for index:=1;index<len(p.Packages);index++{
		pkg:=p.Packages[index]
		if pkg.ID!=IRPackageID(index)||pkg.Source==nil||pkg.Source.Type==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID{
			return nil,fmt.Errorf("readable local template package identity differs")
		}
		out.packages[pkg.ID]=&typedIRReadableStaticSet{names:make(map[string]bool)}
		for _,fid:=range pkg.Files{
			if fid==0||int(fid)>=len(p.Files)||p.Files[fid].ID!=fid||p.Files[fid].Package!=pkg.ID||out.fileOwners[fid]!=0{
				return nil,fmt.Errorf("readable local template package file identity differs")
			}
			out.fileOwners[fid]=pkg.ID
		}
	}
	e:=irRustEmitter{p:p}
	for index:=1;index<len(p.Packages);index++{
		pkg:=p.Packages[index]
		names:=out.packages[pkg.ID].names
		for _,id:=range pkg.Globals{
			if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil,fmt.Errorf("readable local template global identity differs")}
			s:=p.Symbols[id]
			// Exactly the ordinary module-global emission boundary. Blank
			// declarations or source rows without an emitted owner file
			// contribute no Rust static. Reserve all actual package files.
			if s.Name=="_"||out.fileOwners[s.Span.File]!=pkg.ID{continue}
			if s.Kind!=IRSymbolVar||!s.Global||s.External||s.Package!=pkg.ID{
				return nil,fmt.Errorf("readable local template global is not an actual package static")
			}
			names[e.unqualified(id)]=true
		}
	}
	return out,nil
}
func(s *typedIRReadableStaticNames) forFunction(p *IRProgram,fn *IRFunction)(*typedIRReadableStaticSet,error){
	if s==nil||s.program!=p||fn==nil||fn.Package==0||s.fileOwners[fn.File]!=fn.Package{
		return nil,fmt.Errorf("readable local template function file is not an emitted package file")
	}
	set:=s.packages[fn.Package]
	if set==nil{return nil,fmt.Errorf("readable local template function has no actual package static set")}
	return set,nil
}

func (t *typedIRReadableLocalTemplate) finish(p *IRProgram, fn *IRFunction, body string) (string,error) {
	if p==nil||t==nil||t.owner==nil||t.badOwner||t.owner!=fn{
		return "",fmt.Errorf("readable local template owner differs from actual emitted function")
	}
	type part struct {text string; id IRSymbolID}
	var parts []part
	reserved:=make(map[string]bool)
	softDataWords:=make(map[string]bool)
	seen:=make([]bool,len(t.issued))
	bindingSeen:=make(map[IRSymbolID]bool)
	appendText:=func(text string) error{
		if readableLocalRawControl(text){return fmt.Errorf("raw control byte in readable local template text")}
		parts=append(parts,part{text:text})
		return nil
	}
	start,reserveStart:=0,0
	literalEnd:=-1
	for i:=0;i<len(body);{
		if body[i]!=0{
			end,handled,err:=readableLocalNonCodeToken(body,i)
			if err!=nil{return "",err}
			if handled{
				if strings.IndexByte(body[i:end],0)>=0{return "",fmt.Errorf("readable local frame in Rust literal or comment")}
				// Non-code tokens starting with slash are comments; all
				// other handled tokens are actual character/string literals.
				// A following bare identifier could be folded into the
				// literal's suffix when the frame delimiters disappear.
				if body[i]!='/'{literalEnd=end}
				readableLocalReserve(body[reserveStart:i],reserved)
				if readableLocalProvenDataToken(body,i){readableLocalReserve(body[i:end],softDataWords)}else{readableLocalReserve(body[i:end],reserved)}
				i,reserveStart=end,end
			}else{i++}
			continue
		}
		if i==literalEnd{return "",fmt.Errorf("readable local frame would form a Rust literal suffix")}
		if err:=appendText(body[start:i]);err!=nil{return "",err}
		readableLocalReserve(body[reserveStart:i],reserved)
		endOffset:=strings.IndexByte(body[i+1:],0)
		if endOffset<0{return "",fmt.Errorf("unclosed readable local frame")}
		end:=i+1+endOffset
		payload:=body[i+1:end]
		if !strings.HasPrefix(payload,readableLocalFramePrefix){return "",fmt.Errorf("unknown readable local frame")}
		serialText,idText,ok:=strings.Cut(payload[len(readableLocalFramePrefix):],":")
		if !ok{return "",fmt.Errorf("incomplete readable local frame")}
		serial,err:=readableLocalCanonicalUint(serialText,strconv.IntSize)
		if err!=nil{return "",err}
		idNumber,err:=readableLocalCanonicalUint(idText,32)
		if err!=nil{return "",err}
		id:=IRSymbolID(idNumber)
		if serial>uint64(len(t.issued))||t.issued[serial-1]!=id||seen[serial-1]{
			return "",fmt.Errorf("unissued or duplicated readable local occurrence %d",serial)
		}
		// Distinct issued slots cannot touch: their delimiters disappear
		// during final emission, which would concatenate identifier tokens.
		if i>0&&body[i-1]==0||end+1<len(body)&&body[end+1]==0{
			return "",fmt.Errorf("adjacent readable local frames are not separate identifiers")
		}
		// The slot is an identifier token, never a substring of a larger
		// name, a raw identifier, a character literal or a lifetime.
		// Rust 2021 also reserves identifier prefixes immediately followed
		// by a double quote, apostrophe, or hash (e.g. name"literal").
		if i>0&&(readableLocalIdentifierByte(body[i-1])||body[i-1]>=128||body[i-1]=='#'||body[i-1]=='\'')||
			end+1<len(body)&&(readableLocalIdentifierByte(body[end+1])||body[end+1]>=128||body[end+1]=='\''||body[end+1]=='"'||body[end+1]=='#'){
			return "",fmt.Errorf("readable local frame is not a standalone identifier")
		}
		seen[serial-1]=true
		bindingSeen[id]=true
		parts=append(parts,part{id:id})
		i=end+1
		start,reserveStart=i,i
	}
	if err:=appendText(body[start:]);err!=nil{return "",err}
	readableLocalReserve(body[reserveStart:],reserved)
	for _,found:=range seen{if !found{return "",fmt.Errorf("discarded readable local occurrence")}}
	// The planner already blocks every exact legacy fallback for readable
	// allocation. A fallback spelling in proven raw data/comment text
	// alone is not a caller collision; hard code/ordinary string words
	// remain reserved even if the same spelling also occurs in data.
	fallbacks:=make(map[string]bool)
	for _,group:=range [][]IRSymbolID{fn.Captures,{fn.Receiver},fn.Params,fn.Results,fn.Locals}{
		for _,id:=range group{
			if id!=0&&int(id)<len(p.Symbols){fallbacks[fmt.Sprintf("v_%d_%s",id,name(p.Symbols[id].Name))]=true}
		}
	}
	for n:=range softDataWords{if !fallbacks[n]{reserved[n]=true}}
	namesToReserve:=make([]string,0,len(reserved))
	for name:=range reserved{namesToReserve=append(namesToReserve,name)}
	// Local reservations are membership-only: planner binding order is
	// already deterministic, so sorting the keys cannot affect results.
	names,err:=typedIRReadableLocalNamesWithStatics(p,fn,namesToReserve,t.staticNames)
	if err!=nil{return "",err}
	for id:=range names{if !bindingSeen[id]{return "",fmt.Errorf("missing readable local declaration %d",id)}}
	var final strings.Builder
	for _,x:=range parts{
		if x.id==0{final.WriteString(x.text);continue}
		name,ok:=names[x.id]
		if !ok||name==""{return "",fmt.Errorf("readable local frame is not an actual function binding")}
		final.WriteString(name)
	}
	result:=final.String()
	if readableLocalRawControl(result){return "",fmt.Errorf("raw control byte after readable local interpolation")}
	return result,nil
}
