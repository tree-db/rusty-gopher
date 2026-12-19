
use std::fmt;
use std::time::{Instant, SystemTime, UNIX_EPOCH};

const B: i128 = 1_000_000_000;

#[derive(Clone, Copy)]
pub(crate) struct Stamp {
    ns: i128,
    monotonic: Option<u128>,
}

impl Stamp {
    fn checked(ns: i128, monotonic: Option<u128>) -> Self {
        let seconds = ns.div_euclid(B);
        assert!((-62_135_596_800..=253_402_300_799).contains(&seconds), "UTC calendar outside 0001..9999");
        Self { ns, monotonic }
    }

    pub(crate) fn now(start: &Instant) -> Self {
        let wall = SystemTime::now();
        let monotonic = start.elapsed().as_nanos();
        let ns = match wall.duration_since(UNIX_EPOCH) {
            Ok(d) => d.as_nanos() as i128,
            Err(e) => -(e.duration().as_nanos() as i128),
        };
        // Stock Go retains a monotonic value only in its 33-bit wall
        // seconds window anchored at 1885-01-01 UTC.
        let sec = ns.div_euclid(B);
        let mono = (-2_682_288_000..(-2_682_288_000 + (1i128 << 33))).contains(&sec).then_some(monotonic);
        Self::checked(ns, mono)
    }

    pub(crate) fn from_unix(sec: i64, ns: i64) -> Self {
        Self::checked(i128::from(sec) * B + i128::from(ns), None)
    }
    pub(crate) fn from_split(units: i64, per_second: i64) -> Self {
        Self::checked(i128::from(units) * (B / i128::from(per_second)), None)
    }
    pub(crate) fn unix(self) -> i64 { self.ns.div_euclid(B) as i64 }
    pub(crate) fn unix_milli(self) -> i64 { self.ns.div_euclid(1_000_000) as i64 }
    pub(crate) fn unix_micro(self) -> i64 { self.ns.div_euclid(1_000) as i64 }
    pub(crate) fn unix_nano(self) -> i64 { self.ns as i64 }
}

// Gregorian days from Unix epoch, using March-based 400-year cycles.
// Positive day-of-era arithmetic also covers dates before the epoch.
fn civil(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let d = z.rem_euclid(146_097);
    let y = (d - d / 1_460 + d / 36_524 - d / 146_096) / 365;
    let doy = d - (365 * y + y / 4 - y / 100);
    let march_month = (5 * doy + 2) / 153;
    let m = march_month + if march_month < 10 { 3 } else { -9 };
    (era * 400 + y + if m <= 2 { 1 } else { 0 }, m, doy - (153 * march_month + 2) / 5 + 1)
}

impl fmt::Display for Stamp {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        let sec = self.unix();
        let (y, m, d) = civil(sec.div_euclid(86_400));
        let t = sec.rem_euclid(86_400);
        write!(f, "{y:04}-{m:02}-{d:02} {:02}:{:02}:{:02}", t / 3600, t / 60 % 60, t % 60)?;
        let mut ns = self.ns.rem_euclid(B);
        if ns != 0 {
            let mut digits = 9_usize;
            while ns % 10 == 0 {
                ns /= 10;
                digits -= 1;
            }
            write!(f, ".{ns:0digits$}")?;
        }
        f.write_str(" +0000 UTC")?;
        if let Some(ns) = self.monotonic {
            write!(f, " m=+{}.{:09}", ns / (B as u128), ns % (B as u128))?;
        }
        Ok(())
    }
}

impl Stamp {
    pub(crate) fn year(self) -> i64 { civil(self.unix().div_euclid(86_400)).0 }
    pub(crate) fn month(self) -> i64 { civil(self.unix().div_euclid(86_400)).1 }
    pub(crate) fn day(self) -> i64 { civil(self.unix().div_euclid(86_400)).2 }
    pub(crate) fn hour(self) -> i64 { self.unix().rem_euclid(86_400) / 3600 }
    pub(crate) fn minute(self) -> i64 { self.unix().rem_euclid(3600) / 60 }
    pub(crate) fn second(self) -> i64 { self.unix().rem_euclid(60) }
    pub(crate) fn nanosecond(self) -> i64 { self.ns.rem_euclid(B) as i64 }
    pub(crate) fn weekday(self) -> i64 { (self.unix().div_euclid(86_400) + 4).rem_euclid(7) }
    pub(crate) fn location_utc(self) -> &'static str { "UTC" }

