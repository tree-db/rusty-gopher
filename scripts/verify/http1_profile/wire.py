"""Bounded exact fixture wire comparison. No registry or external network."""
import errno
import http.client
import io
import os
import re
import select
import socket
import subprocess
import time

TEXT="text/plain; charset=utf-8"
FONT="application/vnd.ms-fontobject"
CASES=(
    ("query-route",b"GET",b"/hello?tag=1",(),True,200,TEXT,b"hello\n",6),
    ("methodless-post",b"POST",b"/hello",((b"Content-Length",b"0"),),True,200,TEXT,b"hello\n",6),
    ("head",b"HEAD",b"/hello",(),True,200,TEXT,b"",6),
    ("not-found",b"GET",b"/not-found",(),True,404,TEXT,b"404 page not found\n",19),
    ("repeated-raw-headers",b"GET",b"/headers",(
        (b"x-rg-opaque",b"first \xff"),(b"X-RG-OPAQUE",b"second \xfe"),
        (b"x-other",b"remaining"),(b"x-rg-opaque",b"last")),True,200,TEXT,None,98),
    ("connection-only-headers",b"GET",b"/headers",(),True,200,TEXT,None,18),
    ("host-only-empty-headers",b"GET",b"/headers",(),False,200,None,b"",0),
    ("masked-font-sniff",b"GET",b"/headers",((b"x-mime",b"a"*26+b"LP"),),False,200,FONT,b"X-Mime: "+b"a"*26+b"LP\n",37),
)

# Expectations for header echoes are maps only across *names*. Each list's
# order is wire-visible Go Header value order.
EXTRA_HEADER_MAPS={
    "pragma-alone":{"Pragma":[b"no-cache"], "Cache-Control":[b"no-cache"]},
    "pragma-first-no-cache":{"Pragma":[b"no-cache",b"later"], "Cache-Control":[b"no-cache"]},
    "pragma-second-no-cache":{"Pragma":[b"first",b"no-cache"]},
    "pragma-mixed-case":{"Pragma":[b"No-Cache"]},
    "pragma-not-a-token-match":{"Pragma":[b"no-cache, other"]},
    "pragma-cache-control-empty":{"Pragma":[b"no-cache"], "Cache-Control":[b""]},
    "pragma-cache-control-present":{"Pragma":[b"no-cache"], "Cache-Control":[b"max-age=7"]},
}

NEW_PRAGMA_HEADERS={
    "pragma-alone":((b"Pragma",b"no-cache"),),
    "pragma-first-no-cache":((b"pragma",b"no-cache"),(b"PRAGMA",b"later")),
    "pragma-second-no-cache":((b"pragma",b"first"),(b"PRAGMA",b"no-cache")),
    "pragma-mixed-case":((b"Pragma",b"No-Cache"),),
    "pragma-not-a-token-match":((b"Pragma",b"no-cache, other"),),
    "pragma-cache-control-empty":((b"Pragma",b"no-cache"),(b"CACHE-CONTROL",b"")),
    "pragma-cache-control-present":((b"Pragma",b"no-cache"),(b"Cache-Control",b"max-age=7")),
}

def echo_size(fields):
    return sum(len(k)+len(v)+3 for k,values in fields.items() for v in values)

CASES=CASES + tuple(
    (name,b"GET",b"/headers",headers,False,200,TEXT,None,echo_size(EXTRA_HEADER_MAPS[name]))
    for name,headers in NEW_PRAGMA_HEADERS.items()
)

# "X-Size: " + LF uses nine bytes. One echoed line lets us compare
# exact payload and framing without relying on cross-name map order.
BOUNDARY_2048=b"x"*2039
BOUNDARY_2049=b"x"*2040
SIZE2049_WITH_CLOSE=b"x"*(2040-18)
EXTRA_HEADER_MAPS["get-2049-close"]={"X-Size":[SIZE2049_WITH_CLOSE],"Connection":[b"close"]}
CHUNKED={"get-2049","get-2049-close"}
CASES=CASES+(
    ("head-host-only-empty",b"HEAD",b"/headers",(),False,200,None,b"",None),
    ("get-2048",b"GET",b"/headers",((b"X-Size",BOUNDARY_2048),),False,200,TEXT,b"X-Size: "+BOUNDARY_2048+b"\n",2048),
    ("get-2049",b"GET",b"/headers",((b"X-Size",BOUNDARY_2049),),False,200,TEXT,b"X-Size: "+BOUNDARY_2049+b"\n",None),
    ("get-2049-close",b"GET",b"/headers",((b"X-Size",SIZE2049_WITH_CLOSE),),True,200,TEXT,None,None),
    ("head-2048",b"HEAD",b"/headers",((b"X-Size",BOUNDARY_2048),),False,200,TEXT,b"",2048),
    ("head-2049",b"HEAD",b"/headers",((b"X-Size",BOUNDARY_2049),),False,200,TEXT,b"",None),
)

