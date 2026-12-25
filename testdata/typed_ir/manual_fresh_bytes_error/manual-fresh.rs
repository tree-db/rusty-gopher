use super::{Arg0, Result0, Result1, ResultFault};

pub(super) fn invoke(mode: Arg0) -> Result<(Result0, Result1), ResultFault> {
    match mode {
        0 => Ok((Result0::nil(), Result1::Nil)),
        1 => Ok((Result0::from_backing(Vec::new(), 0)?, Result1::Nil)),
        _ => Ok((
            Result0::from_backing(vec![11, 22, 33, 44], 2)?,
            Result1::FreshText(b"same".to_vec()),
        )),
    }
}
