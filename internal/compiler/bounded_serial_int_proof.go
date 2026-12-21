package compiler

import (
	"go/ast"
	"go/types"
	"slices"
)

const (
	serialIntMaxStages = 8
	serialIntMaxItems  = 4096
)

type serialIntProducer struct {
	fn       *types.Func
	capacity int64
	values   []int64
}

type serialIntMapper struct {
	fn   *types.Func
	spec intPipeMapperSpec
}

type serialIntDrain uint8

const (
	serialIntDrainRange serialIntDrain = iota + 1
	serialIntDrainReceives
)

// A finished plan is a linear sequence, not a graph with independently
// addressable edges. The only input of each mapper is its predecessor's
// receive endpoint, and the only consumer of the final endpoint is the sink.
type provedSerialIntPipeline struct {
	main     *types.Func
	producer serialIntProducer
	mappers  []serialIntMapper
	drain    serialIntDrain
}

// The proof owns exactly one current output once the source has been
// established. A nil name represents an as-yet unbound expression result;
// otherwise the name is the precise Go variable for the current output.
type serialIntPipelineProof struct {
	producer serialIntProducer
	mappers  []serialIntMapper
	name     *types.Var
	sealed   bool
}

func (p *serialIntPipelineProof) start(producer serialIntProducer) bool {
	if p.sealed || p.producer.fn != nil || producer.fn == nil || len(producer.values) > serialIntMaxItems {
		return false
	}
	p.producer = producer
	return true
}

func (p *serialIntPipelineProof) ownsName(name *types.Var) bool {
	return !p.sealed && name != nil && p.name == name
}

func (p *serialIntPipelineProof) hasUnnamedTail() bool {
	return !p.sealed && p.producer.fn != nil && p.name == nil
}

func (p *serialIntPipelineProof) nameTail(name *types.Var) bool {
	if name == nil || !pipeIntChan(name.Type(), true) || !p.hasUnnamedTail() {
		return false
	}
	p.name = name
	return true
}

func (p *serialIntPipelineProof) moveTail(name *types.Var) bool {
	if !p.ownsName(name) {
		return false
	}
	p.name = nil
	return true
}

func (p *serialIntPipelineProof) addMapper(mapper serialIntMapper) bool {
	if !p.hasUnnamedTail() || mapper.fn == nil || mapper.fn == p.producer.fn ||
		mapper.spec.value == "" || len(p.mappers) >= serialIntMaxStages-1 {
		return false
	}
	// A proved mapper sends exactly once per input then closes its own
	// output. Appending replaces the tail and leaves cardinality unchanged.
	p.mappers = append(p.mappers, mapper)
	return true
}

func (p *serialIntPipelineProof) finish(main *types.Func, decls map[*types.Func]*ast.FuncDecl, drain serialIntDrain, reads []*types.Var) *provedSerialIntPipeline {
	switch drain {
	case serialIntDrainRange:
		if !p.hasUnnamedTail() || len(reads) != 0 {
			return nil
		}
	case serialIntDrainReceives:
		if len(reads) == 0 || len(reads) != len(p.producer.values) {
			return nil
		}
		for _, owner := range reads {
			if !p.ownsName(owner) {
				return nil
			}
		}
	default:
		return nil
	}
	if p.sealed || main == nil || main == p.producer.fn || p.producer.fn == nil || len(p.mappers) == 0 {
		return nil
	}
	used := map[*types.Func]bool{main: true, p.producer.fn: true}
	for _, mapper := range p.mappers {
		if mapper.fn == main {
			return nil
		}
		used[mapper.fn] = true
	}
	if len(used) != len(decls) {
		return nil
	}
	for fn := range used {
		if decls[fn] == nil {
			return nil
		}
	}

	// With the terminal already proved, a single finite source and only
	// cardinality-preserving stages can all finish before the scope joins.
	// The renderer never sees a proof-builder or an incomplete terminal.
	p.name, p.sealed = nil, true
	producer := p.producer
	producer.values = slices.Clone(producer.values)
	return &provedSerialIntPipeline{
		main: main, producer: producer, mappers: slices.Clone(p.mappers), drain: drain,
	}
}
