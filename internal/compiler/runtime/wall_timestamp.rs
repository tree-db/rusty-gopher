// The four qualified lexical layouts use Go's ordinary time.Parse path,
// not its RFC3339 parser. Keep parsing on source bytes and use the
// existing wall carrier, including date arithmetic and Location identity.
struct TimestampCursor<'a> {
    rest: &'a [u8],
}

enum TimestampZone {
    Utc,
    Numeric(i64),
}

enum TimestampIssue<'a> {
    Expected(&'static [u8], &'a [u8]),
    Range(&'static [u8]),
    Extra(&'a [u8]),
}

impl<'a> TimestampCursor<'a> {
    fn literal(&mut self, expected: &'static [u8]) -> Result<(), TimestampIssue<'a>> {
        if let Some(rest) = self.rest.strip_prefix(expected) {
            self.rest = rest;
            Ok(())
        } else {
            Err(TimestampIssue::Expected(expected, self.rest))
        }
    }

    fn spaces(&mut self) -> Result<(), TimestampIssue<'a>> {
        // Go's prefix scan treats runs of ASCII spaces as equivalent and
        // leaves empty input to the next field parser.
        if self.rest.first().is_some_and(|b| *b != b' ') {
            return Err(TimestampIssue::Expected(b" ", self.rest));
        }
        while let Some(rest) = self.rest.strip_prefix(b" ") {
            self.rest = rest;
        }
        Ok(())
    }

    fn digits(&mut self, field: &'static [u8], min: usize, max: usize) -> Result<i64, TimestampIssue<'a>> {
        let mut v = 0_i64;
        let mut used = 0;
        for &b in self.rest.iter().take(max) {
            if !b.is_ascii_digit() {
                break;
            }
            used += 1;
            v = v * 10 + i64::from(b - b'0');
        }
        if used < min {
            return Err(TimestampIssue::Expected(field, self.rest));
        }
        self.rest = &self.rest[used..];
        Ok(v)
    }

    fn nanoseconds(&mut self) -> i64 {
        if !matches!(self.rest.first().copied(), Some(b'.' | b',')) ||
            !self.rest.get(1).is_some_and(u8::is_ascii_digit) {
            return 0;
        }
        let mut n = 0;
        let mut total = 1;
        let mut kept = 0;
        for &byte in &self.rest[1..] {
            if !byte.is_ascii_digit() {
                break;
            }
            total += 1;
            if kept < 9 {
                n = 10 * n + i64::from(byte - b'0');
                kept += 1;
            }
        }
        self.rest = &self.rest[total..];
        for _ in kept..9 {
            n *= 10;
        }
        n
    }

    fn zone(&mut self) -> Result<TimestampZone, TimestampIssue<'a>> {
        if let Some(rest) = self.rest.strip_prefix(b"Z") {
            self.rest = rest;
            return Ok(TimestampZone::Utc);
        }
        let raw = self.rest;
        let digit_pair = |a: u8, b: u8| {
            (a.is_ascii_digit() && b.is_ascii_digit())
                .then(|| 10 * i64::from(a - b'0') + i64::from(b - b'0'))
        };
        let [sign, a, b, b':', c, d, rest @ ..] = raw else {
            return Err(TimestampIssue::Expected(b"Z07:00", raw));
        };
        let hour = digit_pair(*a, *b);
        let minute = hour.and_then(|_| digit_pair(*c, *d));
        // Go checks minute range after hour range, before surfacing a
        // digit/sign mismatch. In particular, exactly 24 and 60 are legal.
        if minute.is_some_and(|v| v > 60) {
            return Err(TimestampIssue::Range(b"time zone offset minute"));
        }
        if hour.is_some_and(|v| v > 24) {
            return Err(TimestampIssue::Range(b"time zone offset hour"));
        }
        let (Some(hour), Some(minute)) = (hour, minute) else {
            return Err(TimestampIssue::Expected(b"Z07:00", raw));
        };
        let sign = match *sign {
            b'+' => 1,
            b'-' => -1,
            _ => return Err(TimestampIssue::Expected(b"Z07:00", raw)),
        };
        self.rest = rest;
        Ok(TimestampZone::Numeric(sign * (3600 * hour + 60 * minute)))
    }
}

fn short_timestamp_fields<'a>(value: &'a [u8], sep: Option<&'static [u8]>) -> Result<Wall, TimestampIssue<'a>> {
    let mut p = TimestampCursor { rest: value };
    let year = p.digits(b"2006", 4, 4)?;
    p.literal(b"-")?;
    let month = p.digits(b"1", 1, 2)?;
    if !(1..=12).contains(&month) {
        return Err(TimestampIssue::Range(b"month"));
    }
    p.literal(b"-")?;
    let day = p.digits(b"2", 1, 2)?;
    let (hour, minute, second, nanos, zone) = if let Some(s) = sep {
        if s == b" " {
            p.spaces()?;
        } else {
            p.literal(s)?;
        }
        let hour = p.digits(b"15", 1, 2)?;
        if hour >= 24 {
            return Err(TimestampIssue::Range(b"hour"));
        }
        p.literal(b":")?;
        let minute = p.digits(b"4", 1, 2)?;
        if minute >= 60 {
            return Err(TimestampIssue::Range(b"minute"));
        }
        p.literal(b":")?;
        let second = p.digits(b"5", 1, 2)?;
        if second >= 60 {
            return Err(TimestampIssue::Range(b"second"));
        }
        let nanos = p.nanoseconds();
        let zone = if s == b" " { TimestampZone::Utc } else { p.zone()? };
        (hour, minute, second, nanos, zone)
    } else {
        (0, 0, 0, 0, TimestampZone::Utc)
    };
    if !p.rest.is_empty() {
        return Err(TimestampIssue::Extra(p.rest));
    }
    let days = match month {
        4 | 6 | 9 | 11 => 30,
        2 if year % 4 == 0 && (year % 100 != 0 || year % 400 == 0) => 29,
        2 => 28,
        _ => 31,
    };
    if day == 0 || day > days {
        return Err(TimestampIssue::Range(b"day"));
    }
    let location = match zone {
        TimestampZone::Utc => Location::utc(),
        TimestampZone::Numeric(offset) => {
            let local = Location::pinned_local_utc();
            if offset == 0 { local } else { Location::fixed(Str::new(b""), offset) }
        }
    };
    Ok(Wall::date_in([year, month, day, hour, minute, second, nanos], location))
}

fn short_timestamp_issue(layout: &[u8], value: &[u8], issue: TimestampIssue<'_>) -> Str {
    let mut out = b"parsing time ".to_vec();
    quote_time_parse(&mut out, value);
    match issue {
        TimestampIssue::Expected(field, remaining) => {
            out.extend_from_slice(b" as ");
            quote_time_parse(&mut out, layout);
            out.extend_from_slice(b": cannot parse ");
            quote_time_parse(&mut out, remaining);
            out.extend_from_slice(b" as ");
            quote_time_parse(&mut out, field);
        }
        TimestampIssue::Range(field) => {
            out.extend_from_slice(b": ");
            out.extend_from_slice(field);
            out.extend_from_slice(b" out of range");
        }
        TimestampIssue::Extra(remaining) => {
            out.extend_from_slice(b": extra text: ");
            quote_time_parse(&mut out, remaining);
        }
    }
    Str::new(&out)
}

pub(crate) fn parse_short_timestamp(layout: &Str, value: &Str) -> (Wall, Option<Str>) {
    let layout = layout.bytes();
    let sep: Option<&'static [u8]> = match layout {
        b"2006-1-2T15:4:5.999999999Z07:00" => Some(b"T"),
        b"2006-1-2t15:4:5.999999999Z07:00" => Some(b"t"),
        b"2006-1-2 15:4:5.999999999" => Some(b" "),
        b"2006-1-2" => None,
        _ => unreachable!("unproved stock wall timestamp layout"),
    };
    let bytes = value.bytes();
    match short_timestamp_fields(bytes, sep) {
        Ok(wall) => (wall, None),
        Err(issue) => (Wall::default(), Some(short_timestamp_issue(layout, bytes, issue))),
    }
}

impl Wall {
    pub(crate) fn format_rfc3339(&self, nano: bool) -> Str {
        let (year, month, day) = self.date();
        let (hour, minute, second) = self.clock();
        let sign = if year < 0 { "-" } else { "" };
        let year = year.unsigned_abs();
        let mut out = format!("{sign}{year:04}-{month:02}-{day:02}T{hour:02}:{minute:02}:{second:02}");
        if nano && self.nanos != 0 {
            let fraction = format!("{:09}", self.nanos);
            out.push('.');
            out.push_str(fraction.trim_end_matches('0'));
        }
        if self.location.offset == 0 {
            out.push('Z');
        } else {
            let offset = self.location.offset / 60;
            let sign = if offset < 0 { '-' } else { '+' };
            let offset = offset.unsigned_abs();
            out.push_str(&format!("{sign}{:02}:{:02}", offset / 60, offset % 60));
        }
        Str::new(out.as_bytes())
    }
}
