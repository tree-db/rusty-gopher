#[cfg(not(all(target_os = "linux", target_arch = "x86_64", target_pointer_width = "64")))]
compile_error!("native local clock requires Linux x86_64 with 64-bit pointers");

use std::{
    ffi::OsStr,
    fs::{self, OpenOptions},
    io::{self, Read, Write},
    os::unix::{ffi::OsStrExt, fs::{MetadataExt, OpenOptionsExt}},
    path::{Path, PathBuf},
    sync::OnceLock,
    time::{SystemTime, UNIX_EPOCH},
};

const LIMIT: u64 = 1 << 20;
const ZONE_TREE: &str = "/usr/share/zoneinfo";
const O_NOFOLLOW: i32 = 0o400000;
const O_NONBLOCK: i32 = 0o4000;

fn recognize(raw: &[u8]) -> Option<&'static str> {
    match raw {
        b"Etc/UTC" => Some("Etc/UTC"),
        b"Pacific/Honolulu" => Some("Pacific/Honolulu"),
        b"Asia/Kathmandu" => Some("Asia/Kathmandu"),
        b"America/New_York" => Some("America/New_York"),
        b"Europe/Berlin" => Some("Europe/Berlin"),
        _ => None,
    }
}

struct Zone {
    offset: i32,
    name: Vec<u8>,
}

enum Tail {
    None,
    Fixed(Zone),
    Other,
}

struct Tzif {
    zones: Vec<Zone>,
    at: Vec<(i64, usize)>,
    tail: Tail,
}

impl Tzif {
    fn zone_at(&self, at: i64) -> Option<&Zone> {
        if self.at.is_empty() {
            if self.zones.len() != 1 {
                return None;
            }
            return self.tail_value(&self.zones[0]);
        }
        let n = self.at.partition_point(|(s,_)| *s <= at);
        if n == 0 {
            // Historical lookupFirstZone needs additional Go rules.
            return None;
        }
        let zone = &self.zones[self.at[n-1].1];
        if n == self.at.len() {
            // From the last explicit transition (inclusive), Go uses
            // the footer when it parses. Only verified fixed tails are
            // currently admitted; no approximate daylight rules.
            self.tail_value(zone)
        } else {
            Some(zone)
        }
    }

    fn offset_at(&self, at: i64) -> Option<i32> {
        self.zone_at(at).map(|z|z.offset)
    }

    fn tail_value<'a>(&'a self, explicit: &'a Zone) -> Option<&'a Zone> {
        match &self.tail {
            Tail::None => Some(explicit),
            Tail::Fixed(zone) if zone.offset == explicit.offset => Some(zone),
            _ => None,
        }
    }
}

fn number(data: &[u8], from: &mut usize) -> Option<i32> {
    let start = *from;
    let mut n = 0i32;
    while *from < data.len() && data[*from].is_ascii_digit() {
        n = n.checked_mul(10)?.checked_add(i32::from(data[*from] - b'0'))?;
        *from += 1;
    }
    (*from != start).then_some(n)
}

fn fixed_tail(data: &[u8]) -> Option<Zone> {
    let mut at;
    let name;
    if data.first() == Some(&b'<') {
        let end = data.iter().position(|&b| b == b'>')?;
        if end < 4 || !data[1..end].iter().all(|b| b.is_ascii_alphanumeric() || matches!(*b,b'+'|b'-')) {
            return None;
        }
        name = &data[1..end];
        at = end+1;
    } else {
        at = data.iter().take_while(|b| b.is_ascii_alphabetic()).count();
        if at < 3 { return None; }
        name = &data[..at];
    }
    // POSIX signs describe what to add to local to get UTC. Reverse for
    // Go zone offsets. Known fixed footers include HST10 and <+0545>-5:45.
    let mut sign = -1;
    if data.get(at) == Some(&b'-') {
        sign = 1;
        at += 1;
    } else if data.get(at) == Some(&b'+') {
        at += 1;
    }
    let hour = number(data, &mut at)?;
    if hour > 24 { return None; }
    let mut offset = hour * 3600;
    for unit in [60, 1] {
        if data.get(at) != Some(&b':') { break; }
        at += 1;
        let item = number(data, &mut at)?;
        if item > 59 { return None; }
        offset += item * unit;
    }
    (at == data.len() && offset <= 86400).then(||Zone { offset: sign*offset, name: name.to_vec() })
}

