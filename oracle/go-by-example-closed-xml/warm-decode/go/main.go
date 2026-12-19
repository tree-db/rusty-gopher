
package main
import ( wire "encoding/xml"; show "fmt" )
type Entry struct {
 XMLName wire.Name `xml:"spec"`
 Seq int `xml:"counter,attr"`
 Label string `xml:"label"`
 Items []string `xml:"value"`
}
func (e Entry) String() string {
 return show.Sprintf("Label=%v count=%v list=%v %%",e.Label,e.Seq,e.Items)
}
func main(){
 left:=&Entry{Seq: -9223372036854775808,Label:"<&\"'\r\n\t\xff\x00\U0001F343"}
 left.Items=[]string{"a&b","","x\u0001y"}
 before,_:=wire.MarshalIndent(left,"","")
 show.Println(string(before))
 show.Println(wire.Header + string(before))
 var fresh Entry; fresh.Label="warm"
 if o:=wire.Unmarshal(before,&fresh);o!=nil { panic(o) }
 show.Println(fresh)
 right:=&Entry{Seq: 9223372036854775807,Label:"other"}
 right.Items=[]string{"\U0001F642"}
 type Pair struct {
  XMLName wire.Name `xml:"pair"`
  Rows []*Entry `xml:"middle>line>spec"`
 }
 nest:=&Pair{}
 nest.Rows=[]*Entry{left,right}
 left.Label="late<&"
 before,_=wire.MarshalIndent(nest,"\t","  ")
 show.Println(string(before))
}
