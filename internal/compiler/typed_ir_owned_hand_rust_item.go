package compiler

// A deliberately narrow Rust source item locator for retained hand custody.
// This is not a Rust parser, macro expander, or type checker. It recognizes
// ASCII lexical tokens, balanced delimiters, comments and string/character
// literals; unsupported token forms or top-level macro invocations refuse.
import (
    "fmt"
    "strings"
    "unicode/utf8"
)

type typedIROwnedHandRustToken struct { text string; start,end,depth int }

func typedIROwnedHandRustTokens(raw []byte)([]typedIROwnedHandRustToken,error){
    fail:=func()([]typedIROwnedHandRustToken,error){return nil,fmt.Errorf("unsupported retained hand Rust lexical item custody")}
    if len(raw)==0||!utf8.Valid(raw){return fail()}
    identStart:=func(c byte)bool{return c=='_'||c>='a'&&c<='z'||c>='A'&&c<='Z'}
    identPart:=func(c byte)bool{return identStart(c)||c>='0'&&c<='9'}
    isSpace:=func(c byte)bool{return c==' '||c=='\t'||c=='\r'||c=='\n'}
    tokens:=[]typedIROwnedHandRustToken{};stack:=[]byte{}
    emit:=func(text string,start,end int){tokens=append(tokens,typedIROwnedHandRustToken{text,start,end,len(stack)})}
    for i:=0;i<len(raw);{
        c:=raw[i]
        if isSpace(c){i++;continue}
        if c=='/'&&i+1<len(raw){
            if raw[i+1]=='/'{i+=2;for i<len(raw)&&raw[i]!='\n'{i++};continue}
            if raw[i+1]=='*'{
                i+=2;level:=1
                for i<len(raw)&&level!=0{
                    if i+1<len(raw)&&raw[i]=='/'&&raw[i+1]=='*'{level++;i+=2;continue}
                    if i+1<len(raw)&&raw[i]=='*'&&raw[i+1]=='/'{level--;i+=2;continue}
                    i++
                }
                if level!=0{return fail()};continue
            }
        }
        start:=i
        // Raw strings (r, br, cr) may contain comments and braces. A
        // single r#identifier is normalized to its actual identifier.
        r:=i
        if (c=='b'||c=='c')&&i+1<len(raw)&&raw[i+1]=='r'{r=i+1}
        if raw[r]=='r'{
            j:=r+1;for j<len(raw)&&raw[j]=='#'{j++}
            if j<len(raw)&&raw[j]=='"'{
                close:="\""+strings.Repeat("#",j-r-1);end:=strings.Index(string(raw[j+1:]),close)
                if end<0{return fail()};i=j+1+end+len(close);emit("<literal>",start,i);continue
            }
            if r==i&&j==i+2&&j<len(raw)&&identStart(raw[j]){
                k:=j+1;for k<len(raw)&&identPart(raw[k]){k++};emit(string(raw[j:k]),i,k);i=k;continue
            }
        }
        if c=='"'{
            i++;closed:=false
            for i<len(raw){if raw[i]=='\\'{i+=2;continue};if raw[i]=='"'{i++;closed=true;break};i++}
            if !closed||i>len(raw){return fail()};emit("<literal>",start,i);continue
        }
        if c=='\''{
            i++;if i>=len(raw){return fail()}
            if identStart(raw[i]){
                j:=i+1;for j<len(raw)&&identPart(raw[j]){j++}
                if j>=len(raw)||raw[j]!='\''{emit("<lifetime>",start,j);i=j;continue}
            }
            closed:=false
            for i<len(raw){if raw[i]=='\\'{i+=2;continue};if raw[i]=='\''{i++;closed=true;break};if raw[i]=='\r'||raw[i]=='\n'{return fail()};i++}
            if !closed||i>len(raw){return fail()};emit("<literal>",start,i);continue
        }
        if identStart(c){
            i++;for i<len(raw)&&identPart(raw[i]){i++};emit(string(raw[start:i]),start,i);continue
        }
        if c>=128||c<32||c==127{return fail()}
        switch c{
        case '{','(','[':
            emit(string(c),i,i+1);stack=append(stack,c)
        case '}',')',']':
            want:=byte('{');if c==')'{want='('};if c==']'{want='['}
            if len(stack)==0||stack[len(stack)-1]!=want{return fail()}
            emit(string(c),i,i+1);stack=stack[:len(stack)-1]
        default:
            if (c=='!'||c=='#')&&len(stack)==0{return fail()}
            emit(string(c),i,i+1)
        }
        i++
    }
    if len(stack)!=0{return fail()}
    return tokens,nil
}

// Locate one directly declared module-scope pub(crate) fn, with no
// attribute on the selected item, using token identity and balanced body
// extent rather than a byte substring. Any other top-level use of the
// selected name (including reexports) is outside this narrow grammar.
func typedIROwnedHandRustItem(raw []byte,name string,present bool)(int,int,error){
    fail:=func()(int,int,error){return 0,0,fmt.Errorf("unsupported exact direct retained hand Rust item %s",name)}
    if !typedIROwnedLifecycleRustIdent(name){return fail()}
    tokens,err:=typedIROwnedHandRustTokens(raw);if err!=nil{return 0,0,err}
    found:=-1
    for i,t:=range tokens{
        if t.depth==0&&t.text=="extern"{return fail()}
        if t.depth==0&&t.text=="use"{
            terminal:=false
            for j:=i+1;j<len(tokens);j++{if tokens[j].text==";"&&tokens[j].depth==0{terminal=true;break};if tokens[j].text=="*"||tokens[j].text==name{return fail()}}
            if !terminal{return fail()}
        }
        if t.depth==0&&t.text==name{
            if found>=0{return fail()};found=i
        }
    }
    if !present{if found>=0{return fail()};return 0,0,nil}
    if found<5||found+1>=len(tokens)||string(raw[tokens[found].start:tokens[found].end])!=name{return fail()}
    i:=found-5
    want:=[]string{"pub","(","crate",")","fn",name,"("}
    for j,v:=range want{if tokens[i+j].text!=v{return fail()}}
    if tokens[i].depth!=0||tokens[found].depth!=0||(i>0&&tokens[i-1].text=="]"){return fail()}
    // The exact direct signature must have a balanced parameter list.
    j:=found+2
    for ;j<len(tokens);j++{if tokens[j].text==")"&&tokens[j].depth==1{break}}
    if j==len(tokens){return fail()}
    // Restricted explicit result type; no where clause, const-generic
    // body, macro, or attribute is accepted as part of the selected item.
    if j+2>=len(tokens)||tokens[j+1].text!="-"||tokens[j+2].text!=">"{return fail()}
    angle:=0;hasResult:=false
    for j+=3;j<len(tokens);j++{
        t:=tokens[j]
        if t.depth!=0{continue}
        if t.text=="where"||t.text==";"||t.text=="fn"||t.text=="pub"||t.text=="="{return fail()}
        if t.text=="<"{angle++;hasResult=true;continue}
        if t.text==">"{angle--;if angle<0{return fail()};continue}
        if t.text=="{"{
            if angle!=0||!hasResult{return fail()}
            for k:=j+1;k<len(tokens);k++{
                if tokens[k].text=="}"&&tokens[k].depth==1{
                    return tokens[i].start,tokens[k].end,nil
                }
            }
            return fail()
        }
        hasResult=true
    }
    return fail()
}
