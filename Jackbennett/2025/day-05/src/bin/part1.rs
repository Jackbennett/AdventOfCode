use std::ops::RangeInclusive;

fn main() {
    let input = include_str!("../../input.txt");
    let ans = challenge(input);

    println!("Day 5 Part 1, {}", ans)
}

#[derive(Clone)]
struct Inventory {
    Fresh: Vec<RangeInclusive<u64>>,
    Items: Vec<u64>
}

impl Inventory {
    pub fn is_fresh(self, item: &u64) -> bool {
        self.Fresh.iter().any(|range| range.contains(&item))
    }
}

fn parse(i: &str) -> Inventory {
    let mut inv = Inventory {
        Fresh: Vec::new(),
        Items: Vec::new()
    };
    // fresh inclusive [a..=b]
    for ln in i.lines() {
        if ln.contains('-') {
            let r: Vec<u64> = ln.split('-').map(|n| n.parse::<u64>().unwrap()).collect();
            inv.Fresh.push(RangeInclusive::new(*r.first().unwrap(),*r.last().unwrap()));

        } else if ln.len() > 0 {
            inv.Items.push(ln.parse::<u64>().unwrap());
        }
    }

    inv
}

fn challenge(input: &str) -> u64 {
    let database = parse(input);

    database.Items.iter().filter(|&item| database.clone().is_fresh(&item)).count().try_into().unwrap()
}

#[cfg(test)]
mod tests {
    use super::*;
    const EXAMPLE: &str = "3-5
10-14
16-20
12-18

1
5
8
11
17
32";

    #[test]
    fn check() {
        let database = parse(EXAMPLE);

        let n = database.is_fresh(&5);

        assert_eq!(n, true)
    }

    #[test]
    fn clue() {
        assert_eq!(challenge(EXAMPLE), 3)
    }
}
