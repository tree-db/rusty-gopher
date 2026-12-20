# Unchanged Go Tour channel range and close

[Source at the pinned upstream revision](https://github.com/golang/tour/blob/32dc98293039864d9aa3abaee017588d00a77a05/content/prog/tour/range-and-close.go), Git blob `c4f8d004caab7d841ca14cfd95a044dc54e110aa`, SHA-256 `13834e5cad745ad3128ab52d317cf0080ac6a4c22edbb8252dc8b442c32ae722`. See the [upstream BSD license](../go-tour-workers/LICENSE).

One producer owns the only send endpoint. Rust drops it at the original Go close, and the receiver drains until actual disconnection rather than relying on a predicted message count. Covers a bounded producer and a nonescaping channel, not general close, arbitrary channel aliasing, or Select.
