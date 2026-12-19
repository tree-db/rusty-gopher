# Exact ASCII TrimRight

Native Go, Rust debug, and Rust optimized outputs agree on raw malformed bytes, NUL, empty strings, multiple ASCII cut characters, and single evaluation of an observed operand. A dynamic cutset or non-ASCII literal is excluded and fails atomically.