# All these ordinary protocol controls use a single request on the loopback
# fixture followed by EOF. For parser-originating 400s compare application
# status/body/type/connection, not codec reason phrase or 400 wire delimiting.
HOST=((b"Host",b"local.fixture"),)
PROTOCOL_CASES=(
    ("http11-missing-host",b"HTTP/1.1",(),400,TEXT,b"400 Bad Request: missing required Host header",None),
    ("http11-duplicate-same-host",b"HTTP/1.1",HOST+HOST,400,TEXT,b"400 Bad Request",None),
    ("http11-malformed-host-byte",b"HTTP/1.1",((b"Host",b"local fixture"),),400,TEXT,b"400 Bad Request: malformed Host header",None),
    ("http11-present-empty-host",b"HTTP/1.1",((b"Host",b""),),200,TEXT,b"hello\n",6),
    ("http10-no-host",b"HTTP/1.0",(),200,TEXT,b"hello\n",6),
    ("http10-duplicate-same-host",b"HTTP/1.0",HOST+HOST,400,TEXT,b"400 Bad Request",None),
    ("body-free-expect-unsupported",b"HTTP/1.1",HOST+((b"Expect",b"ordinary-other"),),417,None,b"",0),
    ("body-free-expect-continue",b"HTTP/1.1",HOST+((b"Expect",b"100-continue"),),200,TEXT,b"hello\n",6),
    ("body-free-expect-token",b"HTTP/1.1",HOST+((b"Expect",b"other, 100-ConTinue"),),200,TEXT,b"hello\n",6),
    ("body-free-expect-empty",b"HTTP/1.1",HOST+((b"Expect",b""),),200,TEXT,b"hello\n",6),
    ("body-free-expect-first-value",b"HTTP/1.1",HOST+((b"Expect",b"ordinary-other"),(b"Expect",b"100-continue")),417,None,b"",0),
    ("options-star-http11",b"HTTP/1.1",HOST,200,None,b"",0,b"OPTIONS",b"*"),
    ("options-star-http10",b"HTTP/1.0",(),200,None,b"",0,b"OPTIONS",b"*"),
    ("options-star-requires-host",b"HTTP/1.1",(),400,TEXT,b"400 Bad Request: missing required Host header",None,b"OPTIONS",b"*"),
    ("options-star-expect",b"HTTP/1.1",HOST+((b"Expect",b"ordinary-other"),),417,None,b"",0,b"OPTIONS",b"*"),
    ("options-path-uses-route",b"HTTP/1.1",HOST,200,TEXT,b"hello\n",6,b"OPTIONS",b"/hello"),
)
CASE_COUNT=len(CASES)+len(PROTOCOL_CASES)

def require(ok,message):
    if not ok:
        raise ValueError(message)

def listener(stdout):
    fd=stdout.fileno()
    deadline=time.monotonic()+6
    seen=bytearray()
    pending=b""
    while time.monotonic()<deadline and len(seen)<4096:
        wait=max(0,deadline-time.monotonic())
        if not select.select([fd],[],[],wait)[0]:
            break
        part=os.read(fd,256)
        if not part:
            break
        seen.extend(part)
        pending+=part
        while b"\n" in pending:
            line,pending=pending.split(b"\n",1)
            if not line.startswith(b"ADDR="):
                continue
            m=re.fullmatch(rb"ADDR=127\.0\.0\.1:([0-9]{1,5})",line)
            require(m is not None,f"unexpected non-loopback listener: {line!r}")
            port=int(m[1])
            require(0<port<=65535,"invalid listener port")
            return ("127.0.0.1",port)
    raise ValueError(f"missing loopback announcement: {bytes(seen)!r}")

class ObservedBytesIO(io.BytesIO):
    def close(self):
        # HTTPResponse may close its file immediately after the declared body.
        if not self.closed:
            self.position_at_close=self.tell()
        super().close()

    def consumed(self):
        return self.position_at_close if self.closed else self.tell()


