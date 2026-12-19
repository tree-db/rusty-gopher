# Closed Unix process argv

Default-profile source candidate for unchanged Go by Example Command-Line
Arguments at 0383d41e. Requires stock os.Args in one ordinary pinned
Go1.26.3 Linux amd64-v1 command. The safe native Unix argv snapshot preserves
raw bytes, argv[0], len/cap, and repeated slice-alias identity. Rebinding
the startup header or taking its address, foreign hooks, source
goroutines, and all other os import uses are refused. No environment, I/O
or process-launch feature is added by this commit. Explicit append/heap
profiles refuse only once an otherwise matching argv graph was found.

The replay supplies exactly the same synthetic argv[0] and arguments to all
three native executables, including empty and malformed UTF-8 arguments.
Child environment is explicitly empty. The fixture also checks alias/backing
identity, default-profile gating, and Go-valid atomic header-rebind and
header-address controls. No native run has been
performed for this source stage.
