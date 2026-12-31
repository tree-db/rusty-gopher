#!/usr/bin/env python3
"""Private absolute hosted budget adapter for exact prior helpers.
No network by itself, no invocation entry point. The reviewed outer runner
installs it only for the same existing authenticated dependency acquisition.
"""
import contextlib,os,signal,subprocess,time
from pathlib import Path
def req(ok,why):
    if not ok:raise ValueError(why)
class Budget:
    def __init__(self,start):
        req(type(start) is int,"different exact first-workflow-step clock")
        wall=time.time();mono=time.monotonic()
        req(start<=wall and wall-start<39*60,"expired hosted setup deadline")
        self.inner=mono+(start+39*60-wall)
        self.reserve=mono+(start+44*60-wall)
        self.cleaning=False
    def remaining(self,cap=600):
        req(type(cap) in (int,float) and cap>0,"different bounded phase cap")
        n=min(cap,(self.reserve if self.cleaning else self.inner)-time.monotonic())
        req(n>0,"hosted absolute private phase deadline")
        return n
    def begin_inverse(self):
        self.cleaning=True
    def check_output(self,argv,**kwargs):
        # Existing git / Go version / rustup query only; no arbitrary shell.
        req(type(argv) in (list,tuple) and argv and "shell" not in kwargs and set(kwargs)<={"text","env","stderr","timeout"},"different bounded metadata child")
        cap=self.remaining(kwargs.pop("timeout",30))
        p=subprocess.Popen([str(x) for x in argv],stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,start_new_session=True,**{k:v for k,v in kwargs.items() if k!="stderr"})
        try:
            out,_=p.communicate(timeout=cap)
        finally:
            if p.poll() is None:
                try:os.killpg(p.pid,signal.SIGKILL)
                except ProcessLookupError:pass
                finally:p.communicate()
        req(p.returncode==0,"bounded private metadata process status")
        return out
    @contextlib.contextmanager
    def urlopen(self,original,url,timeout):
        # Prior verified Go SDK direct HTTP caller uses exclusively 'with
        # urlopen(..., timeout=30): response.read(...)'. The absolute timer
        # spans connect, all body reads and exit; no child starts here.
        req(timeout==30 and type(url) is str and url.startswith("https://proxy.golang.org/") and signal.getitimer(signal.ITIMER_REAL)==(0.0,0.0),"different exact existing bounded acquisition scope")
        cap=self.remaining(timeout);saved=signal.getsignal(signal.SIGALRM)
        def expired(signum,frame):raise TimeoutError("bounded direct SDK acquisition deadline")
        signal.signal(signal.SIGALRM,expired);signal.setitimer(signal.ITIMER_REAL,cap)
        try:
            with original(url,timeout=cap) as response:
                yield response
        finally:
            signal.setitimer(signal.ITIMER_REAL,0);signal.signal(signal.SIGALRM,saved)
    @contextlib.contextmanager
    def install(self,prior,a19,work,logs):
        # Only the already pinned prior module is patched, not the global
        # subprocess module nor any provider or external package selection.
        oldrun=prior.run;oldextract=prior.extract_checkout;oldsub=prior.subprocess;oldurl=prior.urllib.request.urlopen
        budget=self
        class QueryOnly:
            def check_output(self,argv,**kwargs):
                return budget.check_output(argv,**kwargs)
        req(oldsub is subprocess and callable(oldurl),"different actual existing prior helper")
        def run(logs_,label,argv,cwd,env,timeout=600,status=0):
            return a19.safe_run(prior,logs_,label,argv,cwd,env,self.remaining(timeout),status)
        def extract(checkout,commit,out):
            # Replaces the prior unbounded git→tar pipe only. Same pinned
            # source archive, fresh owned destination and private scratch.
            req(out.parent==work and out.name in ("original","minlz") and out.is_absolute() and not out.exists() and not out.is_symlink(),"different owned archive extraction target")
            archive=work/("owned-"+out.name+".tar")
            req(not archive.exists() and not archive.is_symlink(),"nonfresh owned extraction archive")
            env={"PATH":"/usr/bin:/bin","LC_ALL":"C","TZ":"UTC"}
            prior.mkdir(out)
            try:
                run(logs,"bounded-"+out.name+"-archive",["git","-C",checkout,"archive","--output",archive,commit],work,env,timeout=120)
                req(archive.is_file() and not archive.is_symlink(),"different actual owned source archive")
                run(logs,"bounded-"+out.name+"-extract",["tar","-xf",archive,"-C",out],work,env,timeout=120)
            finally:
                if archive.exists():
                    req(archive.is_file() and not archive.is_symlink(),"different owned archive cleanup")
                    archive.unlink()
        try:
            prior.subprocess=QueryOnly()
            prior.extract_checkout=extract
            prior.urllib.request.urlopen=lambda url,timeout: self.urlopen(oldurl,url,timeout)
            prior.run=run
            yield
        finally:
            prior.run=oldrun;prior.extract_checkout=oldextract;prior.subprocess=oldsub;prior.urllib.request.urlopen=oldurl
            req(prior.subprocess is oldsub and prior.urllib.request.urlopen is oldurl,"prior helper inverse")
