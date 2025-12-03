use std::str::Lines;

fn main() {
    let input = include_str!("../../input.txt");
    let ans = challenge(input);

    println!("Day 3 Part 1, {}", ans)
}

fn parse(i: &str) -> Lines<'_> {
    i.lines()
}

fn challenge(input: &str) -> u64 {
    let inventory = parse(input);

    inventory.map(|row| enable_bank(row) as u64).sum()

}

fn enable_bank(bank: &str) -> u16 {
    let values: Vec<(usize, u8)> = bank.chars().rev().enumerate().map(|i| (i.0, i.1.to_digit(10).unwrap() as u8)).collect();
    let first = values[1..].into_iter().max_by_key(|b| b.1).unwrap();
    // println!("first: {:?}", first);
    let smaller = &values[..first.0];
    // println!("second slice {:?}", &smaller);
    let second = &smaller.into_iter().max_by_key(|b| b.1).unwrap();

    println!("found: {:?} in row s/e {:?}", [&first.1, &second.1], [&values.last(), &values.first()]);

    vec![first.1, second.1]
        .iter()
        .fold(0, |acc, digit| acc * 10 + digit)
        .into()
}

#[cfg(test)]
mod tests {
    use super::*;
    const EXAMPLE: &str = "987654321111111
811111111111119
234234234234278
818181911112111";

    #[test]
    fn check() {
        let bank = enable_bank("987654321111111");
        assert_eq!(bank, 98);
    }

    #[test]
    fn check_end() {
        let bank = enable_bank("234234234234278");
        assert_eq!(bank, 78);
    }
    #[test]
    fn check_max() {
        let bank = enable_bank("2342342342349980");
        assert_eq!(bank, 99);
    }

    #[test]
    fn clue() {
        assert_eq!(challenge(EXAMPLE), 357)
    }
}

// 17330 too low, 17441 too low
