# Ordinary builtin scalar fmt.Print

Support direct, ignored-result stock `fmt.Print` over exact builtin
integer, bool and string values, including the predeclared `byte` and
`rune` aliases. This does not add user-declared type-alias lowering. Each
operand is a typed constant, a
proved stable local or a checked direct call over such operands. All
operands evaluate before any formatting or stdout write. Spacing follows
Go: only adjacent non-string arguments are separated, even when an
intervening string is empty. String data is written as raw bytes. No
newline is added; a writable stdout is flushed on nonempty output.
Defined types (including arbitrary Stringers), interface/error values,
uintptr, float/complex, variadic spread and uses of the results do not
enter this adapter. The existing int-slice Print path and stdout graph
guards remain unchanged.

The verifier copies the exact byte span from the pinned original
[Switch lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/switch/switch.go)
that contains its first scalar Print and ordinary value switch.
That is an **excerpt**, not a whole lesson or coverage increment.
It also checks an unrelated aliased formatter using signed and
unsigned scalars (including builtin `rune` and `byte`), empty and malformed
raw strings, and two executed left-to-right operand effects. A user-declared
scalar alias and other excluded forms are compile-only controls.

With pinned Go1.26.3 and Rust1.93.1, after building the approved compilers:

    python3 -I -B scripts/verify/verify-scalar-stdout-print.py OLD NEW PINNED_GOBYEXAMPLE FRESH

The unchanged remainder of Switch independently needs real local Weekday
and Hour (not the existing explicit UTC clock) and a typed closed
empty-interface switch over the local callable. No clock or type switch
behavior is added by this patch.
