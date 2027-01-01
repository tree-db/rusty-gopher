# Ordinary canonical flag command-line parsing: qualification

Scope: ordinary Linux/amd64 GOAMD64=v1, Go 1.26.3, Rust 1.93.1. The actual measured command registers String and Bool in package initialization, performs one Parse before two Args observations, and demonstrates residual slice length/capacity and alias-visible mutation. This feature is finite and checked: no arbitrary FlagSet, direct user os operation, custom Usage, callback interface, log package, closed-pipe signal behavior, Go error allocation, or universal startup equivalence.

## Actual evidence

* Historical protected source 9e5f25804b998d13c9e5e5b4fe8e32729f5fda7d; private candidate 8f1a3d6fd476476ec917b74bc559380156f2b763; live 7fac01a23fca9b77dfee71711d60608cb1efd6a6.
* Authentic native 13 argument modes, fixed argv0 flag-neutral: 9 status-0 (including help) and 4 status-2 (invalid syntax, bool, missing string, unknown flag). Native stdout/stderr bytes held before translator run.
* Fresh ordinary production CLI both default/readable source outputs accepted (25 files and 16 Rust each), exact main.go source counterpart, typed IR and canonical private process/flag receipts. Retained source pair 177263 bytes SHA-256 7f1f75eeab8b84564d3e10ea9a6d85c35afd08ce21906b8b2d1eda933ab8c2a1; source RESULT 65367 bytes SHA-256 0326d5c550af0bea979511d6d2632408161f9b9877aa2174ee5723acf3556e5b. Complete 99 regular and 24 directory physical inventory.
* Without native or source replay, four distinct standard offline Cargo builds and 52 linked argv observations: every actual status and both output streams byte-exact against independent native. Every actual executable dep-info contains all 16 exact translated Rust sources, and ELF dynamic dependencies are platform-only, no Go runtime. Actual linked transcript 117122 bytes SHA-256 567bb41eb9b39cac723330bc354fcf89734672d5f4d04053112bf7a8b33a5bb4.

| Layout | Profile | Native-equivalent argv rows | Actual linked binary SHA-256 | Dep-info SHA-256 |
|---|---|---:|---|---|
| default | debug | 13 | `4a915960f4d06e1748bf8065d52c5ce8846df5f5ec36f241165a3283fe5e4d58` | `ae1c351c5e3094fd6fc8855fe7f3486747d7d851011118266cf078defc6f88ed` |
| default | release | 13 | `01c5a20ff8c0079bf276e55f5e864e0fa3a1d56c4f180bcd9ef6b20c821cd161` | `491493908f66611c095ffc22f6c00bcae526905988e1b4abd84dc4e7a4c9c488` |
| readable | debug | 13 | `22377ab9ba31c427442ed11bcdbd207701bee81bc78b93d645c45c26d3ac8539` | `009f55daf7eba46af9374cb11d8b5fe946e055f4ec625d5438021693c175080a` |
| readable | release | 13 | `051e647ea321b15c558a168fdf28795916c0a108d8a61d1c0182e93524775dd6` | `3f9fc9f7e6023714b4e39c774a94f7f6516d2a4bcdf507897d70d38fe2581a28` |

The durable ordinary Core test reproduces the same immutable source and all 13 expected argv/status/stream rows with fresh native and linked debug/release under both layouts. The generic parity helper retains the existing ordinary single-run default, uses separate Go-free runtime paths, and requires exact generated source prerequisites and actual Cargo profile/ELF. Historical linked evidence must not be represented as a fresh current-main run.

