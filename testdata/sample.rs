/// Returns `n` multiplied by itself.
fn square(n: u32) -> u32 {
    n * n
}

fn main() {
    for i in 1..=5 {
        println!("Square of {i} is {}", square(i));
    }
}
