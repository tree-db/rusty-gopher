# Scoped Go JSON v2 record Marshal

Existing explicitly selected Go 1.26.3 `GOEXPERIMENT=jsonv2` profile only. Dynamic local pointers to bounded named records with the ordinary pointer representation, default names or pinned rename-only tags, built-in int, bool, string and []string. Recursive record pointers are excluded even when the self-pointer field is private and Go omits it from JSON. Error and byte result must follow the existing discarded-error and string-only observation proof. Native Go and generated Rust verify live inputs, nil and empty values, and malformed runtime UTF-8 partial output.

The pinned Go by Example JSON source is unchanged in this fixture. This receipt covers only its two Marshal statements as a **projection**, not the decoder. See the [separate whole-lesson qualification](JSON-V2-FULL-LESSON.md) for the same opt-in profile; neither receipt establishes general `encoding/json` support or changes the default audit.

[Full generated Rust, unchanged input, and exact hosted provenance](../../evidence/json-v2-record/recorded/50575033989/).
