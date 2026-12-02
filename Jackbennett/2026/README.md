# Advent of Code 2026 solutions

- Run the last solution with: `cargo run --release`
- Run all solutions with: `cargo run --release -- -a`

- Run the benchmarks with: `cargo bench --bench aoc-bench`


## Tips

For Advent of Code (AoC) in Rust, the cleanest approach is a single year crate with per-day modules (src/days/day01.rs) or binaries (src/bin/day01.rs) paired with a shared library for utilities and input parsing. Opinions on the exact layout vary on Reddit.

1. Per-Day Modules + Shared lib.rs (Fastest Iteration)

Keep all days in one crate so Cargo shares dependencies and compiles quickly.
• Put shared helpers (grid types, parsers, timers) in src/lib.rs.
• Put each puzzle in src/days/day01.rs, src/days/day02.rs, etc., exposing part1(&str) and part2(&str) functions.
• Register modules in src/days/mod.rs and dispatch by CLI argument in src/main.rs (e.g., cargo run -- 1).

2. Per-Day Binaries in src/bin/ (Quick One-Off Runs)

Use Cargo's built-in multi-binary convention when you want to run a day directly without a custom CLI router.
• Place each day in src/bin/day01.rs, src/bin/day02.rs, etc.
• Keep shared helpers in src/lib.rs and import them via your_crate::....
• Run a single day with cargo run --bin day01.

3. Cargo Workspace or Separate Crates (Strict Isolation)

Use a workspace when you want separate crates per day or per year.
• Per-year crate in a workspace: Keeps each year isolated while sharing workspace dependencies and input/tooling crates.
• Per-day crates: Isolates day-specific crates and compile errors, at the cost of slower full builds and more boilerplate.
