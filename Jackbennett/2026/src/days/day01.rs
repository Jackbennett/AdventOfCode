use std::collections::BTreeMap;

use yaah::{aoc};
use crate::util::parse::{to_num};

enum SelectMode { Max, Min }

fn select_mode(map: &BTreeMap<u32, u32>, mode: SelectMode) -> u32{
    let chosen = match mode {
        SelectMode::Max => map.iter().max_by(|a, b| a.1.cmp(b.1)),
        SelectMode::Min => map.iter().min_by(|a, b| a.1.cmp(b.1))
    }.expect("Map was empty");
    *chosen.0
}

#[aoc(day1, part1)]
fn day1_part1(_input: &'static str) -> usize {
    let list = to_num(_input);
    let mut inventory: BTreeMap<u32, u32> = std::collections::BTreeMap::new();

    for n in list {
        inventory.entry(n).and_modify(|count| *count += 1).or_insert(1);
    }

    let a = select_mode(&inventory, SelectMode::Max);
    inventory.remove(&a);
    let b = select_mode(&inventory, SelectMode::Max);
    inventory.remove(&b);
    let c = select_mode(&inventory, SelectMode::Max);

    a as usize * b as usize * c as usize
}


#[aoc(day1, part2)]
fn day1_part2(_input: &'static str) -> usize {
    let list = to_num(_input);
    let mut inventory: BTreeMap<u32, u32> = std::collections::BTreeMap::new();

    for n in list {
        inventory.entry(n).and_modify(|count| *count += 1).or_insert(1);
    }

    let a = select_mode(&inventory, SelectMode::Min);
    inventory.remove(&a);
    let b = select_mode(&inventory, SelectMode::Min);
    inventory.remove(&b);
    let c = select_mode(&inventory, SelectMode::Min);

    a as usize * b as usize * c as usize}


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
        let parsed = to_num(SAMPLE_INPUT);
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
