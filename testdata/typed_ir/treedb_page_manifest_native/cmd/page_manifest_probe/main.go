package main

import "treedb.dev/readonly"

func main() {
	// The original frozen index and local log directories are in the cwd.
	println("manifest_done", readonly.ProbeDependencyManifestsV1("index.db", "value_vlog", "leaf_vlog"))
}
