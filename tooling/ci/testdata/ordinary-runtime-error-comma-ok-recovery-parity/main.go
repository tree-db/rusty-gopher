package main

import "runtime"

func guarded(label string) {
 v := recover()
 if v == nil {
  println(label, "nil")
  return
 }
 e, ok := v.(runtime.Error)
 if !ok {
  println(label, "not-runtime-error")
  return
 }
 println(label, e.Error())
}

func direct(label string) {
 v := recover()
 e, ok := v.(runtime.Error)
 if ok {
  println(label, e.Error())
 } else {
  println(label, "false")
 }
}

func guardDivide() { defer guarded("guard-div"); var zero int; println(7 / zero) }
func guardString() { defer guarded("guard-string"); panic("ordinary") }
func guardNormal() { defer guarded("guard-normal") }

func directDivide() { defer direct("direct-div"); var zero int; println(9 / zero) }
func directString() { defer direct("direct-string"); panic("other ordinary") }
func directNormal() { defer direct("direct-normal") }

func main() {
 guardDivide()
 guardString()
 guardNormal()
 directDivide()
 directString()
 directNormal()
 println("continued")
}
