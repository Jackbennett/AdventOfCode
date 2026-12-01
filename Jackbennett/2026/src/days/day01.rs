use std::collections::BTreeMap;

use yaah::{aoc};


#[aoc(day1, part1)]
fn day1_part1(_input: &'static str) -> usize {
    let list = parse_input(_input);
    let mut inventory: BTreeMap<u32, u32> = std::collections::BTreeMap::new();
    for n in list {
        inventory.entry(n).and_modify(|count| *count += 1).or_insert(1);
    }
    let a = inventory
        .iter()
        .max_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    inventory.remove(&a.0);
    let b = inventory
        .iter()
        .max_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    inventory.remove(&b.0);
    let c = inventory
        .iter()
        .max_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    // let most = inventory.last_key_value().expect("Something should have been max");
    // println!("count '{:?}'", inventory.get(&76).or(Some(&0)));
    // println!("Found '{}' {} times", a.0, a.1);
    // println!("Found '{}' {} times", b.0, b.1);
    // println!("Found '{}' {} times", c.0, c.1);

    a.0 as usize * b.0 as usize * c.0 as usize
}


#[aoc(day1, part2)]
fn day1_part2(_input: &'static str) -> usize {
    let list = parse_input(_input);
    let mut inventory: BTreeMap<u32, u32> = std::collections::BTreeMap::new();
    for n in list {
        inventory.entry(n).and_modify(|count| *count += 1).or_insert(1);
    }
    let a = inventory
        .iter()
        .min_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    inventory.remove(&a.0);
    let b = inventory
        .iter()
        .min_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    inventory.remove(&b.0);
    let c = inventory
        .iter()
        .min_by(|a, b| a.1.cmp(b.1))
        .map(|(k, v)| (*k, *v))
        .expect("something was high");
    // let most = inventory.last_key_value().expect("Something should have been max");
    // println!("count '{:?}'", inventory.get(&76).or(Some(&0)));
    // println!("Found '{}' {} times", a.0, a.1);
    // println!("Found '{}' {} times", b.0, b.1);
    // println!("Found '{}' {} times", c.0, c.1);

    a.0 as usize * b.0 as usize * c.0 as usize
}

fn parse_input(input: &'static str) -> Vec<u32> {
    input.lines().map(|n| n.parse::<u32>().expect("Input number out of bounds")).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    const SAMPLE_INPUT: &str = "\
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76";

    #[test]
    fn test_generator() {
        let parsed = parse_input(SAMPLE_INPUT);
        assert_eq!(parsed[0], 57);
    }
    #[test]
    fn test_selections() {
        let ans = day1_part1(SAMPLE_INPUT);
        assert_eq!(ans, 186276);
    }
    #[test]
    fn test_sample_day2() {
        let ans = day1_part2(SAMPLE_INPUT);
        assert_eq!(ans, 193050);
    }
}
