package compiler

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

// This is a selected original TreeDB declaration closure, not the entire
// commitlog package. The retained original source and separate neutral
// caller are checked in with their source provenance and original license.
func TestTypedIRTreeDBRawKVWriterSelectedProductionParity(t *testing.T) {
 const fixtureDir = "../../testdata/typed_ir/treedb_rawkv_writer_selected"
 const module = "treedb.dev"
 const commitlog = module + "/internal/commitlog"
 typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
  layout: "readable",
  canonicalStockFmt: true, // Independently authenticate the actual stock iter startup.
  sourceLoader: func(t *testing.T) map[string]string {
   t.Helper()
   source := make(map[string]string)
   for _, row := range []struct{ name, digest string }{
    {"go.mod", "2c286f91186d28c25421ae75346d3493811dbf05c571e63151fba581866cca0e"},
    {"internal/commitlog/command_frame.go", "91c87c05c1d2c12c78a3ea25d6c6edd4a963309a56c510f82fdb15ea5c49829a"},
    {"internal/commitlog/scanner.go", "9b2fe0a24447a6587a3f62e1119e5bc4a63a999aab701652e58c919761d2fb2f"},
    {"main.go", "a9a5bec3bb40fd711e5240e9428cf9c74a16c9ed9948b2426f0f8fb1852914bd"},
    {"internal/commitlog/commitlog.go", "02c4cdb55ad4c38f119863c64cafadb93929a370d0b838b4d2af5fb3d09b417e"},
    {"internal/commitlog/qualification.go", "df563ae55506e06d5584dd698ac7e6ce92d20fa4f6f11bf0484ab95ea307979b"},
   } {
    raw, err := os.ReadFile(filepath.Join(fixtureDir, row.name+".txt"))
    if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != row.digest {
     t.Fatalf("different selected original/caller source %s: %v", row.name, err)
    }
    source[row.name] = string(raw)
   }
   return source
  },
  aliases: map[string]string{module: "treedb_dev", commitlog: "commitlog"},
  packages: map[string]string{
   "main.go": module,
   "internal/commitlog/command_frame.go": commitlog,
   "internal/commitlog/commitlog.go": commitlog,
   "internal/commitlog/scanner.go": commitlog,
   "internal/commitlog/qualification.go": commitlog,
  },
  expectedStderr: "1 true 5 116 true false true\n2 true 116 16\n6 17 1 1 17 1 17 1 8 17 1 8 2 17 1 1 \n3 116 true true true\n4 0 5 0 0 0 1 1 0 0 0 1 0 0 0 0 0 0 0 0 0 0 0 107 118 2 1 0 0 0 0 0 0 0 7 0 0 0 0 0 0 0 100 3 1 0 0 0 8 0 0 0 0 0 0 0 0 0 0 0 114 4 3 2 1 0 0 0 0 5 1 0 0 0 10 0 0 0 9 0 0 0 0 0 0 0 109 68 51 34 17 0 0 0 0 118 118 4 1 0 0 0 1 0 0 0 0 0 0 0 0 0 0 0 97 122 \n4 1 1 true true\n4 2 2 true true\n4 3 3 true true\n4 4 4 true true\n4 5 5 true true\n4 6 6 true true\n4 7 7 true true\n4 8 8 true true\n4 9 9 true true\n4 10 10 true true\n4 11 11 true true\n4 12 12 true true\n4 13 13 true true\n4 14 14 true true\n4 15 15 true true\n4 16 16 true true\n5 true 4\n6 true 0 0\n7 true 13\n8 true 16\n9 true 0\n10 true\n11 true 0 6 1\n12 true 1\n13 true 1 16 false\n14 true\n15 true\n",
  verifySources: func(t *testing.T, readFile func(string,string)[]byte, plain, readable string) {
   t.Helper()
   for _, layout := range []string{plain,readable} {
    frame := readFile(layout, "src/go/internal/commitlog/command_frame.rs")
    caller := readFile(layout, "src/go/internal/commitlog/qualification.rs")
    for _, name := range []string{"PlanRawKVBatchPayloadScan","writeRawKVBatchPayloadPieces","writeRawKVBatchPayloadTo"} {
     if !bytes.Contains(frame, []byte(name)) || !bytes.Contains(caller, []byte(name)) {
      t.Fatal("selected original writer entry or actual caller edge missing",name)
     }
    }
   }
  },
 })
}
