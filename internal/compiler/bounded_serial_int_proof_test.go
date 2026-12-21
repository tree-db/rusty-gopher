package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
)

type serialIntProofObjects struct {
	entry     *types.Func
	producer  serialIntProducer
	mapper    serialIntMapper
	decls     map[*types.Func]*ast.FuncDecl
	original  *types.Var
	successor *types.Var
}

func newSerialIntProofObjects() serialIntProofObjects {
	pkg := types.NewPackage("example.invalid/serial", "main")
	goInt := types.Typ[types.Int]
	recvChan := types.NewChan(types.RecvOnly, goInt)
	variable := func(name string, typ types.Type) *types.Var {
		return types.NewVar(token.NoPos, pkg, name, typ)
	}
	function := func(name string, params, results *types.Tuple, variadic bool) *types.Func {
		sig := types.NewSignatureType(nil, nil, nil, params, results, variadic)
		return types.NewFunc(token.NoPos, pkg, name, sig)
	}
	entry := function("main", nil, nil, false)
	results := func() *types.Tuple { return types.NewTuple(variable("", recvChan)) }
	source := function("gen", types.NewTuple(variable("args", types.NewSlice(goInt))), results(), true)
	mapper := function("sq", types.NewTuple(variable("in", recvChan)), results(), false)

	// These are abstract compiler proof inputs, not runnable Go or Rust.
	return serialIntProofObjects{
		entry:    entry,
		producer: serialIntProducer{fn: source, values: []int64{2, 3}},
		mapper:   serialIntMapper{fn: mapper, spec: intPipeMapperSpec{value: "value"}},
		decls: map[*types.Func]*ast.FuncDecl{
			entry: {}, source: {}, mapper: {},
		},
		original:  variable("out", recvChan),
		successor: variable("out", recvChan),
	}
}

func TestSerialIntProofUsesObjectIdentityAndExactDrain(t *testing.T) {
	x := newSerialIntProofObjects()
	var proof serialIntPipelineProof
	if !proof.start(x.producer) || !proof.nameTail(x.original) {
		t.Fatal("could not bind proved source")
	}
	if proof.start(x.producer) || proof.moveTail(x.successor) ||
		proof.addMapper(x.mapper) {
		t.Fatal("only the unique named endpoint may move into a mapper")
	}
	if !proof.moveTail(x.original) || !proof.addMapper(x.mapper) ||
		!proof.nameTail(x.successor) || proof.ownsName(x.original) {
		t.Fatal("proof must transfer, not alias, the current endpoint")
	}
	if proof.finish(x.entry, x.decls, serialIntDrainReceives, []*types.Var{x.successor}) != nil ||
		proof.finish(x.entry, x.decls, serialIntDrainReceives, []*types.Var{x.successor, x.original}) != nil ||
		proof.finish(x.entry, x.decls, serialIntDrainReceives, []*types.Var{x.successor, x.successor, x.successor}) != nil {
		t.Fatal("a finished plan requires the complete typed receive ledger")
	}

	plan := proof.finish(x.entry, x.decls, serialIntDrainReceives, []*types.Var{x.successor, x.successor})
	if plan == nil || plan.drain != serialIntDrainReceives || len(plan.mappers) != 1 ||
		len(plan.producer.values) != 2 || proof.moveTail(x.successor) {
		t.Fatal("complete terminal must consume the proof")
	}
}

func TestSerialIntProofSealsRangeWithAllDeclarations(t *testing.T) {
	x := newSerialIntProofObjects()
	var proof serialIntPipelineProof
	if !proof.start(x.producer) || !proof.addMapper(x.mapper) || !proof.addMapper(x.mapper) {
		t.Fatal("a sequential proof may apply the same mapper twice")
	}
	unused := types.NewFunc(token.NoPos, x.entry.Pkg(), "unused", x.entry.Type().(*types.Signature))
	wrong := map[*types.Func]*ast.FuncDecl{x.entry: {}, x.producer.fn: {}, unused: {}}
	if proof.finish(x.entry, wrong, serialIntDrainRange, nil) != nil {
		t.Fatal("equal declaration counts do not establish declaration identity")
	}
	plan := proof.finish(x.entry, x.decls, serialIntDrainRange, nil)
	if plan == nil || plan.drain != serialIntDrainRange || len(plan.mappers) != 2 {
		t.Fatal("typed range consumes the final stage to closure")
	}
}

func TestSerialIntProofStageLimitIsPreEmission(t *testing.T) {
	x := newSerialIntProofObjects()
	var proof serialIntPipelineProof
	if !proof.start(x.producer) {
		t.Fatal("could not construct proved source")
	}
	for i := 1; i < serialIntMaxStages; i++ {
		if !proof.addMapper(x.mapper) {
			t.Fatal("could not extend within the fixed stage limit")
		}
	}
	if proof.addMapper(x.mapper) {
		t.Fatal("the stage limit belongs to the proof, not the emitter")
	}
	plan := proof.finish(x.entry, x.decls, serialIntDrainRange, nil)
	if plan == nil || len(plan.mappers)+1 != serialIntMaxStages {
		t.Fatal("within-limit proof did not preserve all stages")
	}
}
