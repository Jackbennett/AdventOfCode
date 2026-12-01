pub fn to_num(input: &'static str) -> Vec<u32> {
    input.lines().map(|n| n.parse::<u32>().expect("Input number out of bounds")).collect()
}
