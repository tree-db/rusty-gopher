# Scoped Go JSON v2 record Marshal

Existing explicitly selected Go 1.26.3 `GOEXPERIMENT=jsonv2` profile only. Dynamic local pointers to bounded named records with the ordinary pointer representation, default names or pinned rename-only tags, built-in int, bool, string and []string. Recursive record pointers are excluded even when the self-pointer field is private and Go omits it from JSON. Error and byte result must follow the existing discarded-error and string-only observation proof. Native Go and generated Rust verify live inputs, nil and empty values, and malformed runtime UTF-8 partial output.

The pinned Go by Example JSON source is unchanged in the fixture. Its two Marshal statements are tested as a **projection**, not a whole-lesson translation. The full source still refuses its other v2 decoding and reader uses atomically in Rusty Gopher. This is not default support, general encoding/json, or Unmarshal.

[Full generated Rust, unchanged input, and exact hosted provenance](../../evidence/json-v2-record/recorded/50575033989/).