    fn difference(self, rhs: Self) -> i128 {
        match (self.monotonic, rhs.monotonic) {
            (Some(a),Some(b)) => (a as i128) - (b as i128),
            _ => self.ns - rhs.ns,
        }
    }
    pub(crate) fn before(self, rhs: Self) -> bool { self.difference(rhs) < 0 }
    pub(crate) fn after(self, rhs: Self) -> bool { self.difference(rhs) > 0 }
    pub(crate) fn equal(self, rhs: Self) -> bool { self.difference(rhs) == 0 }
    pub(crate) fn sub(self, rhs: Self) -> i64 {
        self.difference(rhs).clamp(i64::MIN as i128, i64::MAX as i128) as i64
    }
    pub(crate) fn add_wall(self, d: i64) -> Self {
        assert!(self.monotonic.is_none(), "proved wall-only stamp");
        Self::checked(self.ns + i128::from(d), None)
    }
}

pub(crate) fn month_text(m: i64) -> &'static str {
    ["January","February","March","April","May","June","July","August",
     "September","October","November","December"][(m-1) as usize]
}
pub(crate) fn weekday_text(d: i64) -> &'static str {
    ["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"][d as usize]
}
pub(crate) fn duration_units(value: i64, unit: i64) -> f64 {
    (value / unit) as f64 + ((value % unit) as f64) / (unit as f64)
}

impl Stamp {
    pub(crate) fn from_parse_utc(sec: i64, nsec: i64) -> Self {
        // Go Parse without a year returns year 0000. The general
        // constructors and Add retain their original 0001..9999 proof.
        assert!((-62_167_219_200..=253_402_300_799).contains(&sec));
        assert!((0..1_000_000_000).contains(&nsec));
        Self { ns: i128::from(sec) * B + i128::from(nsec), monotonic: None }
    }

    fn layout_parts(self) -> (i64, i64, i64, i64, i64, i64) {
        let secs = self.unix();
        let (y, m, d) = civil(secs.div_euclid(86_400));
        let t = secs.rem_euclid(86_400);
        (y, m, d, t / 3600, t / 60 % 60, t % 60)
    }

    pub(crate) fn layout_rfc3339(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}Z")
    }

    pub(crate) fn layout_clock(self) -> String {
        let (_, _, _, hh, mm, _) = self.layout_parts();
        let shown = match hh % 12 { 0 => 12, n => n };
        let ampm = if hh < 12 {"AM"} else {"PM"};
        format!("{shown}:{mm:02}{ampm}")
    }

    pub(crate) fn layout_calendar(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        let months = ["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"];
        let weekdays = ["Sun","Mon","Tue","Wed","Thu","Fri","Sat"];
        let wk = weekdays[(self.unix().div_euclid(86_400) + 4).rem_euclid(7) as usize];
        let mon = months[(m - 1) as usize];
        format!("{wk} {mon} {d:2} {hh:02}:{mm:02}:{ss:02} {y:04}")
    }

    pub(crate) fn layout_frac_utc(self) -> String {
        let (y, m, d, hh, mm, ss) = self.layout_parts();
        // Layout .999999 truncates to six digits then strips trailing
        // zeros, including the decimal point when all six are zero.
        let us = self.ns.rem_euclid(B) / 1000;
        let mut s = format!("{y:04}-{m:02}-{d:02}T{hh:02}:{mm:02}:{ss:02}");
        if us != 0 {
            let frac = format!("{us:06}");
            s.push('.');
            s.push_str(frac.trim_end_matches('0'));
        }
        s.push_str("+00:00");
        s
    }
}

pub(crate) fn layout_line(bytes: &[u8]) {
    use std::io::Write as _;
    let mut out = std::io::stdout().lock();
    let _ = out.write_all(bytes);
    let _ = out.write_all(b"\n");
}
