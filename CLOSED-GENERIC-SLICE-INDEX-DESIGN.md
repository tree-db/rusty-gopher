# Closed slice-index specialization

This accepts a typed first-match loop, not a library API or a lesson name:
a closed `package main` with an ordinary `S ~[]E, E comparable` function
that compares one element at the current range index, returns that first
index, and otherwise returns `-1`. The lexical/typed checks tie both
parameters and the range variable to their exact Go objects. Mutation,
extra branches, other constraints, library declarations, and first-class
generic function values are not admitted by this rule. A matching declaration
with no actual retained direct instance is refused, not silently erased.

The existing Go-to-Rust specialization overlay uses `go/types` instances
and substitutes concrete types into the original expression tree. Only
ordinary concrete `[]int,int` and `[]string,string` are admitted, including
inferred and explicit arguments. Defined slice representations, incompatible
interface/element types and questionable evaluation-order graphs stay refused.
The output is a deterministic crate-private monomorphic function per type
pair, not an exported generic Rust ABI. Byte strings use existing raw Go
string equality. A slice header is passed by value and retains its backing
identity through evaluation of the key argument.

The focused verifier uses the original slice-index declaration in a
separate, independent command, checks a differently named equivalent
function, and compares Go/native output and failures. It preserves the
full untouched Generics lesson in a separate negative replay. The generic
linked `List[int]`, element identity, aliasing and append-capacity behavior
remain independent requirements. This is not a whole-lesson coverage claim.
