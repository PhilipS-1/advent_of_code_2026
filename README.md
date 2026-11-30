# Advent of Code 2026

My solutions for [Advent of Code 2026](https://adventofcode.com/2026), written in Go.

## Requirements

- Go 1.27 or newer (`go version` to check)

## Layout

```
day00/          scratch folder for trying things out
dayNN/          one folder per puzzle day
  main.go       solution: reads input.txt and prints the answers
  *_test.go     tests, usually against the puzzle's example input
  input.txt     personal puzzle input (not committed, see below)
internal/aoc/   shared helpers, usable only from inside this repo
```

## Puzzle input

Puzzle inputs are not committed: the Advent of Code author asks that they not be
published, so `.gitignore` excludes every `input.txt`. To run a day, download your
input from that day's puzzle page and save it as `input.txt` in the day's folder.

## Running

Run a day from inside its folder, because `input.txt` is looked up relative to the
current directory:

```sh
cd day01
go run .
```

## Testing

```sh
go test ./...          # all tests, from the repo root
go test ./day01        # one day
go test -v ./day01     # list each test by name
```

Tests run inside their package's folder, so they find that day's files from
anywhere.
