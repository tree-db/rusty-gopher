package compiler

// Shared logical positional call identity. The independent standalone ordinary
// resource transaction authenticates these rows; no capsule-v5 entrypoint
// exists in this ordinary-only source donor.

type typedIRManualDualResourceForward struct {
	function *IRFunction
	outer,local typedIRManualResourceForward
}

type typedIRManualDualResourceReceiptForward struct {
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Target IRSymbolID `json:"target"`
	TargetInstance IRInstanceID `json:"target_instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	OuterArgument int `json:"outer_argument"`
	LocalArgument int `json:"local_argument"`
	OuterFrom IRSymbolID `json:"outer_from_symbol"`
	LocalFrom IRSymbolID `json:"local_from_symbol"`
	OuterTo IRSymbolID `json:"outer_to_symbol"`
	LocalTo IRSymbolID `json:"local_to_symbol"`
	OuterSample IRValueID `json:"outer_sample"`
	LocalSample IRValueID `json:"local_sample"`
	OuterPlace IRPlaceID `json:"outer_place"`
	LocalPlace IRPlaceID `json:"local_place"`
	OuterLoadIndex int `json:"outer_load_index"`
	LocalLoadIndex int `json:"local_load_index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
}
