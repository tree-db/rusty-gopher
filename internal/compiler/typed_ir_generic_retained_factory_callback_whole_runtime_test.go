package compiler

import (
	"bytes"
	"testing"
)

// An independent ordinary program, not an adapted donor.  Preserve the
// actual source-admitted generic factory, interface, captured callback and
// map backing; the fresh native oracle and both generated Rust builds are
// mandatory runtime qualification.
func TestTypedIRGenericRetainedFactoryCallbackWholeRuntime(t *testing.T) {
	const module = "example.test/generic-factory-callback"
	const mod = "module example.test/generic-factory-callback\n\ngo 1.23\n"
	const program = `package main

type Store[V any] interface {
	Put(V)
	Each(func(V))
}

type Cell[V any] struct {
	first, second V
	count int
}

func (c *Cell[V]) Put(v V) {
	if c.count == 0 {
		c.first = v
	} else {
		c.second = v
	}
	c.count++
}

func (c *Cell[V]) Each(fn func(V)) {
	if c.count > 0 {
		fn(c.first)
	}
	if c.count > 1 {
		fn(c.second)
	}
}

type Registry[K comparable, V any] interface {
	Put(K, V)
	Each(K, func(K, V))
}

type RegistryImpl[K comparable, V any, C Store[V]] struct {
	stores map[K]C
	create func() C
}

func New[K comparable, V any, C Store[V]](factory func() C) Registry[K, V] {
	return &RegistryImpl[K,V,C]{stores: make(map[K]C), create: factory}
}

func (r *RegistryImpl[K,V,C]) Put(k K, v V) {
	c, ok := r.stores[k]
	if !ok {
		c = r.create()
		r.stores[k] = c
	}
	c.Put(v)
}

func (r *RegistryImpl[K,V,C]) Each(k K, fn func(K,V)) {
	c, ok := r.stores[k]
	if ok {
		c.Each(func(v V) {
			fn(k,v)
		})
	}
}

func main() {
	hits := 0
	seed := 3
	r := New[string,int,*Cell[int]](func() *Cell[int] {
		hits++
		return &Cell[int]{first: seed, count: 1}
	})
	alias := r
	seed = 7
	alias.Put("left", 11)
	seed = 13
	r.Put("right", 17)
	total := 0
	r.Each("left", func(k string, v int) {
		println(k,v)
		total += v
	})
	alias.Each("right", func(k string, v int) {
		println(k,v)
		total += v
	})
	r.Each("absent", func(k string,v int) { println("unexpected",k,v) })
	println(hits,total)

	word := "initial"
	s := New[int,string,*Cell[string]](func() *Cell[string] {
		return &Cell[string]{first: word,count: 1}
	})
	word = "live"
	s.Put(4,"added")
	word = "later"
	s.Each(4,func(k int,v string) {println(k,v)})
}
`
	if len(program) != 1627 || typedIRManualDigest([]byte(program)) != "678c6acb8bcfc4323a024fc705daed7d9f3dd96d6b86b2cfe06f44549c0c9372" ||
		len(mod) != 54 || typedIRManualDigest([]byte(mod)) != "c799e852f068446dd9505fd46dd24e7390b48bb005aac7e3c53da968efff52f7" {
		t.Fatal("different exact source-admitted factory and callback program")
	}
	typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
		layout: "readable", source: map[string]string{"go.mod": mod, "main.go": program},
		aliases: map[string]string{module: "generic_factory_callback"},
		packages: map[string]string{"main.go": module},
		expectedStderr: "left 7\nleft 11\nright 13\nright 17\n2 48\n4 live\n4 added\n",
		verifySources: func(t *testing.T, readFile func(string,string) []byte, plain, readable string) {
			t.Helper()
			for _, dir := range []string{plain, readable} {
				main := readFile(dir, "src/go/main.rs")
				// Constructor closures and their actual indirect invocations
				// remain ordinary callable values, with map and dynamic
				// interface storage; these are domain markers, not fixed
				// incidental local symbol names or full Rust byte digests.
				for _, marker := range [][]byte{
					[]byte("crate::go_callable::Func::new(move |"),
					[]byte(".call_or("),
					[]byte("crate::go_map::Map<"),
					[]byte("BoxBuilder"),
				} {
					if !bytes.Contains(main, marker) {
						t.Fatalf("actual generic factory/callback counterpart missing %q", marker)
					}
				}
			}
		},
	})
}
