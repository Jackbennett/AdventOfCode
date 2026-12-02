use yaah::{aoc_lib, aoc_year};

aoc_year!(2026);


#[allow(unused)]
mod util {
    pub mod point;
    pub mod parse;
}

mod days {
    pub mod day01;
    // pub mod day02;
}


aoc_lib!(with_benchmarks);
