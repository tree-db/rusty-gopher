package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/types"
	"slices"
)

// The caller supplies the exact selected package role and a read-only snapshot
// from its already authenticated Go module archive, not text from a package
// name or a custom replacement. Both modules must be present under the real
// application's MVS selection; runewidth's minimum uniseg is not this role.
type runewidthNativeRoleEvidence struct {
	row       GoPackage
	path      string
	version   string
	moduleSum string
	goModSum  string
	snapshot  map[string][]byte
}

type runewidthFilePin struct {
	Path   string `json:"path"`
	Role   string `json:"role"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}

type runewidthRolePin struct {
	Path      string             `json:"path"`
	Name      string             `json:"name"`
	Version   string             `json:"version"`
	Lang      string             `json:"go_language"`
	ModuleSum string             `json:"module_sum"`
	GoModSum  string             `json:"go_mod_sum"`
	Imports   []string           `json:"imports"`
	Files     []runewidthFilePin  `json:"files"`
}

type runewidthSourcePin struct {
	Schema    string `json:"schema"`
	GoVersion string `json:"go_version"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	GOAMD64   string `json:"goamd64"`
	CGO       bool   `json:"cgo"`
	Roles     []runewidthRolePin `json:"roles"`
	Graph     struct {
		Root     string `json:"root_package"`
		SHA256   string `json:"production_graph_sha256"`
		Packages int    `json:"command_production_packages"`
		Ordinal  int    `json:"runewidth_eager_position"`
	} `json:"verified_native_graph"`
	Runtime   struct {
		Core    string            `json:"runtime_sha256"`
		Data    string            `json:"data_sha256"`
		Notices map[string]string `json:"unicode_notice_sha256"`
	} `json:"runtime_pins"`
}

//go:embed runtime/native_runewidth_source.json
var nativeRunewidthPin []byte

//go:embed runtime/go_runewidth.rs
var nativeRunewidthCore []byte

//go:embed runtime/go_runewidth_data.rs
var nativeRunewidthData []byte

// The authenticated plan does not contain any mutable module archive bytes,
// additional imports, or a runtime initializer claim. Declarations and ordinary
// bindings are prepared separately and must receive a real startup phase.
type nativeRunewidthSourceSeal struct {
	profile runewidthSourcePin
	origin  *types.Package
}

func runewidthDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func nativeRunewidthPins() (runewidthSourcePin, error) {
	var p runewidthSourcePin
	if err := json.Unmarshal(nativeRunewidthPin, &p); err != nil {
		return p, err
	}
	if p.Schema != "go2rust-native-runewidth-source/v1" || len(p.Roles) != 2 ||
		p.Roles[0].Path != "github.com/mattn/go-runewidth" || p.Roles[1].Path != "github.com/rivo/uniseg" ||
		runewidthDigest(nativeRunewidthCore) != p.Runtime.Core ||
		runewidthDigest(nativeRunewidthData) != p.Runtime.Data {
		return p, fmt.Errorf("native runewidth provider identity differs from its verified runtime")
	}
	return p, nil
}

func validateRunewidthRole(p runewidthRolePin, in runewidthNativeRoleEvidence) error {
	row := in.row
	if row.Module == nil || row.Module.Main || row.Module.Dir != row.Dir || row.Dir == "" ||
		row.Module.GoVersion != p.Lang || row.ImportPath != p.Path || row.Name != p.Name ||
		!row.DepOnly || row.Standard || row.Goroot || row.ForTest != "" || len(row.ImportMap) != 0 ||
		in.path != p.Path || in.version != p.Version || in.moduleSum != p.ModuleSum || in.goModSum != p.GoModSum ||
		!slices.Equal(row.Imports, p.Imports) || len(in.snapshot) != len(p.Files) ||
		len(row.CgoFiles)+len(row.SFiles)+len(row.SysoFiles)+len(row.CFiles)+len(row.CXXFiles)+
			len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+len(row.SwigFiles)+len(row.SwigCXXFiles)+
			len(row.EmbedPatterns)+len(row.EmbedFiles) != 0 {
		return fmt.Errorf("native runewidth does not own the selected production role of %s", p.Path)
	}
	var chosen []string
	for _, pin := range p.Files {
		b, ok := in.snapshot[pin.Path]
		if !ok || len(b) != pin.Bytes || runewidthDigest(b) != pin.SHA256 {
			return fmt.Errorf("native runewidth source differs at %s/%s", p.Path, pin.Path)
		}
		if pin.Role == "production" {
			chosen = append(chosen, pin.Path)
		}
	}
	if !slices.Equal(chosen, row.GoFiles) {
		return fmt.Errorf("native runewidth production file selection differs for %s", p.Path)
	}
	return nil
}

func verifyNativeRunewidthSources(goVersion, goos, goarch, goamd64 string, cgo bool,
	runewidth, uniseg runewidthNativeRoleEvidence, origin *types.Package,
) (*nativeRunewidthSourceSeal, error) {
	p, err := nativeRunewidthPins()
	if err != nil {
		return nil, err
	}
	if goVersion != p.GoVersion || goos != p.GOOS || goarch != p.GOARCH || goamd64 != p.GOAMD64 || cgo != p.CGO {
		return nil, fmt.Errorf("native runewidth requires its pinned Go1.26.3 Linux/amd64 production selection")
	}
	for i, actual := range []runewidthNativeRoleEvidence{runewidth, uniseg} {
		if err := validateRunewidthRole(p.Roles[i], actual); err != nil {
			return nil, err
		}
	}
	if origin == nil || origin.Path() != p.Roles[0].Path || origin.Name() != p.Roles[0].Name || !origin.Complete() {
		return nil, fmt.Errorf("native runewidth needs the real authenticated imported package identity")
	}
	return &nativeRunewidthSourceSeal{profile: p, origin: origin}, nil
}
