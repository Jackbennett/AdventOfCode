# Day 1 release timings

	Advent Of Code 2026

Day 1 - Part 1: 261880080
	generator: 221ns
	solver: 405.053µs

Day 1 - Part 2: 80366627
	generator: 81ns
	solver: 385.787µs


running 3 tests
test days::day01::tests::test_generator ... ignored
test days::day01::tests::test_sample_day2 ... ignored
test days::day01::tests::test_selections ... ignored

test result: ok. 0 passed; 0 failed; 3 ignored; 0 measured; 0 filtered out; finished in 0.00s

## Bench results attempt 1
running 0 tests

test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s

Day 1 part 1            time:   [105.34 µs 109.21 µs 114.18 µs]
                        change: [+32.744% +39.160% +45.798%] (p = 0.00 < 0.05)
                        Performance has regressed.

Day 1 part 2            time:   [96.664 µs 97.786 µs 99.081 µs]
                        change: [-0.4333% +0.1817% +0.8629%] (p = 0.59 > 0.05)
                        No change in performance detected.
Found 8 outliers among 100 measurements (8.00%)
  8 (8.00%) high severe

running 3 tests
test days::day01::tests::test_generator ... ignored
test days::day01::tests::test_sample_day2 ... ignored
test days::day01::tests::test_selections ... ignored

test result: ok. 0 passed; 0 failed; 3 ignored; 0 measured; 0 filtered out; finished in 0.00s



## Attempt 2 cleanup

        Advent Of Code 2026

Day 1 - Part 1: 261880080
        generator: 80ns
        solver: 187.997µs

Day 1 - Part 2: 80366627
        generator: 30ns
        solver: 186.093µs


running 0 tests

test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s

Day 1 part 1            time:   [104.38 µs 106.54 µs 109.43 µs]
                        change: [-8.6312% -2.8942% +3.9168%] (p = 0.37 > 0.05)
                        No change in performance detected.

Day 1 part 2            time:   [96.772 µs 96.944 µs 97.134 µs]
                        change: [+0.2464% +0.9444% +1.5862%] (p = 0.01 < 0.05)
                        Change within noise threshold.
Found 10 outliers among 100 measurements (10.00%)
  6 (6.00%) high mild
  4 (4.00%) high severe