class BytesSocket:
    def __init__(self, data):
        self.size=len(data)
        self.stream=ObservedBytesIO(data)

    def makefile(self, *args, **kwargs):
        # BytesIO has no upstream buffered read-ahead: its position counts
        # exactly the actual HTTP parser reads, including framing bytes.
        return self.stream

    def require_consumed(self,label):
        leftover=self.size-self.stream.consumed()
        require(leftover==0,f"{label}: {leftover} unconsumed byte(s) after one HTTP response")


def capped_recv(sock, deadline, limit):
    remaining=deadline-time.monotonic()
    require(remaining>0,"wire read exceeded proof deadline")
    sock.settimeout(remaining)
    return sock.recv(limit)


def split_wire_head(sock, deadline):
    data=bytearray()
    while len(data)<=64*1024:
        fragment=capped_recv(sock,deadline,4096)
        require(fragment,"EOF before headers")
        data+=fragment
        sep=data.find(b"\r\n\r\n")
        if sep>=0:
            boundary=sep+4
            return bytes(data[:boundary]),bytes(data[boundary:])
    raise ValueError("response headers exceeded proof bound")


def head_has_no_body(suffix, recv_to_eof):
    # We only need one unexpected octet to fail, but lack of buffered
    # octets is insufficient; also require actual EOF on the live socket.
    return not suffix and recv_to_eof(1)==b""


def test_head_suffix_detector():
    require(head_has_no_body(b"",lambda n: b""),"HEAD detector refused empty stream")
    require(not head_has_no_body(b"x",lambda n: b""),"HEAD detector ignored buffered data")
    require(not head_has_no_body(b"",lambda n: b"x"),"HEAD detector ignored a later byte")


def read_protocol_eof(sock):
    deadline=time.monotonic()+2
    data=bytearray()
    while len(data)<=64*1024:
        fragment=capped_recv(sock,deadline,4096)
        if not fragment:
            return bytes(data)
        data+=fragment
    raise ValueError("ordinary protocol response exceeded proof bound")


def capture_protocol(addr,case,*,request_close=True,raw_dir=None):
    label,version,headers,expected_status,expected_type,expected_body,expected_len,*target_override=case
    method,target=target_override or (b"GET",b"/hello")
    fields=list(headers)
    if request_close:
        fields.append((b"Connection",b"close"))
    else:
        require(all(k.lower()!=b"connection" for k,_ in fields), f"{label}: client would force closure")
    data=method+b" "+target+b" "+version+b"\r\n"+b"".join(k+b": "+v+b"\r\n" for k,v in fields)+b"\r\n"
    with socket.create_connection(addr,timeout=2) as s:
        s.settimeout(2)
        s.sendall(data)
        received=read_protocol_eof(s)
    if raw_dir is not None:
        (raw_dir/(label+".request.bin")).write_bytes(data)
        (raw_dir/(label+".response.bin")).write_bytes(received)
    return decode_protocol_response(case,received)


def decode_protocol_response(case,received):
    label,version,_,expected_status,expected_type,expected_body,expected_len,*target_override=case
    method=target_override[0] if target_override else b"GET"
    first_line=received.partition(b"\r\n")[0]
    # HTTPResponse.begin would quietly skip a 100. Check the first *actual*
    # response line before using it to decode the body.
    require(first_line.split(b" ",2)[1:2]==[str(expected_status).encode()],
            f"{label}: unexpected initial status line {first_line!r}")
    source=BytesSocket(received)
    with http.client.HTTPResponse(source,method=method.decode("ascii")) as p:
        p.begin()
        body=p.read(64*1024+1)
        source.require_consumed(label)
        require((p.status,p.getheader("Content-Type"),body)==(expected_status,expected_type,expected_body),
                f"{label}: response {p.status}, {p.getheader('Content-Type')!r}, {body[:200]!r}")
        require(p.getheader("X-Content-Type-Options") is None,f"{label}: unexpected nosniff")
        if expected_status!=400:
            require(p.getheader("Content-Length")==str(expected_len) and p.getheader("Transfer-Encoding") is None,
                    f"{label}: unexpected successful/expectation framing")
            require(p.version==(10 if version==b"HTTP/1.0" else 11),
                    f"{label}: unexpected response version {p.version}")
        # HTTP/1.0 can signal close by EOF alone for a successful response.
        if expected_status in {400,417}:
            require(p.getheader("Connection")=="close",f"{label}: reject did not advertise close")
    return {"case":label,"status":expected_status,"content_type":expected_type,"raw_body_hex":body.hex(),
            "header_rows":None,"first_response_is_final":True}

