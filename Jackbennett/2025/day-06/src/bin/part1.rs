use core::ops::{Add, Div, Mul, Sub};
use regex::Regex;

fn main() {
    let input = include_str!("../../input.txt");
    let ans = challenge(input);

    println!("Day 6 Part 1, {}", ans)
}

#[derive(Debug)]
struct Homework {
    rows: Vec<Vec<u64>>,
    operands: Vec<fn(u64, u64) -> u64>,
}

impl Homework {
    pub fn count(&self) -> usize {
        self.rows.get(0).unwrap().len()
    }
    pub fn fn_on_column(&self, i: usize) -> u64 {
        let f = self.operands[i];

        let mut consume = self.rows.iter().map(|row| row[i]);
        let mut acc = consume.next().unwrap();
        for n in consume {
            acc = f(acc, n);
            // println!("{:?} into {}", n, acc);
        }

        acc
    }
}

fn parse(i: &str) -> Homework {
    let mut hw = Homework {
        operands: Vec::new(),
        rows: Vec::new(),
    };
    let start_line: Regex = Regex::new(r"(?muR)^\s*\d").unwrap();
    let find_value: Regex = Regex::new(r"(?muR)(\d+)[\s$]?").unwrap();
    let find_op: Regex = Regex::new(r"(?muR)([\+\-\*\/])[\s$]+").unwrap();

    for ln in i.lines() {
        if start_line.is_match(ln) {
            let mut row: Vec<u64> = vec![];
            for (_, [val]) in find_value.captures_iter(ln).map(|c| c.extract()) {
                row.push(val.parse::<u64>().unwrap());
            }
            println!("\t {:?}", &row);
            hw.rows.push(row);
        } else {
            let mut ops: Vec<fn(_, u64) -> _> = vec![];
            for (_, [val]) in find_op.captures_iter(ln).map(|c| c.extract()) {
                let token = match val {
                    x if x.starts_with('+') => Add::<u64>::add,
                    x if x.starts_with('-') => Sub::<u64>::sub,
                    x if x.starts_with('*') => Mul::<u64>::mul,
                    x if x.starts_with('/') => Div::<u64>::div,
                    &_ => panic!("Failed parsing ops"),
                };
                ops.push(token);
            }
            println!("\t {:?}", &ops);
            hw.operands = ops
        }
    }
    hw
}

fn challenge(input: &str) -> u64 {
    let maybe = parse(input);

    let mut limit = maybe.count();
    let mut total: u64 = 0;
    for col in 0..limit {
        let val = maybe.fn_on_column(col);
        println!("row equals {}", val);
        total += val;
    }

    total
}

#[cfg(test)]
mod tests {
    use super::*;
    const EXAMPLE: &str = "123 328  51 64
 45 64  387 23
  6 98  215 314
*   +   *   + ";

    #[test]
    fn check() {
        let maybe = parse(EXAMPLE);

        println! {"parsed as: {:?}", maybe};

        let col0 = &maybe.fn_on_column(0);
        assert_eq!(col0, &33210);
    }

    #[test]
    fn clue() {
        assert_eq!(challenge(EXAMPLE), 4277556)
    }
}
