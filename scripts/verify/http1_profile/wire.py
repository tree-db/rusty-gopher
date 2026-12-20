"""Bounded exact fixture wire comparison. No registry or external network."""
import http.client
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

def capture(addr,case):
    label,method,target,headers,close,expected_status,expected_type,expected_body,expected_len=case
    headers=[(b"Host",b"local.fixture"),*headers]
    if close:
        headers.append((b"Connection",b"close"))
    data=method+b" "+target+b" HTTP/1.1\r\n"+b"".join(k+b": "+v+b"\r\n" for k,v in headers)+b"\r\n"
    with socket.create_connection(addr,timeout=2) as s:
        s.settimeout(2)
        s.sendall(data)
        with http.client.HTTPResponse(s,method=method.decode("ascii")) as p:
            p.begin()
            raw=p.read(128*1024+1)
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

def execute(args,env,cwd,log,go_child=False):
    # The only sockets are the fixture listener plus bounded loopback
    # requests; readiness uses the child's output rather than consuming one.
    with log.open("wb") as stderr:
        p=subprocess.Popen(args,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=stderr,env=env,cwd=cwd)
        try:
            addr=listener(p.stdout)
            rows=[capture(addr,case) for case in CASES]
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
