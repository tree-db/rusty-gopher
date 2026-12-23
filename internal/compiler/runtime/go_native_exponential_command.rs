// The closed native command owns this one startup slot. Its compiler
// prepares an exact early process GODEBUG snapshot before authorizing any
// entry, generated initializer, direct call or retained math function.
use std::sync::OnceLock;

use crate::go_native_exponential::{ExpStartupMode, ExpStartupRefusal};

static COMMAND_EXP_MODE: OnceLock<ExpStartupMode> = OnceLock::new();

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub(crate) enum CommandExpStartupError {
    CpuOption(ExpStartupRefusal),
    Reinitialized,
}

// Install before the first original package initializer, using the F-owned
// inherited raw bytes. Nothing here reads the current process environment or
// chooses a fallback for unsupported flags or a repeated installation.
pub(crate) fn install_command_exp_startup(raw_godebug: &[u8]) -> Result<(), CommandExpStartupError> {
    let mode = ExpStartupMode::from_snapshot(raw_godebug).map_err(CommandExpStartupError::CpuOption)?;
    COMMAND_EXP_MODE
        .set(mode)
        .map_err(|_| CommandExpStartupError::Reinitialized)
}

fn installed_exp_mode() -> &'static ExpStartupMode {
    COMMAND_EXP_MODE
        .get()
        .expect("native stock Exp/Pow used before verified root startup")
}

// Stable function items for direct calls and the same retained native
// implementation. Neither may be marked ready before the real command
// installation and the independent provider/shape proof are both complete.
pub(crate) fn command_exp(x: f64) -> f64 {
    installed_exp_mode().exp(x)
}

pub(crate) fn command_pow(x: f64, y: f64) -> f64 {
    installed_exp_mode().pow(x, y)
}
