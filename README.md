# Advent of Code 2026

Go solutions, run through a small CLI called `aoc`.

## Setup

You need Go 1.27 or later. Run commands from inside the repository.

```sh
go run . <command>        # run without building
go build -o aoc .         # or build a binary, then use ./aoc <command>
```

The examples below use `aoc`. Substitute `go run .` or `./aoc` as you prefer.

Puzzle inputs are embedded at compile time. If you use a built binary, rebuild it
after changing code or input files. `go run .` picks up changes by itself.

## A new day

1. Scaffold the day:

   ```sh
   aoc new 2
   ```

   This creates:

   - `internal/days/day02/day02.go`: the solution, with `Part1` and `Part2`
   - `internal/days/day02/day02_test.go`: the example test
   - `internal/input/data/day02.txt` and `day02_example.txt`: empty input files

   It also registers the day in `internal/days/days.go`.

   If the puzzle has no example, use `aoc new 2 --no-example`, or delete
   `day02_example.txt`, and skip steps 3 and 4.

2. Get your input, with `aoc fetch 2` (see below) or by pasting it into `day02.txt`.
3. Paste the puzzle's example into `day02_example.txt`.
4. Set `wantPart1` in the test file to the example's answer.
5. Write `Part1`, then check it:

   ```sh
   go test ./internal/days/day02/
   aoc run 2 -p 1
   ```

## Commands

### `run`

```sh
aoc run 5                 # both parts on your real input
aoc run 5 -p 2            # part 2 only
aoc run 5 -e              # use the example input
aoc run 5 -i my.txt       # use a file from disk
```

| Flag            | Meaning                                  |
| --------------- | ---------------------------------------- |
| `-p`, `--part`  | Part to run: 1 or 2 (default: both)      |
| `-e`, `--example` | Use the example input                  |
| `-i`, `--input` | Read input from a file (overrides `-e`)  |
| `-a`, `--all`   | Run every registered day                 |

With `-e`, a day that has no `_example.txt` file is skipped, which isn't an error.

A part you haven't written yet prints `not implemented` and isn't treated as an error.

`run --all` accepts `-e` and `-p`, but not `-i` or a day number. If a day fails, the
others still run, and the errors are listed at the end with a non-zero exit code.

### `new`

```sh
aoc new 5
aoc new 5 --no-example    # don't create an example input file
aoc new 5 --force         # overwrite an existing day
```

**`--force` replaces the day's `.go` and test files, so any solution in them is lost.**
Existing input files are left alone, but a deleted example file is created again
unless you add `--no-example`.

### `fetch`

Downloads your puzzle input into `internal/input/data/`.

```sh
export AOC_SESSION=<your session cookie>
aoc fetch 5
```

To find the cookie, log in at [adventofcode.com](https://adventofcode.com), open your
browser's developer tools, and copy the value of the `session` cookie. Treat it like
a password and don't commit it. You can also pass it with `--session`, though that
leaves it in your shell history.

Set `AOC_CONTACT` (for example, to an email address) to include contact details in
the request, as Advent of Code asks of automated tools.

`fetch` won't overwrite a non-empty input file. Delete the file to download it again.

### `list`

```sh
aoc list
```

Shows each registered day, whether its real input is present, and whether it has an
example (`none` if not).

## Testing

```sh
go test ./...                       # everything
go test -v ./internal/days/day05/   # one day, with details
```

A part's example test is skipped while its `want` value is empty. The whole test is
skipped if the day has no example file.

## Layout

| Path                   | Contents                                  |
| ---------------------- | ----------------------------------------- |
| `cmd/`                 | CLI commands                              |
| `internal/days/dayNN/` | One package per day                       |
| `internal/input/`      | Input loading, with files in `data/`      |
| `internal/parse/`      | Parsing helpers: `Lines`, `Ints`, `Blocks` |
| `internal/solution/`   | The `Solution` interface and day registry |

## A note on puzzle inputs

Advent of Code [asks people not to share their inputs or puzzle text](https://adventofcode.com/about#legal).
`.gitignore` doesn't currently exclude `internal/input/data/`, so check this before
making the repository public.
