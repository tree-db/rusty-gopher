package main

import "treedb.dev/readonly"

func main() {
	// The independent driver supplies an immutable copy of the actual
	// original writer's frozen index as index.db in the process cwd.
	println("root_record_done", readonly.ProbeDurableRootRecords("index.db"))
}