def test_complete_protocol_detector():
    good=(
        (("empty-417",b"HTTP/1.1",(),417,None,b"",0),
         b"HTTP/1.1 417 Expectation Failed\r\nConnection: close\r\nContent-Length: 0\r\n\r\n"),
        (("fixed-body",b"HTTP/1.1",(),200,TEXT,b"ok",2),
         b"HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: 2\r\n\r\nok"),
        (("head-no-body",b"HTTP/1.1",(),200,TEXT,b"",2,b"HEAD",b"/hello"),
         b"HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: 2\r\n\r\n"),
    )
    for case, raw in good:
        decode_protocol_response(case,raw)
        # EOF and correct application bytes must not hide an illegal suffix.
        try:
            decode_protocol_response(case,raw+b"extra")
        except ValueError as err:
            require("5 unconsumed byte(s)" in str(err),f"wrong framing rejection: {err}")
        else:
            raise ValueError(f"{case[0]} ignored bytes after the complete response")
    # Go parser-originating 400 can use an EOF-delimited body.
    decode_protocol_response(("eof-400",b"HTTP/1.1",(),400,TEXT,b"bad",None),
        b"HTTP/1.1 400 Bad Request\r\nConnection: close\r\n"
        b"Content-Type: text/plain; charset=utf-8\r\n\r\nbad")
    # Only the finite ordinary close fixture uses chunked framing here.
    # Confirm chunk headers/terminator count as consumed, but surplus does not.
    chunked=b"HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n2\r\nok\r\n0\r\n\r\n"
    for raw,extra in ((chunked,0),(chunked+b"extra",5)):
        source=BytesSocket(raw)
        with http.client.HTTPResponse(source,method="GET") as p:
            p.begin()
            require(p.read()==b"ok","bad chunk decoder control")
            require(source.size-source.stream.consumed()==extra,"bad chunked framing detector")


def capture_original_rejections(addr,raw_dir):
    # Deliberate API-level validation controls, sent to the actual ordinary
    # listener, without client close, half-close, or a disabled keep-alive.
    names=("http11-missing-host","http11-malformed-host-byte","body-free-expect-unsupported")
    by_name={c[0]:c for c in PROTOCOL_CASES}
    raw_dir.mkdir(mode=0o700)
    results=[]
    for name in names:
        case=by_name[name]
        require(case[1]==b"HTTP/1.1" and case[3] in {400,417}, "not a persistent rejection control")
        reject=capture_protocol(addr,case,request_close=False,raw_dir=raw_dir)
        followup=capture(addr,("separate-after-"+name,b"GET",b"/hello",(),False,
                               200,TEXT,b"hello\n",6))
        results.append({"rejection":reject, "advertised_connection_close":True,
                        "bounded_socket_eof":True,"client_sent_connection_close":False,
                        "separate_connection":followup})
    return results