struct Header {
    width: usize,
    gmt: usize,
    std: usize,
    leaps: usize,
    times: usize,
    types: usize,
    abbrev: usize,
}

fn header(data: &[u8], width: usize, version: u8) -> Option<Header> {
    if data.get(..4)? != b"TZif" || *data.get(4)? != version || data.get(5..20)?.iter().any(|&b| b != 0) {
        return None;
    }
    let get = |at| -> Option<usize> {
        let bytes = data.get(at..at+4)?.try_into().ok()?;
        usize::try_from(u32::from_be_bytes(bytes)).ok()
    };
    let h = Header {width,gmt:get(20)?,std:get(24)?,leaps:get(28)?,times:get(32)?,types:get(36)?,abbrev:get(40)?};
    if h.leaps != 0 || h.times > 8192 || h.types == 0 || h.types > 256 ||
        h.abbrev == 0 || h.abbrev > 8192 || (h.gmt != 0 && h.gmt != h.types) ||
        (h.std != 0 && h.std != h.types) {
        return None;
    }
    Some(h)
}

impl Header {
    fn block_len(&self) -> usize {
        // Every field was bounded before this arithmetic.
        self.times * (self.width + 1) + self.types * 6 + self.abbrev + self.std + self.gmt
    }
}

fn parse(data: &[u8]) -> Option<Tzif> {
    let version = *data.get(4)?;
    if !matches!(version,0|b'2'|b'3') {
        return None;
    }
    let first = header(data, 4, version)?;
    let (body,h) = if version == 0 {
        (data.get(44..)?,first)
    } else {
        let second = data.get(44+first.block_len()..)?;
        (second.get(44..)?,header(second,8,version)?)
    };
    let offsets_at = h.times * (h.width+1);
    let names_at = offsets_at+h.types*6;
    let names = body.get(names_at..names_at+h.abbrev)?;
    let flags = body.get(names_at+h.abbrev..h.block_len())?;
    if flags.iter().any(|&x| x > 1) { return None; }
    let mut zones = Vec::with_capacity(h.types);
    for i in 0..h.types {
        let row = body.get(offsets_at+i*6..offsets_at+(i+1)*6)?;
        let offset = i32::from_be_bytes(row[..4].try_into().ok()?);
        let abbrev = names.get(usize::from(row[5])..)?;
        let end = abbrev.iter().position(|&x|x==0)?;
        if !(-86400..=86400).contains(&offset) || row[4] > 1 {
            return None;
        }
        zones.push(Zone{offset,name:abbrev[..end].to_vec()});
    }
    let mut at = Vec::with_capacity(h.times);
    for i in 0..h.times {
        let raw = body.get(i*h.width..(i+1)*h.width)?;
        let when = if h.width == 8 {i64::from_be_bytes(raw.try_into().ok()?)}
            else {i64::from(i32::from_be_bytes(raw.try_into().ok()?))};
        let kind = usize::from(*body.get(h.times*h.width+i)?);
        if kind >= zones.len() || at.last().is_some_and(|(old,_)| when <= *old) {
            return None;
        }
        at.push((when,kind));
    }
    let rest = body.get(h.block_len()..)?;
    let tail = if rest.is_empty() || (version != 0 && rest == b"\n\n") {
        Tail::None
    } else {
        if version == 0 || !(2..=258).contains(&rest.len()) ||
            rest.first()!=Some(&b'\n') || rest.last()!=Some(&b'\n') ||
            !rest[1..rest.len()-1].iter().all(|&b| (32..=126).contains(&b)){
            return None;
        }
        fixed_tail(&rest[1..rest.len()-1]).map_or(Tail::Other,Tail::Fixed)
    };
    Some(Tzif{zones,at,tail})
}

enum Local {
    Utc,
    Tzif(Tzif),
}

