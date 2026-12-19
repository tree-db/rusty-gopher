
// Shares the normal Go ticker's phase-based, coalescing timer. Token-channel
// backpressure is implemented by the emitted bounded synchronous channel.
impl Ticker {
    pub(crate) fn rate_wait(&self) {
        assert!(matches!(self.0.receive(), Ready::Tick(_)));
    }
}

// Go's Linux amd64 runtime/time_linux_amd64.s reads CLOCK_REALTIME first,
// then CLOCK_MONOTONIC. A scheduler pause between reads is possible and
// must not be assigned to the realtime component, subtracted from the
// monotonic component, retried, or midpoint-corrected (ticker deadlines
// have a different contract). Keep those reads as two distinct statements.
fn rate_now(
    boot: Instant,
    wall: impl FnOnce() -> SystemTime,
    mono: impl FnOnce() -> Instant,
) -> (i128, u128) {
    let wall = wall();
    let mono = mono();
    let wall_ns = match wall.duration_since(UNIX_EPOCH) {
        Ok(d) => d.as_nanos() as i128,
        Err(e) => -(e.duration().as_nanos() as i128),
    };
    (wall_ns, mono.duration_since(boot).as_nanos())
}

pub(crate) fn rate_print(label: &[u8], item: i64, boot: Instant) {
    let (wall_ns, monotonic) = rate_now(boot, SystemTime::now, Instant::now);
    let mut prefix = label.to_vec();
    write!(&mut prefix, " {item}").unwrap();
    let line = tick_line(&prefix, wall_ns, monotonic);
    let mut stdout = io::stdout().lock();
    let _ = stdout.write_all(&line);
}

#[cfg(test)]
mod rate_time_tests {
    use super::*;
    use std::cell::Cell;

    #[test]
    fn a_preemption_gap_belongs_only_to_the_later_monotonic_read() {
        let boot = Instant::now();
        let elapsed_ms = Cell::new(8);
        let read_count = Cell::new(0);
        let (wall_ns, mono_ns) = rate_now(
            boot,
            || {
                assert_eq!(read_count.replace(1), 0, "realtime must be sampled first");
                let wall = UNIX_EPOCH + Duration::from_millis(elapsed_ms.get());
                elapsed_ms.set(elapsed_ms.get() + 100); // deterministic preemption
                wall
            },
            || {
                assert_eq!(read_count.replace(2), 1, "monotonic must be sampled last");
                boot + Duration::from_millis(elapsed_ms.get())
            },
        );
        assert_eq!(read_count.get(), 2, "don't retry or add clock reads");
        assert_eq!((wall_ns, mono_ns), (8_000_000, 108_000_000));
    }
}
