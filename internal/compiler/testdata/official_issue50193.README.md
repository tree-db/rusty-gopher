# Ordinary complex formatting and checked generic constants

This fixture preserves the complete, unchanged Go 1.26.3 upstream
[`test/typeparam/issue50193.go`](https://github.com/golang/go/blob/2dc996f71b0ebafb77e64433e58333e049488a3c/test/typeparam/issue50193.go).
Git blob `8b4b84180f6e2f9dbe0210877a0648a463c149cc`, 599 bytes,
SHA-256 `52a407367a966bc6ac14c4ea17ed124137b9413e50ef02bc9ae47471da891c3b`.
The upstream copyright and BSD license notice remain intact.

The production parity regression uses the ordinary source-first compiler
route and compares fresh native Go against default/readable Rust debug and
release, with exact named Go-file counterparts and the existing strict
linked dependency and Go-free ELF checks. Two independent neutral fixtures
also check complex Print/Println, signed zero and exceptional components,
and conversion of checked generic numeric constants via their concrete
source width before the selected destination width.

Historical local evidence (private candidates; not current-main CI):
- Ordinary default format neutral candidate `aa98c35ce4aca45daab4a1717965f1522e2f9299`: all four linked runs matched actual native stdout 106 bytes (SHA-256 `98487abd339dc55e2c7c0e360e107ac6194610e9004d178a41ef10802c4f2f3d`).
- Generic midpoint/typed controls candidate `11ac9932a8fc3c4895d4cd90ab450b4f377436bf`: all four linked runs matched actual native stdout 192 bytes (SHA-256 `0db719bc5dd602469fcce89559e1b4eda2354d8ae23bfce07af732a0786e977a`). The actual Go oracle corrected an initial direct-target rounding prediction.
- Untouched original issue50193 on the same corrected candidate: both ordinary source layouts accepted; all four linked runs matched actual native stdout 48 bytes (SHA-256 `181321d3c4ee4ee10a78808c94baabebfdd84299b5d84933a52dd84cb3eee351`).

Every measured case returned status zero, stderr empty, and linked Rust
without the Go executable/runtime in the isolated execution environment.
Current hosted qualification is required separately.

The complete upstream LICENSE is preserved alongside the fixture in
`official_issue50193.LICENSE`.
