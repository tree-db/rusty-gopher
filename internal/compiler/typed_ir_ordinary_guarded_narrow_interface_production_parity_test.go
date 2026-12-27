package compiler

import "testing"

// A fresh ordinary whole-command witness, unrelated to the source
// diagnostic fixture. No owned resource, hand adapter or cursor lease.
func TestTypedIROrdinaryGuardedNarrowInterfaceProductionParity(t *testing.T) {
    source:=`package main
type Stopped uint8
func (Stopped) Error() string { return "stopped" }
type View interface { Value() int }
type Internal interface { View; Extra() int }
type Provider struct { base int; minus bool }
type Plus struct { source *Provider; delta int }
type Minus struct { source *Provider; delta int }
func (v *Plus) Value() int { return v.source.base+v.delta }
func (v *Minus) Value() int { return v.source.base-v.delta }
func (v *Plus) Extra() int { return v.delta }
func (v *Minus) Extra() int { return -v.delta }
func (p *Provider) Select(delta int) Internal {
    if p.minus { return &Minus{source:p,delta:delta} }
    return &Plus{source:p,delta:delta}
}
type Handle struct { closed bool; provider *Provider }
func (h *Handle) Open(delta int)(View,error) {
    if h==nil||h.closed { return nil,Stopped(9) }
    return h.provider.Select(delta),nil
}
func main(){
    left:=&Handle{provider:&Provider{base:11}}
    right:=&Handle{provider:&Provider{base:30,minus:true}}
    a,e:=left.Open(2)
    if a!=nil&&e==nil {
        av:=a.Value()
        if av==13 { println("left",av) }
    }
    b,e:=right.Open(7)
    if b!=nil&&e==nil {
        bv:=b.Value()
        if bv==23 { println("right",bv) }
    }
    left.provider.base=100
    if a!=nil&&b!=nil {
        av,bv:=a.Value(),b.Value()
        if av==102&&bv==23 { println("distinct owners",av,bv) }
    }
    left.closed=true
    c,e:=left.Open(12)
    if c==nil&&e==Stopped(9) { println("closed",true,true) }
    var absent *Handle
    c,e=absent.Open(1)
    if c==nil&&e==Stopped(9) { println("nil owner",true,true) }
}
`
    // Every row is conditional on its independently computed expected
    // value. The helper requires all five rows in native Go and exact
    // matching Go-free Rust debug/release stdout, stderr and exit.
    typedIRNumericProductionParity(t,"example.test/guarded-narrow-interface-witness",source,5)
}
