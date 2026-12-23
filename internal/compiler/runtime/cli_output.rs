use crate::go_closed_any::ScalarAny;
use crate::go_io::{GError, Writer};
use crate::go_private_marshal::Marshal;
use crate::go_slice::Slice;
use crate::go_string::Str;

// The callable operands are the actual emitted field operations and
// discarded Write sites. Never reconstruct a Writer from a descriptor
// number or assume that an error reported by Marshal was discarded.
pub(crate) struct PrintPorts<C, I> {
    pub next: fn(&I) -> (ScalarAny, bool),
    pub create_marshaler: fn(&C) -> Marshal,
    pub stdout_at_marshal: fn(&C) -> Writer,
    pub write_separator: fn(&C),
    pub write_nul: fn(&C),
    pub write_lf: fn(&C),
    pub separator: fn(&C) -> bool,
    pub set_separator: fn(&C, bool),
    pub yaml_at_separator: fn(&C) -> bool,
    pub yaml_at_terminator: fn(&C) -> bool,
    pub raw0: fn(&C) -> bool,
    pub join: fn(&C) -> bool,
    pub tracks_exit_status: fn(&C) -> bool,
    pub set_falsy_exit: fn(&C),
    pub set_success_exit: fn(&C),
}

pub(crate) fn print_values<C, I>(cli: &C, iter: &I, p: PrintPorts<C, I>) -> GError {
    let m = (p.create_marshaler)(cli);
    loop {
        let (v, alive) = (p.next)(iter);
        if !alive {
            break;
        }
        if let ScalarAny::Error(ref problem) = v {
            return Some(problem.clone());
        }
        if (p.separator)(cli) {
            (p.write_separator)(cli);
        } else {
            let yaml = (p.yaml_at_separator)(cli);
            (p.set_separator)(cli, yaml);
        }
        let out = (p.stdout_at_marshal)(cli);
        let error = m.call(v.clone(), out);
        if error.is_some() {
            return error;
        }
        if (p.tracks_exit_status)(cli) {
            if matches!(v, ScalarAny::Nil | ScalarAny::Bool(false)) {
                (p.set_falsy_exit)(cli);
            } else {
                (p.set_success_exit)(cli);
            }
        }
        if !(p.yaml_at_terminator)(cli) {
            if (p.raw0)(cli) {
                (p.write_nul)(cli);
            } else if !(p.join)(cli) {
                (p.write_lf)(cli);
            }
        }
    }
    None
}

pub(crate) struct RawMarshalPorts<C> {
    pub check_nul: fn(&C) -> bool,
    pub actual_nul_error: fn(&Str) -> GError,
    pub retained_fallback: fn(&C) -> Marshal,
}

pub(crate) fn raw_marshal<C>(record: &C, v: ScalarAny, out: Writer, p: RawMarshalPorts<C>) -> GError {
    match v {
        ScalarAny::Str(s) => {
            if (p.check_nul)(record) && s.bytes().contains(&0) {
                return (p.actual_nul_error)(&s);
            }
            // Go []byte(s) is a new mutable slice even though Str is shared.
            out.write(Slice::literal(s.bytes().to_vec())).1
        }
        v => (p.retained_fallback)(record).call(v, out),
    }
}

// Private Marshal alternative selection. P is the emitted Go *int header,
// and E is the exact pointer to the existing live CLI encoder record.
pub(crate) struct CreateMarshalPorts<C, P, E> {
    pub yaml: fn(&C) -> bool,
    pub yaml_indent: fn(&C) -> P,
    pub yaml_marshaler: fn(P) -> Marshal,
    pub compact: fn(&C) -> bool,
    pub tab_at_choice: fn(&C) -> bool,
    pub standard_indent: fn(&C) -> P,
    pub if_non_nil: fn(P) -> Option<i64>,
    pub tab_at_encoder: fn(&C) -> bool,
    pub new_encoder: fn(bool, i64) -> E,
    pub raw: fn(&C) -> bool,
    pub raw0_at_choice: fn(&C) -> bool,
    pub join: fn(&C) -> bool,
    pub raw0_at_box: fn(&C) -> bool,
    pub box_raw: fn(E, bool) -> Marshal,
    pub box_json: fn(E) -> Marshal,
}

pub(crate) fn create_marshaler<C, P, E>(cli: &C, p: CreateMarshalPorts<C, P, E>) -> Marshal {
    if (p.yaml)(cli) {
        return (p.yaml_marshaler)((p.yaml_indent)(cli));
    }
    let mut indent = 2;
    if (p.compact)(cli) {
        indent = 0;
    } else if (p.tab_at_choice)(cli) {
        indent = 1;
    } else if let Some(x) = (p.if_non_nil)((p.standard_indent)(cli)) {
        indent = x;
    }
    let encoder = (p.new_encoder)((p.tab_at_encoder)(cli), indent);
    if (p.raw)(cli) || (p.raw0_at_choice)(cli) || (p.join)(cli) {
        (p.box_raw)(encoder, (p.raw0_at_box)(cli))
    } else {
        (p.box_json)(encoder)
    }
}
