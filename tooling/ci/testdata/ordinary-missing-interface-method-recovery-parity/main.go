package main

type Need interface{ Missing() }
type privateNeed interface{ local() }

func observe(label string) {
 v := recover()
 if v == nil { panic("missing interface assertion panic") }
 println(label, v.(error).Error())
}

func exported() {
 defer observe("exported")
 var v any = 17
 println(v.(Need))
}
func private() {
 defer observe("private")
 var v any = "word"
 println(v.(privateNeed))
}
func main() {
 exported()
 private()
 println("continued")
}
