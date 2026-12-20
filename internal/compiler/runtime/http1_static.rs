use crate::go_string::Str;

pub struct Request {
    headers: Vec<(Str, Vec<Str>)>,
}

impl Request {
    pub fn from_headers<'a>(headers: impl IntoIterator<Item = (&'a str, &'a [u8])>) -> Self {
        let mut groups: Vec<(Str, Vec<Str>)> = Vec::new();
        for (raw_name, value) in headers {
            if raw_name.eq_ignore_ascii_case("host") {
                continue;
            }
            let mut title = Vec::with_capacity(raw_name.len());
            let mut first_in_word = true;
            for byte in raw_name.bytes() {
                title.push(if first_in_word {
                    byte.to_ascii_uppercase()
                } else {
                    byte.to_ascii_lowercase()
                });
                first_in_word = byte == b'-';
            }
            let val = Str::new(value);
            if let Some((_, previous)) = groups.iter_mut().find(|(key, _)| key.bytes() == title) {
                previous.push(val);
            } else {
                groups.push((Str::new(&title), vec![val]));
            }
        }
        // The pinned Go request parser applies fixPragmaCacheControl after
        // grouping. Only the first exact value counts; an explicitly present
        // Cache-Control key (even one with an empty value) wins.
        let first_pragma_is_no_cache = groups.iter()
            .find(|(key, _)| key.bytes() == b"Pragma")
            .and_then(|(_, values)| values.first())
            .is_some_and(|value| value.bytes() == b"no-cache");
        if first_pragma_is_no_cache
            && !groups.iter().any(|(key, _)| key.bytes() == b"Cache-Control")
        {
            groups.push((Str::new(b"Cache-Control"), vec![Str::new(b"no-cache")]));
        }
        Self { headers: groups }
    }

    // Order across distinct names is intentionally unspecified, as in Go.
    // Values for a single name retain their original receive order.
    pub fn headers(&self) -> &[(Str, Vec<Str>)] {
        &self.headers
    }
}

#[derive(Clone, Copy)]
pub enum Handler {
    Text(fn(&mut TextResponseWriter, &Request)),
    Context(fn() -> &'static ContextPlan),
}

pub struct ContextPlan {
    pub start: &'static [u8],
    pub end: &'static [u8],
    pub cancel_prefix: &'static [u8],
    pub success: &'static [u8],
    pub success_mime: Option<&'static str>,
    pub delay_ns: u64,
    pub cancel_status: u16,
}

pub struct Route {
    pub path: &'static str,
    pub handler: Handler,
    pub mime: ResponseMime,
}

pub enum ResponseMime {
    Static(Option<&'static str>),
    HeaderEcho,
}

pub struct Routes<'a>(&'a [Route]);

fn clean_ascii_path(path: &str) -> bool {
    path.starts_with('/')
        && !path.contains("//")
        && path.bytes().all(|byte| {
            byte.is_ascii_alphanumeric() || matches!(byte, b'/' | b'.' | b'-' | b'_' | b'~')
        })
        && path.split('/').all(|segment| segment != "." && segment != "..")
}

impl<'a> Routes<'a> {
    pub fn checked(routes: &'a [Route]) -> Result<Self, &'static str> {
        for (i, entry) in routes.iter().enumerate() {
            if !clean_ascii_path(entry.path) || entry.path.ends_with('/') {
                return Err("only canonical exact-path routes without a trailing slash are supported");
            }
            if routes[..i].iter().any(|p| p.path == entry.path) {
                return Err("duplicate route");
            }
        }
        Ok(Self(routes))
    }

    fn uses_context(&self) -> bool {
        self.0.iter().any(|route| matches!(route.handler, Handler::Context(_)))
    }

    fn context_plan(&self, path: &str) -> Option<&'static ContextPlan> {
        if !clean_ascii_path(path) { return None; }
        self.0.iter().find_map(|route| match route.handler {
            Handler::Context(plan) if route.path == path => Some(plan()),
            _ => None,
        })
    }

    pub fn dispatch(&self, path: &str, request: &Request) -> Reply {
        if !clean_ascii_path(path) {
            // Explicit scope boundary: not Go's full cleaning/escaped routing.
            return Reply::error(501, b"path outside the HTTP/1 probe profile\n");
        }
        if let Some(route) = self.0.iter().find(|r| r.path == path) {
            let mut writer = TextResponseWriter { bytes: Vec::new(), overflow: false };
            match route.handler {
                Handler::Text(handler) => handler(&mut writer, request),
                Handler::Context(_) => return Reply::error(500, b"request context transport absent\n"),
            }
            if writer.overflow {
                Reply::error(500, b"response exceeds the HTTP/1 probe profile bound\n")
            } else {
                let mime = if writer.bytes.is_empty() { None } else {
                    match route.mime {
                        ResponseMime::Static(mime) => mime,
                        ResponseMime::HeaderEcho => {
                            // Under the pinned Go sniff table, canonical header
                            // name + colon plus legal HTTP field values excludes
                            // all non-text signatures except this two-byte mask.
                            // Header value bytes alone can trigger that mask.
                            if writer.bytes.get(34..36) == Some(&b"LP"[..]) {
                                Some("application/vnd.ms-fontobject")
                            } else {
                                Some("text/plain; charset=utf-8")
                            }
                        }
                    }
                };
                Reply { status: 200, nosniff: false, body: writer.bytes, mime }
            }
        } else {
            Reply::error(404, b"404 page not found\n")
        }
    }
}

pub struct TextResponseWriter {
    bytes: Vec<u8>,
    overflow: bool,
}

impl TextResponseWriter {
    // This adapter is for proven plain-text formatted responses only. Support
    // for arbitrary Go ResponseWriter writes/content sniffing is not implied.
    pub fn write_text(&mut self, piece: &[u8]) {
        if self.overflow || piece.len() > 128 * 1024 - self.bytes.len() {
            self.overflow = true;
        } else {
            self.bytes.extend_from_slice(piece);
        }
    }
}

pub struct Reply {
    pub status: u16,
    pub nosniff: bool,
    pub body: Vec<u8>,
    pub mime: Option<&'static str>,
}

impl Reply {
    pub fn error(status: u16, body: &[u8]) -> Self {
        Self { status, nosniff: true, body: body.to_vec(), mime: Some("text/plain; charset=utf-8") }
    }
}

mod backend;
pub use backend::listen_and_serve;
