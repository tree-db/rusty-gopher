#[path="../ported/primes.rs"] mod primes;
pub use primes::{is_prime};
#[cfg(test)] #[path="../ported/primes_test.rs"] mod primes_test;
