package main

import "treedb.dev/readonly"

func main() {
	// The actual frozen index is supplied read-only in the process cwd.
	println("root_page_done", readonly.ProbeBTreeRootPages("index.db"))
}
