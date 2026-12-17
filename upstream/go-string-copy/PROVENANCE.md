# Go 1.26.3 original encoding constructors

`base32/constructor.go` and `base64/constructor.go` copy the original
`Encoding` type, constant blocks, and complete `NewEncoding` declaration
verbatim from the corresponding standard-library Go file, including its
original copyright notice. A package declaration and module file make
these original declarations buildable in isolation. No constructor code
is rewritten. This is not a mirror of either full codec package.

Full source SHA256:

```
3d6d77a6117113a5cd7843f4dd7b0f5aa549b46db6162378c01dc8f5afb18e17  encoding/base32/base32.go
e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc  encoding/base64/base64.go
```

[Go license](../../licenses/go-1.26.3/LICENSE) and
[patent grant](../../licenses/go-1.26.3/PATENTS).
