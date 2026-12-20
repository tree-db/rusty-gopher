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
            nosniff=p.getheader("X-Content-Type-Options")
    require(len(raw)<=128*1024,f"{label}: response above proof bound")
    require((status,content,length,nosniff)==(expected_status,expected_type,str(expected_len),
                 "nosniff" if expected_status==404 else None),
            f"{label}: status/type/length/nosniff {(status,content,length,nosniff)!r}, body {raw[:512]!r}")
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
        expected={b"Connection":[b"close"]}
        if label=="repeated-raw-headers":
            expected.update({b"X-Rg-Opaque":[b"first \xff",b"second \xfe",b"last"],b"X-Other":[b"remaining"]})
        require(fields==expected,f"{label}: unexpected header value sequence {fields!r}")
        # Different map keys can come in either order. Same-key values must not.
        norm={k.decode("ascii"):[v.hex() for v in values] for k,values in fields.items()}
    return {"case":label,"status":status,"content_type":content,"content_length":int(length),
            "nosniff":nosniff,"raw_body_hex":raw.hex(),"header_rows":norm}

def comparable(rows):
    return [{**r,"raw_body_hex":None} if r["header_rows"] is not None else r for r in rows]

def execute(args,env,cwd,log,go_child=False):
    # The only sockets are the fixture listener plus eight bounded loopback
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