def capture(addr,case):
    label,method,target,headers,close,expected_status,expected_type,expected_body,expected_len=case
    headers=[(b"Host",b"local.fixture"),*headers]
    if close:
        headers.append((b"Connection",b"close"))
    data=method+b" "+target+b" HTTP/1.1\r\n"+b"".join(k+b": "+v+b"\r\n" for k,v in headers)+b"\r\n"
    with socket.create_connection(addr,timeout=2) as s:
        s.settimeout(2)
        s.sendall(data)
        source=s
        if close:
            source=BytesSocket(read_protocol_eof(s))
        elif method==b"HEAD":
            deadline=time.monotonic()+2
            header,suffix=split_wire_head(s,deadline)
            # Don't add a Connection field to /headers: that would
            # change the very GET-equivalent entity length being tested.
            # Ask for EOF only after the original headers were received.
            try:
                s.shutdown(socket.SHUT_WR)
            except OSError as err:
                if err.errno not in {errno.ENOTCONN,errno.EPIPE}:
                    raise
            require(head_has_no_body(suffix,lambda n: capped_recv(s,deadline,n)),
                    f"{label}: illegal bytes after HEAD response headers")
            source=BytesSocket(header)
        with http.client.HTTPResponse(source,method=method.decode("ascii")) as p:
            p.begin()
            raw=p.read(128*1024+1)
            if close:
                source.require_consumed(label)
            status=p.status
            content=p.getheader("Content-Type")
            length=p.getheader("Content-Length")
            transfer=p.getheader("Transfer-Encoding")
            nosniff=p.getheader("X-Content-Type-Options")
    require(len(raw)<=128*1024,f"{label}: response above proof bound")
    length_header=None if expected_len is None else str(expected_len)
    encoding="chunked" if label in CHUNKED else None
    require((status,content,length,transfer,nosniff)==(expected_status,expected_type,length_header,encoding,
                 "nosniff" if expected_status==404 else None),
            f"{label}: status/type/length/transfer/nosniff {(status,content,length,transfer,nosniff)!r}, body {raw[:512]!r}")
    norm=None
    if expected_body is not None:
        require(raw==expected_body,f"{label}: unexpected bytes {raw[:512]!r}")
    else:
        fields={}
        for line in raw.split(b"\n")[:-1]:
            key,sep,value=line.partition(b": ")
            require(sep and key,f"{label}: malformed response header echo")
            fields.setdefault(key,[]).append(value)
        require(raw.endswith(b"\n"),f"{label}: expected final LF")
        if label in EXTRA_HEADER_MAPS:
            expected={k.encode("ascii"):v for k,v in EXTRA_HEADER_MAPS[label].items()}
        else:
            expected={b"Connection":[b"close"]}
            if label=="repeated-raw-headers":
                expected.update({b"X-Rg-Opaque":[b"first \xff",b"second \xfe",b"last"],b"X-Other":[b"remaining"]})
        require(fields==expected,f"{label}: unexpected header value sequence {fields!r}")
        # Different map keys can come in either order. Same-key values must not.
        norm={k.decode("ascii"):[v.hex() for v in values] for k,values in fields.items()}
    return {"case":label,"status":status,"content_type":content,
            "content_length":None if length is None else int(length),"transfer_encoding":transfer,
            "nosniff":nosniff,"raw_body_hex":raw.hex(),"header_rows":norm}

def comparable(rows):
    return [{**r,"raw_body_hex":None} if r["header_rows"] is not None else r for r in rows]

def capture_production_smoke(addr):
    # Validate three distinct real handler responses. Keep the first TCP
    # socket open while the second gets a reply, and only then reuse the
    # *same* first socket. A sequential accept-and-serve loop cannot pass.
    def request(s,label,target,status,expected,headers=b""):
        s.sendall(b"GET "+target+b" HTTP/1.1\r\nHost: local.fixture\r\n"+headers+b"\r\n")
        with http.client.HTTPResponse(s,method="GET") as p:
            p.begin()
            require(not p.will_close and p.getheader("Content-Length")==str(len(expected)),
                    f"{label}: response did not preserve the keep-alive stream")
            body=p.read(len(expected)+1)
            require((p.status,body)==(status,expected),f"{label}: {p.status}, {body!r}")
            return {"case":label,"status":p.status,"raw_body_hex":body.hex()}
    with socket.create_connection(addr,timeout=2) as first:
        one=request(first,"first-connection-first-request",b"/hello",200,b"hello\n")
        with socket.create_connection(addr,timeout=2) as second:
            two=request(second,"other-connection-while-first-open",b"/headers",200,b"X-Smoke: active\n",b"X-Smoke: active\r\n")
            three=request(first,"first-connection-second-request",b"/not-found",404,b"404 page not found\n")
    return [one,two,three]


def execute(args,env,cwd,log,go_child=False,production=False):
    # The only sockets are the fixture listener plus bounded loopback
    # requests; readiness uses the child's output rather than consuming one.
    with log.open("wb") as stderr:
        p=subprocess.Popen(args,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=stderr,env=env,cwd=cwd)
        try:
            addr=listener(p.stdout)
            if production:
                rows=capture_production_smoke(addr)
            else:
                test_head_suffix_detector()
                rows=[capture(addr,case) for case in CASES]
                rows.extend(capture_protocol(addr,case) for case in PROTOCOL_CASES)
            if go_child:
                p.stdin.write(b"x")
                p.stdin.flush()
            p.stdin.close()
            p.wait(timeout=5)
            require(p.returncode==0,f"{args[0]} exited {p.returncode}")
            return rows
        finally:
            if p.poll() is None:
                p.kill()
                p.wait(timeout=3)
            for fd in (p.stdin,p.stdout):
                fd.close()
