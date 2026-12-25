package compiler

import(
 "bytes"
 "fmt"
 "io"
 "testing"
)

func TestTypedIRArchivedResourceForeignObjectMetadata(t *testing.T){
    var bounded typedIRArchivedResourceBoundedOutput
    if _,ok:=any(&bounded).(io.ReaderFrom);ok{t.Fatal("unbounded os/exec ReaderFrom bypass")}
    if _,err:=bounded.Write(make([]byte,4<<20));err!=nil{t.Fatal(err)}
    if n,err:=bounded.Write([]byte{0});n!=0||err==nil||bounded.Len()!=4<<20{t.Fatal("unbounded assembly symbol output")}
    // Pure boundary controls: exact 16-byte Go driver member names,
    // complete ar roster, padding and no hidden extra archive member.
    build:=func(entries ...string)[]byte{
        var b bytes.Buffer;b.WriteString("!<arch>\n")
        for _,name:=range entries{
            fmt.Fprintf(&b,"%-16s%-12d%-6d%-6d%-8o%-10d`\n",name,0,0,0,0644,3)
            b.WriteString("abc");b.WriteByte(0)
        }
        return b.Bytes()
    }
    valid:=build("__.PKGDEF","_go_.o","foreign_amd64.o")
    got,err:=typedIRArchivedResourceAssemblyMembers(valid,[]string{"foreign_amd64.s"})
    if err!=nil||len(got)!=3||string(got["foreign_amd64.o"])!="abc"{t.Fatalf("different bounded Go archive roster: %v",err)}
    for _,bad:=range [][]byte{build("__.PKGDEF","_go_.o","extra.o"),build("__.PKGDEF","_go_.o","foreign_amd64.o","extra.o"),
        build("__.PKGDEF","_go_.o","foreign_amd64.o","foreign_amd64.o"),valid[:len(valid)-1]}{
        if _,err:=typedIRArchivedResourceAssemblyMembers(bad,[]string{"foreign_amd64.s"});err==nil{t.Fatal("unproved assembly object archive admitted")}
    }
    if _,err:=typedIRArchivedResourceAssemblyMembers(valid,[]string{"abcdefghijklmnopX.s","abcdefghijklmnopY.s"});err==nil{
        t.Fatal("truncated Go driver archive member collision admitted")
    }
    good:=[]byte("       0 T example.test/foreign.Dormant\n       0 r valueTable<1>\n         U runtime.morestack_noctxt\n         U \n")
    symbols,err:=typedIRArchivedResourceParseNM(good,"example.test/foreign")
    if err!=nil||len(symbols)!=4||symbols[3].Code!="U"||symbols[3].Name!=""{t.Fatalf("different named object source custody: %v",err)}
    for _,bad:=range []string{
        "       0 T elsewhere.Dormant\n","       0 T example.test/foreign.init\n",
        "       0 T example.test/foreign..inittask\n",
        "       0 D example.test/foreign.Seed\n","       0 R table\n",
        "       0 r notStatic\n","       0 ? elsewhere\n",
        "       0 T example.test/foreign.Dormant\n       0 T example.test/foreign.Dormant\n",
    }{
        if _,err:=typedIRArchivedResourceParseNM([]byte(bad),"example.test/foreign");err==nil{t.Fatalf("unknown/implicit foreign linkage admitted: %q",bad)}
    }
    if typedIRArchivedResourceObjectPrefix("example.test/final.part")!="example.test/final%2epart"{
        t.Fatal("different actual pinned Go symbol prefix spelling")
    }
}
