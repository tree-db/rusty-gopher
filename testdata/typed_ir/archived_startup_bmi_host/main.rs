mod bmi_pair;

fn main() {
    let (bmi1, bmi2) = bmi_pair::bmi_pair();
    eprintln!("bmi1 {bmi1} bmi2 {bmi2} both {}", bmi1 && bmi2);
}
