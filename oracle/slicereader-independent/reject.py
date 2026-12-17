"""Write Go-valid but deliberately unadmitted unsafe patterns in temp modules."""
from pathlib import Path
import sys

bad = {
    "different_extent": "func F(b, other []byte) string { return u.String(&b[0], len(other)) }",
    "shifted_start": "func F(b []byte) string { return u.String(&b[1], len(b)-1) }",
    "mixed_unsafe": """func F(b []byte) string { return u.String(&b[0], len(b)) }
func G(x string) *byte { return u.StringData(x) }""",
    "global_slice": """var bytes = []byte{'a', 'b'}
func F() string { return u.String(&bytes[0], len(bytes)) }""",
    "named_slice": """type Bytes []byte
func F(b Bytes) string { return u.String(&b[0], len(b)) }""",
    "shadowed_len": "func F(b []byte, len func([]byte) int) string { return u.String(&b[0], len(b)) }",
    "unchecked_slice": "func F(p *byte, n int) []byte { return u.Slice(p, n) }",
}
root = Path(sys.argv[1])
for kind, code in bad.items():
    d = root/kind
    d.mkdir(parents=True)
    (d/"go.mod").write_text(f"module example.org/reject-{kind}\ngo 1.26.0\n")
    (d/"reject.go").write_text(f'package reject\nimport u "unsafe"\n{code}\n')
