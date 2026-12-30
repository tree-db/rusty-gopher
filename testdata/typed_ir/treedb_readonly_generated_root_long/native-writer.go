package writerfixture

// Authored qualification-only long fixture. Unlike the old exact original597
// writer extraction, this deliberately uses a new independent input map.
import (
 "bytes"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "testing"

 treedb "treedb.dev"
)
type longReferenceRow struct { KeyHex string; ValueHex string; Nil bool }
type longReference struct { Schema string; InitialSets int; Deletes int; Live int; Empty int; Rows []longReferenceRow }
func longFixturePath(t *testing.T,name string)string{
 t.Helper();p:=os.Getenv(name)
 if !filepath.IsAbs(p)||filepath.Clean(p)!=p {t.Fatal("noncanonical fixture path",name)}
 actual,err:=filepath.EvalSymlinks(filepath.Dir(p));if err!=nil||actual!=filepath.Dir(p){t.Fatal("nonphysical fixture parent",name,err)}
 return p
}
func longFixtureKey(sector string,i int)string{return "long/"+sector+"/"+strings.Repeat("p",192)+"/"+fmt.Sprintf("%04d",2*i)}
func TestFreezeAuthoredLong381(t *testing.T){
 dir:=longFixturePath(t,"TREEDB_LONG_DB_DIR");dest:=longFixturePath(t,"TREEDB_LONG_REFERENCE")
 di,err:=os.Lstat(dir);if err!=nil||!di.IsDir()||di.Mode()&os.ModeSymlink!=0{t.Fatal("not physical private DB directory",err)}
 entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=0{t.Fatal("not fresh empty DB directory",err)}
 rel,err:=filepath.Rel(dir,dest);if err!=nil||rel=="."||(rel!=".."&&!strings.HasPrefix(rel,".."+string(filepath.Separator))){t.Fatal("reference inside database")}
 if _,err=os.Lstat(dest);!os.IsNotExist(err){t.Fatal("reference not fresh",err)}
 opts:=treedb.OptionsFor(treedb.ProfileNoWALFast,dir)
 opts.ValueLog.PointerThreshold=64
 db,err:=treedb.Open(opts);if err!=nil{t.Fatal(err)}
 expected:=map[string][]byte{}
 for s,sector:=range []string{"A","B","C"}{
  for i:=0;i<128;i++{
   k:=longFixtureKey(sector,i);if len(k)!=204{t.Fatal("key length")}
   var value []byte
   switch i%4{
   case 0:value=[]byte(fmt.Sprintf("inline-%d-%d",s,i))
   case 1:value=bytes.Repeat([]byte(fmt.Sprintf("compressible-%d-%04d|",s,i)),20)
   case 2:value=make([]byte,512);for j:=range value{value[j]=byte((i*31+j*17+s*7)&255)}
   case 3:value=[]byte{}
   }
   if _,exists:=expected[k];exists||value==nil{t.Fatal("duplicate key/nil value")}
   if err=db.Set([]byte(k),value);err!=nil{t.Fatal(err)}
   expected[k]=value
  }
 }
 if len(expected)!=384{t.Fatal("different initial map")}
 for _,k:=range []string{longFixtureKey("A",5),longFixtureKey("B",42),longFixtureKey("C",127)}{
  if _,exists:=expected[k];!exists{t.Fatal("missing delete candidate")}
  if err=db.Delete([]byte(k));err!=nil{t.Fatal(err)}
  delete(expected,k)
 }
 if err=db.Checkpoint();err!=nil{t.Fatal(err)}
 if err=db.Close();err!=nil{t.Fatal(err)}
 keys:=make([]string,0,len(expected));for k:=range expected{keys=append(keys,k)};sort.Strings(keys)
 out:=longReference{Schema:"TREEDB_AUTHORED_LONG381_REFERENCE_V1",InitialSets:384,Deletes:3,Live:len(keys)}
 for _,k:=range keys{v:=expected[k];if v==nil{t.Fatal("nil live reference")};if len(v)==0{out.Empty++};out.Rows=append(out.Rows,longReferenceRow{hex.EncodeToString([]byte(k)),hex.EncodeToString(v),v==nil})}
 if out.Live!=381||out.Empty!=95{t.Fatal("reference census",out.Live,out.Empty)}
 raw,err:=json.Marshal(out);if err!=nil{t.Fatal(err)}
 f,err:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
 if _,err=f.Write(append(raw,'\n'));err!=nil{f.Close();t.Fatal(err)}
 if err=f.Sync();err!=nil{f.Close();t.Fatal(err)}
 if err=f.Close();err!=nil{t.Fatal(err)}
}
