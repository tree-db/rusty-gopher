# Ordinary canonical flag command-line parsing: qualification

Scope: ordinary Linux/amd64 GOAMD64=v1, Go 1.26.3, Rust 1.93.1. The actual measured command registers String and Bool in package initialization, performs one Parse before two Args observations, and demonstrates residual slice length/capacity and alias-visible mutation. This baseline cohort is finite and checked; it excludes arbitrary FlagSet, direct user os operation, custom Usage, callback interface, log package, closed-pipe signal behavior, Go error allocation, and universal startup equivalence. The separate custom Usage cohort below extends only the explicitly measured callback and stream roles.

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

## Ordinary custom Usage callback and PrintDefaults

This extension admits a checked assignment of one actual generated, named, nonnil callback to canonical package variable `flag.Usage` before Parse, and direct invocation of the same callback. It retains the original checker-time variable/call occurrence and actual source/physical reference, store, load and indirect call identities, rejects an additional or unsupported occurrence, and does not grant arbitrary FlagSet, logger, retained writers, user os.Exit, arbitrary callback/concurrency, or universal startup/descriptor equivalence. The callback's independently proved discarded `fmt.Fprintf(os.Stderr, ...)` stream operation coexists with private flag process backing; it does not confer general user-owned stream or Args authority. PrintDefaults uses the represented registry and its canonical sorted defaults behavior. Within the existing valid inherited blocking standard-descriptor scope, Parse help or error prints the appropriate message and invokes the callback before terminal status; an explicit callback invocation returns to its checked caller. An independently measured late assignment remains an ordinary source refusal.

### Actual qualification

* Historical protected source `ccdd39ec27e9dd6da4d56c3db097add15943e51d`; exact private source product `c372b151fb82fe214956407a7b4c22415183ba16`. Retained runtime observed with protected live `02884d0f217ae6b0d5c64504d5b63ba1f086db5c` before and after. No fresh current-main claim.
* Native Go 1.26.3 previously measured six ordinary cases under fixed argv0 `flag-usage-neutral`: default, name+verbose, explicit Usage and continued stdout, help (all status 0), unknown and invalid bool (status 2). Exact original source, status, stdout and stderr bytes preserved without native replay.
* Current-at-source-time ordinary default/readable source emitted three registrations, one Parse, one PrintDefaults, one actual callable store/load/indirect call, one inherited stderr site and one private Args backing each, with seven copied receipt consistency/refusal controls restored per layout. Actual source focus passed three named outcomes. One production compiler and both ordinary CLI source outputs accepted, each 26 generated files / 17 Rust files, exact original main.go counterpart and initializer before entry. Retained physical archive 174855 bytes SHA-256 `411b29208142dbd7cadee35382b6389344e71636fd7536bb76fc2e45816c8649`; source RESULT 58399 bytes SHA-256 `a64e293bc33ba4b8b382b2e7f6ae6423e993c3476aa2b5d3cda7a26df0e9cc6d`; all 80 regular / 17 directory entries rejoined exact sources and prior native byte streams.
* Four isolated offline Cargo builds from the retained source pair, all 24 linked argument observations matched native status and both streams byte-for-byte. Every actual executable dep-info is the complete set of 17 generated Rust paths, with exact counterpart SHA-256 and platform-only ELF dynamic dependencies, no Go runtime. Actual linked transcript 101240 bytes SHA-256 `53927cc6ed2b045398913d93541c93cdde681bcacc86e8a178bef9ab76285255`. Full input and source inverse and exact owned cleanup completed; no native/source replay.

| Layout | Profile | Native-equivalent argv rows | Actual linked binary SHA-256 | Dep-info SHA-256 |
|---|---|---:|---|---|
| default | debug | 6 | `0486d59de496fd4f0e2195116fa9e3b38633b4ec35bd07c276683e389bb672ef` | `6cdb246ad7a1b94d7e2e1dbc174e8fa08725a6ce244404fd1cdb3a505606da1a` |
| default | release | 6 | `1e808f80278771198da038e1548feeb9c4832a59ea1ab857becf806d94484e95` | `7c81af39fe96990e5da05341d17253624f29b40c0be59fdbdf752a231cbd50a6` |
| readable | debug | 6 | `42907bd1b1590858c1353fefa560860c2c7cbd7a51e8ccc6d03a553342251fce` | `33b5e8135e43ce372b4a2dd4275956cd01cb0b5c567170b621d8c147a5fa19d8` |
| readable | release | 6 | `1a0908701d599e6e92311542e7c3a210ba9beb269b851971124a882d8977ef5a` | `2a50172b3d47005601526129972e4ac6fb3e8478ae31df209178e17502e4b8ba` |


The durable source and linked parity tests use the same original neutral source and existing ordinary argv-matrix helper. The linked test was compiled in the focused source run but is not represented as a hosted CI run. Fresh mandatory hosted qualification is required for integration. This does not qualify the broader Go-team hello program or arbitrary flag/logger behavior.
