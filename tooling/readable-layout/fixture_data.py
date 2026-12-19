"""Small checked source graph; every file is replayed exactly as declared here."""
from pathlib import Path


SRC = {
    "go.mod": "module example.org/readable\n\ngo 1.26.0\n",
    "cmd/report/main.go": """package main

import (
    "fmt"
    "example.org/readable/service"
)

func main() {
    fmt.Println(service.Total(2))
}
""",
    "east/shared/value.go": """package shared

func Count(v int) int { return v + 10 }
""",
    "west/shared/value.go": """package shared

func Count(v int) int { return 2*v + 20 }
""",
    "service/counter.go": """package service

import (
    east "example.org/readable/east/shared"
    west "example.org/readable/west/shared"
)

func Total(v int) int {
    return code(east.Count(v), west.Count(v))
}
""",
    "service/format.go": """package service

func APIValue(v int) int { return 2 * v }
func ApiValue(v int) int { return v + 1 }
func match(v int) int { return v - 2 }
func type_(v int) int { return v + 4 }

func code(a, b int) int {
    apiValue := APIValue(a)
    APIValue := ApiValue(b)
    match := match(a)
    typeValue := type_(b)
    if match != 0 {
        match := APIValue + match
        apiValue = apiValue + match
    }
    return apiValue + APIValue + match + typeValue
}
""",
    "service/internal_test.go": """package service

import "testing"

func InternalWitness() int { return code(1, 2) }

func TestInternalBindings(t *testing.T) {
    if InternalWitness() != 12 { t.Fatal("private helper or scoped binding") }
    if Total(2) != 122 { t.Fatal("same-basename import bindings") }
}
""",
    "service/external_test.go": """package service_test

import (
    "testing"
    checked "example.org/readable/service"
)

func TestExternalBindings(t *testing.T) {
    if checked.InternalWitness() != 12 { t.Fatal("augmented-library self-edge") }
    if checked.Total(2) != 122 { t.Fatal("public function") }
}
""",
}

CMD_FILES = {"cmd/report/main.go", "east/shared/value.go", "west/shared/value.go",
             "service/counter.go", "service/format.go"}
LIB_FILES = CMD_FILES - {"cmd/report/main.go"}
TEST_NAMES = {"TestInternalBindings", "TestExternalBindings"}
TEST_FILES = {"service/internal_test.go", "service/external_test.go"}
OUTPUT = b"122\n"


def write(root: Path, reverse=False, tests=True):
    root.mkdir()
    for name in sorted(SRC.keys() if tests else SRC.keys() - TEST_FILES, reverse=reverse):
        path = root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(SRC[name].encode("utf-8"))
