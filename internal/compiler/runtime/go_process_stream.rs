//! Ordinary inherited standard-stream writer capability. Only the checked
//! stock proof can create these private, nonescaping stream tokens. It does
//! not represent an arbitrary Go *os.File or an io.Writer interface object.
//! The supported ordinary process profile has valid blocking inherited
//! standard descriptors and does not observe fd/resource-limit/poller state.
use crate::go_fmt_scalar::{render,Piece,ScalarFormatFault};
use crate::go_interface::InterfaceValue;
use crate::go_interface_std::FormatKeys;

#[derive(Clone,Copy,Debug)]
pub enum InheritedStream { Stdout, Stderr }

pub fn write_discard(stream:InheritedStream,args:&[InterfaceValue],pieces:&[Piece],keys:FormatKeys)->Result<(),ScalarFormatFault>{
    use std::io::Write;
    let bytes=render(args,pieces,keys)?;
    // The actual Go expression discards both the count and I/O error.
    // Flush after each call, including writes without a newline.
    match stream {
        InheritedStream::Stdout=>{
            let mut out=std::io::stdout().lock();
            let _=out.write_all(&bytes);let _=out.flush();
        }
        InheritedStream::Stderr=>{
            let mut out=std::io::stderr().lock();
            let _=out.write_all(&bytes);let _=out.flush();
        }
    }
    Ok(())
}
