use go2rust_output::{GoLibraryErrorClass, GoLibrarySession};

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{b:02x}")).collect()
}

fn show(label: &str, value: Option<Vec<u8>>) {
    println!("{label} {} {}", value.is_none(), hex(value.as_deref().unwrap_or(&[])));
}

fn outcome(label: &str, value: Option<Vec<u8>>, error: Option<GoLibraryErrorClass>) {
    let class = error.map(|e| {
        assert_eq!(e.package, "example.invalid/initialized-library-public-guide");
        e.variable
    }).unwrap_or("nil");
    println!("{label} {} {} {class}", value.is_none(), hex(value.as_deref().unwrap_or(&[])));
}

fn main() {
    let mut session = GoLibrarySession::initialize().expect("fresh session");
    let missing = session.open_Open(-1);
    println!("nil factory {}", missing.is_none());
    drop(missing);
    let mut mailbox = session.open_Open(2).expect("mailbox");
    println!("version {}", mailbox.call_Version());
    show("initial", mailbox.snapshot_Snapshot());
    let mut caller = vec![0, 255, 53];
    println!("store {}", mailbox.copy_in_Store(Some(&caller)));
    let mut held = mailbox.snapshot_Snapshot().expect("stored bytes");
    show("held", Some(held.clone()));
    caller[0] = 77;
    held[1] = 17;
    println!("caller {} held {} retained {}", hex(&caller), hex(&held),
             hex(mailbox.snapshot_Snapshot().as_deref().unwrap()));
    let (value, error) = mailbox.byte_error_Read(true);
    outcome("partial", value, error);
    mailbox.copy_in_Store(Some(&[]));
    show("empty", mailbox.snapshot_Snapshot());
    let (value, error) = mailbox.byte_error_Read(false);
    outcome("ok empty", value, error);
    println!("close {} {}", mailbox.call_Close(), mailbox.call_Close());
    let (value, error) = mailbox.byte_error_Read(false);
    outcome("closed", value, error);
}
