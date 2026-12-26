package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed runtime/go_shortest_float.rs
var goShortestFloatRust string

// Produce the exact Dragonbox cache of the independently checked Go
// toolchain, so neither a registry crate nor Go is needed by the emitted
// Rust. The port keeps the two original binary widths, their different
// cache rounding, and the asymmetric interval at normal powers of two.
func (c *Compiler) emitGoShortestFloatRuntime() {
	jsonReader := len(c.ordinaryJSONFloat64Calls) != 0
	decimalReader := len(c.ordinaryBigIntDecimalParse) != 0
	floatReader := jsonReader || decimalReader
	if !c.usesGoShortestFloat && !floatReader {
		return
	}
	root := c.heapGoRoot
	if root == "" {
		cmd := exec.Command("go", "env", "GOROOT")
		cmd.Dir = c.root
		if c.workspaceOff {
			cmd.Env = append(os.Environ(), "GOWORK=off")
		}
		raw, err := cmd.Output()
		if err != nil {
			fail("go-shortest-float-profile", "could not locate pinned Go root: "+err.Error())
		}
		root = strings.TrimSpace(string(raw))
	}
	sources := map[string]string{
		"fmt/format.go":                "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
		"fmt/print.go":                 "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"internal/strconv/ftoa.go":     "2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d",
		"internal/strconv/ftoadbox.go": "131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3",
		"internal/strconv/math.go":     "88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
		"internal/strconv/pow10tab.go": "1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
	}
	if c.usesShortestFixedFloatString || c.usesNativeAppendFloat {
		sources["strconv/number.go"] = "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e"
	}
	const tab = "internal/strconv/pow10tab.go"
	checked := make(map[string]string, len(sources)+len(ordinaryJSONFloat64Toolchain))
	if c.usesGoShortestFloat {
		for rel, sum := range sources {
			checked[rel] = sum
		}
	}
	if floatReader {
		for rel, sum := range ordinaryJSONFloat64Toolchain {
			checked[rel] = sum
		}
	}
	var tableSource []byte
	for rel, sum := range checked {
		data, err := os.ReadFile(filepath.Join(root, "src", rel))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
			fail("go-shortest-float-profile", "toolchain source differs: "+rel)
		}
		if rel == tab {
			tableSource = data
		}
	}
	re := regexp.MustCompile(`(?m)^\s+\{(0x[0-9a-f]{16}), (0x[0-9a-f]{16})\}, // 1e-?[0-9]+ \* 2\*\*-?[0-9]+$`)
	rows := re.FindAllSubmatch(tableSource, -1)
	if len(rows) != 696 {
		fail("go-shortest-float-profile", "invalid pinned Dragonbox table")
	}
	var rust strings.Builder
	if c.usesGoShortestFloat {
		rust.WriteString(goShortestFloatRust)
	}
	rust.WriteString("\n// Pinned Go power-of-ten table, decimal exponents -348 through 347.\n")
	rust.WriteString("const GO_SHORTEST_FLOAT_DBOX_TABLE: [(u64, u64); 696] = [\n")
	for _, row := range rows {
		fmt.Fprintf(&rust, "    (%s, %s),\n", row[1], row[2])
	}
	rust.WriteString("];\n")
	if floatReader {
		rust.WriteString(ordinaryJSONFloat64Rust)
	}
	if c.usesNativeAppendFloat {
		rust.WriteString(nativeAppendFloatRuntime)
	}
	c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], rust.String()...)
	c.emitGo1263Licenses()
	if jsonReader {
		c.recordOrdinaryJSONFloat64Profile()
	}
	if decimalReader {
		c.recordOrdinaryBigIntDecimalParseProfile()
	}
	if !c.usesGoShortestFloat {
		return
	}
	scope := "pinned Go Dragonbox shortest decimal for builtin binary32/binary64, with Go default %v layout"
	if c.usesShortestFixedFloatString {
		scope += "; fixed shortest binary64 layout for direct strconv.FormatFloat"
	}
	if c.usesNativeAppendFloat {
		scope += "; shortest strconv.AppendFloat on a retained byte slice"
	}
	data, err := json.MarshalIndent(struct {
		Scope   string            `json:"scope"`
		Sources map[string]string `json:"compiler_source_sha256"`
	}{scope, sources}, "", "  ")
	if err != nil {
		fail("go-shortest-float-profile", err.Error())
	}
	c.files["go2rust-go-shortest-float-profile.json"] = append(data, '\n')
}
