package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Qualify only dependencies actually replaced by the selected push route.
// Pin the entire active source set for these narrow packages: a forwarder's
// digest alone does not detect a modified implementation or a newly selected
// file/init in the same package. Inactive Go and test files are immaterial.
var pushSeqStockSources = map[string]map[string]string{
	"fmt": {
		"doc.go":    "400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05",
		"errors.go": "01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6",
		"format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
		"print.go":  "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"scan.go":   "ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd",
	},
	"unicode/utf8": {
		"utf8.go": "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
	},
	"iter": {
		"iter.go": "ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019",
	},
	"slices": {
		"iter.go":         "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
		"slices.go":       "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
		"sort.go":         "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
		"zsortanyfunc.go": "50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
		"zsortordered.go": "f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
	},
	"strconv": {
		"bytealg.go": "210ed5dd413d26575dabbb917c047ba52a144d133414f5e06b9595a4b30d3c60",
		"doc.go":     "aea030aeaf555c48ae648dad6421aca2cb9df369265ab31bb1cdf956dac8ce97",
		"isprint.go": "24114557c2b3cad7b80c8e71683831bfbe1c72eb99e8fd28a3a48eaf77705fb4",
		"number.go":  "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
		"quote.go":   "6602960ec8777de9926c1d02fbf5cb0828d4aefa38083865f4af17b6892c09a2",
	},
	"internal/strconv": {
		"atob.go":      "6938f9a33a3daf57d7bada9b6c38b4cc26487c3e613c42c3512a055bed10d6f9",
		"atoc.go":      "b64c4e2aab7fc61aca026d5709a8be703cde3dfd42c78f25489e4687e41785bb",
		"atof.go":      "2c2205ccab8626b623a188144a7dcaf202ece77002a27a2cd6b0aaf5a61669a5",
		"atofeisel.go": "af5b2e23d8ab9624febb8751364b3c48388e02712817db527dd4abfb89ed7bce",
		"atoi.go":      "eb5ad640903abe9e8c8b7fbce8dd3487176dbeb43e8b8b4efa6e73ecb5207ddc",
		"ctoa.go":      "12e247aedfb8b2ede713f28aed0717770463e103886d63d595bf8fe09f445155",
		"decimal.go":   "23bd45989d0b5a7b441c45873bf43f210fdf8381132fc74424d381216ac3a8b4",
		"deps.go":      "052459732bddd00d8584351fb6a906566fc664ea40cbb125a6084c266ec32238",
		"ftoa.go":      "2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d",
		"ftoadbox.go":  "131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3",
		"ftoafixed.go": "6b8a2f52d5e53206930ba481165268f58d08b5477a4810b91eca55345fecc093",
		"itoa.go":      "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5",
		"math.go":      "88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
		"pow10tab.go":  "1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
	},
}

func (c *Compiler) notePushSeqStockPackage(row GoPackage) {
	// Record rows from the same cmd/go graph used for the imported type
	// objects. Do not run a second go list against a potentially different
	// package selection; an ordinary row and any test variant conflict.
	path, _, _ := strings.Cut(row.ImportPath, " [")
	if pushSeqStockSources[path] == nil {
		path = row.ForTest
		if pushSeqStockSources[path] == nil {
			return
		}
	}
	if c.pushSeqListedPackages == nil {
		c.pushSeqListedPackages = make(map[string][]GoPackage, len(pushSeqStockSources))
	}
	c.pushSeqListedPackages[path] = append(c.pushSeqListedPackages[path], row)
}

func qualifyPushSeqStockPackage(root, path string, rows []GoPackage, want map[string]string) ([]string, bool) {
	if !filepath.IsAbs(root) || len(rows) != 1 {
		return nil, false
	}
	row := rows[0]
	if row.ImportPath != path || row.Name != filepath.Base(path) || row.ForTest != "" ||
		row.Module != nil || !row.Standard || !row.Goroot || row.Export == "" ||
		filepath.Clean(row.Dir) != filepath.Join(root, "src", filepath.FromSlash(path)) ||
		len(row.GoFiles) != len(want) ||
		len(row.CgoFiles)+len(row.SFiles)+len(row.CFiles)+len(row.CXXFiles)+
			len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+len(row.SwigFiles)+
			len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) != 0 {
		return nil, false
	}
	files := append([]string(nil), row.GoFiles...)
	sort.Strings(files)
	for i, name := range files {
		if _, known := want[name]; !known || i > 0 && files[i-1] == name {
			return nil, false
		}
	}
	return files, true
}

func (c *Compiler) qualifyPushSeqStockSources() {
	// The plain heap profile already verifies the effective cmd/go version,
	// Linux/amd64 v1, GOFLAGS/GOEXPERIMENT and append semantics. Also match
	// the toolchain of the typed importer and disallow extra compiler debug
	// flags just as the qualified direct hex adapter does.
	if runtime.Version() != "go1.26.3" || os.Getenv("GOCOMPILEDEBUG") != "" {
		fail("push-seq-profile", "requires the Go 1.26.3 transpiler and no GOCOMPILEDEBUG")
	}
	paths := []string{"iter", "slices"}
	if c.pushSequences.itoa {
		// strconv.Itoa forwards to internal/strconv.Itoa, whose decimal
		// FormatInt, small, and formatBase10 helpers all live in itoa.go.
		paths = append(paths, "strconv", "internal/strconv")
	}
	c.writePushStockSources("go2rust-push-sequence-profile.json", paths)
}

func (c *Compiler) qualifyEagerRuneFormatSources() {
	c.writePushStockSources("go2rust-eager-rune-profile.json", []string{"fmt", "unicode/utf8"})
}

func (c *Compiler) writePushStockSources(receiptPath string, paths []string) {
	sources := map[string]string{}
	for _, path := range paths {
		want := pushSeqStockSources[path]
		names, ok := qualifyPushSeqStockPackage(c.heapGoRoot, path, c.pushSeqListedPackages[path], want)
		if !ok {
			fail("push-seq-profile", "requires the canonical active standard package files for "+path)
		}
		for _, name := range names {
			rel := "src/" + path + "/" + name
			data, err := os.ReadFile(filepath.Join(c.heapGoRoot, filepath.FromSlash(rel)))
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != want[name] {
				fail("push-seq-profile", "toolchain source differs: "+rel)
			}
			sources[rel] = want[name]
		}
	}
	receipt, err := json.MarshalIndent(struct {
		GoVersion string            `json:"go_version"`
		Profile   string            `json:"append_profile"`
		Sources   map[string]string `json:"active_go_source_sha256"`
	}{"go1.26.3", c.heapProfileName, sources}, "", "  ")
	if err != nil {
		fail("push-seq-profile", err.Error())
	}
	c.files[receiptPath] = append(receipt, '\n')
}
