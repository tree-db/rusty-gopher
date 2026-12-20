## Named-file CLI oracle

`go2rust translate --source . --entry-file ./examples/hello.go --out ../rust`

This asks Go to select only the named production command as in `go run path.go`, without editing or enabling any build tag. This mode is limited to one local file with standard-library imports and no tests. Use `--package` for normal package builds.

- [Go Tour `hello.go`](https://github.com/golang/tour/blob/abd262730b6b6280b31072867cea2a73a654e012/content/prog/tour/hello.go), pinned tagged source; [BSD license](../go-tour-workers/LICENSE).
- [Go team pipeline `sqfan.go`](https://github.com/golang/website/blob/eaf4e1aa02a736d035f64e9a0449cace03bc407f/_content/blog/pipelines/sqfan.go), pinned with its original tag; [upstream license](LICENSE-Go-Website). The test asserts the frontend reaches the compiler's existing `sync` refusal without publishing a Rust tree. It does not claim the pipeline translates.
