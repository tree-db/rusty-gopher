//go:build rg_original_recursive_scalar_list

package compiler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

// This source-only gate is not a translated Example run. It asks the
// private production emitter to consume the whole unchanged list.go,
// including the unreachable-from-Example methods, rather than extracting
// or porting only the four obvious operations.
func TestPinnedZyedidiaListCompleteRecursiveProductionBodies(t *testing.T) {
	path := os.Getenv("GO2RUST_PINNED_ZYEDIDIA_LIST_SOURCE")
	if path == "" {
		t.Fatal("set GO2RUST_PINNED_ZYEDIDIA_LIST_SOURCE to the immutable 2777-byte list.go")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(src) != 2777 || fmt.Sprintf("%x", sha256.Sum256(src)) != "8ac7acb0840c86d6d85158b170c3c3df5473a1a491d37270ca297b5715ae7aa4" {
		t.Fatal("list.go does not match upstream fa8e3265198be8ef21f42badd2a087cb042f82f9")
	}
	p, q, ctor := recursiveBodyTestPackage(t, "github.com/zyedidia/generic/list", "Node", "List", "New", string(src))
	got, at := q.prepareRecursiveScalarBodies(p, ctor, "g_new_pinned_int")
	if at != nil || len(got) != 12 {
		t.Fatalf("original constructor and eleven methods required; got %d, rejected %T", len(got), at)
	}
	for _, dir := range []struct{ method, field string }{
		{"Each", "g_Next"}, {"EachNode", "g_Next"}, {"EachReverse", "g_Prev"}, {"EachReverseNode", "g_Prev"},
	} {
		assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, dir.method), "while !", "let _g_graph_arg", "as_deref_mut()", "load_edge", dir.field)
	}
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "PushBack"), "let _g_graph_call_host", "::new_with(|| ProbeNode", "g_Value:", "ProbeOwner::g_PushBackNode")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "PushFront"), "let _g_graph_call_host", "::new_with(|| ProbeNode", "g_Value:", "ProbeOwner::g_PushFrontNode")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "InsertAfter"), "g_Next", "update_edge", "g_Next", "update_edge", "g_Prev", "if !", "load_edge", "g_Next", "update_edge", "g_Prev",
		" else ", "with_mut", "g_Back", "update_edge", "g_Next", "return ")
	assertRecursiveBodyOrder(t, bodyForRecursiveTest(t, got, "Remove"), "if !", "g_Next", "g_Prev", "update_edge", "g_Prev", " else ", "g_Back",
		"if !", "g_Prev", "g_Next", "update_edge", "g_Next", " else ", "g_Front")
}