fn data_path(path: &Path, default_local: bool) -> Result<PathBuf,&'static str> {
    let real = path.canonicalize().map_err(|_| "zone path is not available")?;
    if default_local && real == Path::new("/etc/localtime") {
        return Ok(real);
    }
    let name = real.strip_prefix(ZONE_TREE).map_err(|_| "zone symlink leaves approved system tree")?;
    recognize(name.as_os_str().as_bytes()).ok_or("zone symlink does not target a recognized file")?;
    Ok(real)
}

fn bounded_file(path: &Path) -> Result<Vec<u8>,&'static str> {
    let pre = fs::symlink_metadata(path).map_err(|_| "zone metadata is not available")?;
    if !pre.is_file() || pre.len()>LIMIT {return Err("zone is not a bounded regular TZif file");}
    let file = OpenOptions::new().read(true).custom_flags(O_NOFOLLOW|O_NONBLOCK)
        .open(path).map_err(|_| "zone file could not be opened without following a symlink")?;
    let live = file.metadata().map_err(|_| "zone descriptor metadata is not available")?;
    if !live.is_file() || live.dev()!=pre.dev() || live.ino()!=pre.ino() || live.len()>LIMIT {
        return Err("zone descriptor differs from inspected bounded regular file");
    }
    let mut data = Vec::new();
    file.take(LIMIT+1).read_to_end(&mut data).map_err(|_| "zone file could not be read")?;
    if data.len() as u64 > LIMIT || data.len() as u64 != live.len() {
        return Err("zone changed while being read");
    }
    Ok(data)
}

fn missing_default(goroot_override: bool) -> Result<Local,&'static str> {
    // Stock Go's pinned zone archive has no localtime entry.
    if goroot_override { Err("missing /etc/localtime with GOROOT override") }
    else { Ok(Local::Utc) }
}

fn parse_profile() -> Result<Local,&'static str> {
    if std::env::var_os("TZDIR").is_some() || std::env::var_os("ZONEINFO").is_some() {
        return Err("TZDIR and ZONEINFO overrides are outside this profile");
    }
    let tz=std::env::var_os("TZ");
    let file=match tz.as_deref().map(OsStr::as_bytes){
        Some(b"" | b"UTC") => return Ok(Local::Utc),
        Some(raw) => {
            let known=recognize(raw).ok_or("TZ is not UTC or an approved named system zone")?;
            data_path(&Path::new(ZONE_TREE).join(known),false)?
        }
        None => {
            let default=Path::new("/etc/localtime");
            match fs::symlink_metadata(default){
                Ok(_)=>data_path(default,true)?,
                Err(e) if e.kind()==io::ErrorKind::NotFound => {
                    return missing_default(std::env::var_os("GOROOT").is_some());
                }
                Err(_)=>return Err("system localtime metadata is not available"),
            }
        }
    };
    let bytes=bounded_file(&file)?;
    parse(&bytes).map(Local::Tzif).ok_or("unsupported or malformed TZif zone")
}

fn unsupported(reason: &str) -> ! {
    let _ = io::stdout().flush();
    let mut stderr=io::stderr().lock();
    let _=writeln!(&mut stderr,"unsupported local clock profile: {reason}");
    let _=stderr.flush();
    std::process::exit(2)
}

static LOCAL: OnceLock<Local> = OnceLock::new();

fn offset_at(at:i64)->i32{
    let local=LOCAL.get_or_init(||parse_profile().unwrap_or_else(|e|unsupported(e)));
    match local {
        Local::Utc=>0,
        Local::Tzif(zone)=>zone.offset_at(at).unwrap_or_else(||unsupported("instant is outside supported TZif transitions and fixed tail")),
    }
}

// Ticker Time.String requires the very same qualified local zone at
// the accepted scheduled instant, including that TZif type's abbreviation.
pub(crate) fn ticker_zone(at:i64)->(i32,&'static [u8]){
    let local=LOCAL.get_or_init(||parse_profile().unwrap_or_else(|e|unsupported(e)));
    match local{
        Local::Utc=>(0,b"UTC"),
        Local::Tzif(zone)=>{
            let value=zone.zone_at(at).unwrap_or_else(||unsupported("instant is outside supported TZif transitions and fixed tail"));
            if value.name.is_empty() || !value.name.iter().all(|&c|c.is_ascii_alphanumeric() || matches!(c,b'+'|b'-'))
                || value.offset % 60 != 0 {
                unsupported("ticker formatting requires a named whole-minute zone");
            }
            (value.offset,&value.name)
        }
    }
}

