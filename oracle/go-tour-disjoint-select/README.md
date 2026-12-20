## Unchanged Go Tour `select.go`

[Upstream source](https://github.com/golang/tour/blob/32dc98293039864d9aa3abaee017588d00a77a05/content/prog/tour/select.go) (Git blob `8aab7de5a924b5f985da51f049984f9a085d52f3`; SHA-256 `81bfd2af3e87cb6e301da147c2e6c70d3ef5e451ccc1085b345117df4eb05add`). See the [upstream BSD license](../go-tour-workers/LICENSE).

This narrow proof uses two real unbuffered rendezvous for a one-peer, disjoint-phase cancellation protocol. It does not implement a general multi-ready Select. Real Go competing-choice controls must refuse atomically in this compiler mode.
