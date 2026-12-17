"""Run one executable with a fixed, inherited native main-thread stack."""
import os
import resource
import sys
import time

label, dest, prog, *args = sys.argv[1:]
start = time.monotonic()
pid = os.fork()
if pid == 0:
    lim = 8 * 1024 * 1024
    resource.setrlimit(resource.RLIMIT_STACK, (lim, lim))
    fd = os.open(dest, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    os.dup2(fd, 1)
    os.close(fd)
    os.execv(prog, [prog, *args])
_, status, usage = os.wait4(pid, 0)
elapsed = time.monotonic() - start
result = os.waitstatus_to_exitcode(status)
print(f"{label}: 8 MiB stack, elapsed={elapsed:.3f}s peak_rss={usage.ru_maxrss}KiB status={result}", file=sys.stderr)
sys.exit(result if result >= 0 else 128 - result)
