package compiler

import (
 "strings"
 "testing"
)

// Independent byte inverse of the three private additions and one selected
// read row. The old destination-only derivation and literal-aware final
// contact tests deliberately continue validating the prior exact asset.
func typedIRFreshGrowthTestDestinationOnlyAsset(t *testing.T, asset string) string {
 t.Helper()
 if !strings.Contains(asset,"growth_source_value") {
  return asset
 }
 if len(asset)!=32177||typedIRManualDigest([]byte(asset))!="757eab2810bb7e7c35255c20c39d55c1d013574c4c99a965a5479ff693344d8b"{
  t.Fatal("different actual raw source-read runtime")
 }
 for _,addition:=range []string{
`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        self.element(index).load()
    }
`,
`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        let mut result = None;
        self.slot.location.read(&mut |values| {
            result = Some(values[index].clone());
        });
        result.expect("location read did not produce a value")
    }

`,
`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        debug_assert!(index < self.cap);
        self.backing
            .as_ref()
            .expect("missing slice backing")
            .growth_source_value(self.offset + index)
    }

`,
 } {
  if strings.Count(asset,addition)!=1{t.Fatal("different exact additional source read contact")}
  asset=strings.Replace(asset,addition,"",1)
 }
 const newer="                let mut value = Some(self.growth_source_value(i));\n"
 const older="                let mut value = Some(self.backing_element(i).load());\n"
 if strings.Count(asset,newer)!=1||strings.Contains(asset,older){t.Fatal("different sole source read inverse")}
 asset=strings.Replace(asset,newer,older,1)
 if len(asset)!=31528||typedIRManualDigest([]byte(asset))!="495d1f2172a3cadde09df98cbc3c8a96ce2009dffa03e4ee240f02f04c53fcbf"||
  strings.Contains(asset,"growth_source_value")||strings.Count(asset,typedIRFreshGrowthNewMethod)!=1{
  t.Fatal("different exact old destination-only bytes")
 }
 return asset
}

func TestTypedIRFreshGrowthSourceReadExactRawOnlyAsset(t *testing.T) {
 actual,ok:=typedIRFreshGrowthRuntime(genericMemoryRuntime)
 if !ok{t.Fatal("actual raw runtime did not derive")}
 old:=typedIRFreshGrowthTestDestinationOnlyAsset(t,actual)
 if old==actual||strings.Replace(old,typedIRFreshGrowthNewMethod,"",1)!=genericMemoryRuntime{
  t.Fatal("different original raw asset")
 }
 restored,ok:=typedIRFreshGrowthSourceReadRuntime(old)
 if !ok||restored!=actual{t.Fatal("exact independent complete runtime rejoin")}
 for _,changed:=range []string{
  genericMemoryRuntime,old+"\n",actual,strings.Replace(old,"Some(self.backing_element(i).load())","Some(self.backing_element(0).load())",1),strings.Replace(old,"            .element(self.offset + index)","            .element(self.offset)",1),
 }{
  if _,ok:=typedIRFreshGrowthSourceReadRuntime(changed);ok{t.Fatal("unproved source-read runtime predecessor")}
 }
 // Earlier independently authenticated nonraw assets keep the original
 // destination-only derivation, exactly and with no new helper contacts.
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
 if !ok{t.Fatal("missing independently qualified direct slice owner")}
 projected,ok:=typedIRProjectedArrayRuntime(genericMemoryRuntime)
 if !ok{t.Fatal("missing independently qualified projected array owner")}
 for _,base:=range []string{direct,projected}{
  asset,ok:=typedIRFreshGrowthRuntime(base)
  if !ok||strings.Contains(asset,"growth_source_value")||
   strings.Replace(asset,typedIRFreshGrowthNewMethod,"",1)!=base||strings.Count(asset,typedIRFreshGrowthNewMethod)!=1{
   t.Fatal("nonraw predecessor acquired the source-read variant")
  }
  if _,ok:=typedIRFreshGrowthSourceReadRuntime(asset);ok{t.Fatal("nonraw destination-only asset acquired raw source-read variant")}
 }
}
