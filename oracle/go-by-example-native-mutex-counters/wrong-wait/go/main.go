
package main
import ( out "fmt"; std "sync" )
type Box struct {
 table map[string]int
 guard std.Mutex
}
func (p *Box) raise(k string) {
 p.guard.Lock()
 defer p.guard.Unlock()
 p.table[k]++
}
func main() {
 store:=Box{table:map[string]int{"a":9223372036854775807,"repeat":-4}}
 var all std.WaitGroup
 multiply:=func(label string, count int) { for range count { store.raise(label) } }
 all.Go(func(){multiply("a",2)})
 all.Go(func(){multiply("repeat",3)})
 all.Go(func(){multiply("repeat",5)})
 all.Go(func(){multiply("new",7)})
 all.Go(func(){multiply("omitted",0)})
 all.Go(func(){multiply("\xff",2)})
 var alternate std.WaitGroup; alternate.Wait()
 out.Println(store.table)
}