fn local_parts(secs:i64,offset:i32)->(i64,i64){
    let civil=i128::from(secs)+i128::from(offset);
    let weekday=(civil.div_euclid(86400)+4).rem_euclid(7) as i64;
    let hour=(civil.rem_euclid(86400)/3600) as i64;
    (weekday,hour)
}

#[derive(Clone,Copy)]
pub(crate) struct Stamp(i64);
impl Stamp {
    pub(crate) fn now()->Self{
        let secs=match SystemTime::now().duration_since(UNIX_EPOCH){
            Ok(d)=>i128::from(d.as_secs()),
            Err(e)=>-i128::from(e.duration().as_secs())-if e.duration().subsec_nanos() != 0 {1}else{0},
        };
        Self(i64::try_from(secs).unwrap_or_else(|_|unsupported("native Unix timestamp is outside i64")))
    }

    pub(crate) fn hour(self)->i64 {local_parts(self.0,offset_at(self.0)).1}
    pub(crate) fn weekday(self)->i64 {local_parts(self.0,offset_at(self.0)).0}
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn ordinary_epoch_and_nonhour_midnight() {
        assert_eq!(local_parts(-1,0),(3,23)); // Wednesday before Unix epoch.
        assert_eq!(local_parts(0,0),(4,0));
        assert_eq!(local_parts(65700-1,20700),(4,23)); // just before Kathmandu midnight.
        assert_eq!(local_parts(65700,20700),(5,0));
        assert_eq!(local_parts(35999,-36000),(3,23));
        assert_eq!(local_parts(36000,-36000),(4,0));
        assert_eq!(local_parts(172800,0),(6,0));
        assert_eq!(local_parts(259200,0),(0,0)); // Saturday to Sunday.
    }

    fn block(width:usize,version:u8)->Vec<u8>{
        let mut data=b"TZif".to_vec();
        data.push(version);
        data.extend([0;15]);
        for n in [0i32,0,0,2,2,4]{data.extend(n.to_be_bytes());}
        for at in [0i64,100]{
            if width==4{data.extend((at as i32).to_be_bytes());}
            else{data.extend(at.to_be_bytes());}
        }
        data.extend([0,1]);
        data.extend(0i32.to_be_bytes());
        data.extend([0,0]);
        data.extend(20700i32.to_be_bytes());
        data.extend([0,0]);
        data.extend(b"XYZ\0");
        data
    }

    #[test]
    fn absent_stock_localtime_fallback_is_not_an_override() {
        assert!(matches!(missing_default(false), Ok(Local::Utc)));
        assert!(matches!(missing_default(true), Err("missing /etc/localtime with GOROOT override")));
    }

    #[test]
    fn explicit_transition_and_dynamic_eof_boundary() {
        let mut data=block(4,b'2');
        data.extend(block(8,b'2'));
        data.extend(b"\nEST5EDT,M3.2.0,M11.1.0\n");
        let tz=parse(&data).unwrap();
        assert_eq!(tz.offset_at(-1),None);
        assert_eq!(tz.offset_at(0),Some(0));
        assert_eq!(tz.offset_at(99),Some(0));
        assert_eq!(tz.offset_at(100),None);
        assert_eq!(tz.offset_at(101),None);
        let mut fixed=block(4,b'2');
        fixed.extend(block(8,b'2'));
        fixed.extend(b"\n<+0545>-5:45\n");
        let tz=parse(&fixed).unwrap();
        assert_eq!(tz.offset_at(100),Some(20700));
        assert_eq!(tz.zone_at(99).unwrap().name.as_slice(),b"XYZ");
        assert_eq!(tz.zone_at(100).unwrap().name.as_slice(),b"+0545");
        assert_eq!(tz.offset_at(i64::MAX),Some(20700));
        fixed[28..32].copy_from_slice(&1i32.to_be_bytes()); // leap data is not supported.
        assert!(parse(&fixed).is_none());
        for i in 0..44{assert!(parse(&fixed[..i]).is_none());}
    }
}
