package compiler

import "strings"

// The additional growth source read is independently derived only from
// the exact ordinary raw destination-only asset. It does not nominate
// another source operation, broaden the selected int append rows, or alter
// the previously qualified nonraw variants. No backing reference escapes.
func typedIRFreshGrowthSourceReadRuntime(before string) (string, bool) {
    if len(before)!=31528||typedIRManualDigest([]byte(before))!=typedIRFreshGrowthRawDestinationRuntimeSHA||
       strings.Contains(before,"growth_source_value")||
       strings.Count(before,typedIRFreshGrowthNewMethod)!=1||strings.Count(before,typedIRFreshGrowthOldMethod)!=1{
        return "",false
    }
    const traitOld = `trait SliceBacking<T: 'static> {
    fn element(&self, index: usize) -> Place<T>;
`
    const traitNew = traitOld+`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        self.element(index).load()
    }
`
    const vecOld = `impl<T: 'static> SliceBacking<T> for VecBacking<T> {
    fn element(&self, index: usize) -> Place<T> {
        self.slot.element(index, |v, i| &v[i], |v, i| &mut v[i])
    }

`
    const vecNew = vecOld+`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        let mut result = None;
        self.slot.location.read(&mut |values| {
            result = Some(values[index].clone());
        });
        result.expect("location read did not produce a value")
    }

`
    const backingOld = `    fn backing_element(&self, index: usize) -> Place<T> {
        debug_assert!(index < self.cap);
        self.backing
            .as_ref()
            .expect("missing slice backing")
            .element(self.offset + index)
    }

`
    const backingNew = backingOld+`    fn growth_source_value(&self, index: usize) -> T where T: Clone {
        debug_assert!(index < self.cap);
        self.backing
            .as_ref()
            .expect("missing slice backing")
            .growth_source_value(self.offset + index)
    }

`
    const loadOld = "                let mut value = Some(self.backing_element(i).load());\n"
    const loadNew = "                let mut value = Some(self.growth_source_value(i));\n"
    // Exact selected method owner: no old ordinary append, spare branch,
    // arbitrary slice read, or pointer/array projection acquires authority.
    if strings.Count(before,loadOld)!=1||strings.Count(typedIRFreshGrowthNewMethod,loadOld)!=1{return "",false}
    changes:=[]struct{old,next string}{{traitOld,traitNew},{vecOld,vecNew},{backingOld,backingNew},{loadOld,loadNew}}
    after:=before
    for _,row:=range changes{
        if strings.Count(after,row.old)!=1||strings.Count(after,row.next)!=0{return "",false}
        after=strings.Replace(after,row.old,row.next,1)
    }
    if len(after)!=32177||typedIRManualDigest([]byte(after))!=typedIRFreshGrowthRawRuntimeSHA||
       strings.Count(after,typedIRFreshGrowthOldMethod)!=1||
       strings.Count(after,strings.Replace(typedIRFreshGrowthNewMethod,loadOld,loadNew,1))!=1{return "",false}
    inverse:=after
    for j:=len(changes)-1;j>=0;j--{
        row:=changes[j]
        if strings.Count(inverse,row.next)!=1{return "",false}
        inverse=strings.Replace(inverse,row.next,row.old,1)
    }
    return after,inverse==before
}
