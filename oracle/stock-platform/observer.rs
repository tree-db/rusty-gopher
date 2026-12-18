use go2rust_output::p_8a0ad28d6722918c::*;
use go2rust_output::go_string::Str;

const SYSTEMS: &[&[u8]] = &[b"aix",b"android",b"darwin",b"dragonfly",b"freebsd",b"illumos",b"ios",b"js",b"linux",b"netbsd",b"openbsd",b"plan9",b"solaris",b"wasip1",b"windows",b"",b"weird/os",b"LInUx",b"\xff","日本語".as_bytes()];
const MACHINES: &[&[u8]] = &[b"386",b"amd64",b"arm",b"armbe",b"arm64",b"arm64be",b"loong64",b"mips",b"mips64",b"mips64le",b"mipsle",b"ppc64",b"ppc64le",b"riscv64",b"s390x",b"sparc64",b"wasm",b"",b"weird/arch",b"AMD64",b"\xff","日本語".as_bytes()];
const COMPILERS: &[&[u8]] = &[b"gc",b"gccgo",b"other"];
const MODES: &[&[u8]] = &[b"archive",b"c-archive",b"c-shared",b"default",b"exe",b"pie",b"shared",b"plugin",b"unknown",b""];

fn hex(x: &[u8]) -> String { x.iter().map(|b| format!("{b:02x}")).collect() }

fn main() {
    g_List.with(|rows| {
        println!("list:{}",rows.len());
        for i in 0..rows.len() {
            let a=rows.get(i as usize);
            println!("list:{}/{}/{}",hex(a.g_GOOS.bytes()),hex(a.g_GOARCH.bytes()),hex(g_OSArch::g_String(a.clone()).bytes()));
        }
    });
    println!("cases:{}",SYSTEMS.len()*MACHINES.len());
    for &ob in SYSTEMS {
        for &ab in MACHINES {
            let os=Str::new(ob);
            let a=Str::new(ab);
            let p = g_OSArch { g_GOOS : os.clone(), g_GOARCH: a.clone() };
            let mut bits = vec![
                g_RaceDetectorSupported(os.clone(),a.clone()),
                g_MSanSupported(os.clone(),a.clone()),
                g_ASanSupported(os.clone(),a.clone()),
                g_FuzzSupported(os.clone(),a.clone()),
                g_FuzzInstrumented(os.clone(),a.clone()),
                g_MustLinkExternal(os.clone(),a.clone(),false),
                g_MustLinkExternal(os.clone(),a.clone(),true),
                g_InternalLinkPIESupported(os.clone(),a.clone()),
                g_DefaultPIE(os.clone(),a.clone(),false),
                g_DefaultPIE(os.clone(),a.clone(),true),
                g_ExecutableHasDWARF(os.clone(),a.clone()),
                g_CgoSupported(os.clone(),a.clone()),
                g_FirstClass(os.clone(),a.clone()),
                g_Broken(os.clone(),a.clone()),
            ];
            for &c in COMPILERS {
                for &m in MODES {
                    bits.push(g_BuildModeSupported(Str::new(c),Str::new(m),os.clone(),a.clone()));
                }
            }
            let s:String=bits.into_iter().map(|b|if b{'1'}else{'0'}).collect();
            println!("{}:{s}",hex(g_OSArch::g_String(p).bytes()));
        }
    }
}
