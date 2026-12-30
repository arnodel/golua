# Benchmarks

Standard Lua benchmarks, to track golua's performance over time and compare
it with other Lua implementations.  [`bench_test.go`](bench_test.go) runs them
with Go's testing package.

## Running them

Check that every benchmark computes its expected result (this takes about 20
seconds, most of it Havlak):

```sh
go test ./benchmarks/
```

Time them:

```sh
go test -run '^$' -bench . -count 6 ./benchmarks/ > new.txt
```

The default build keeps account of CPU and memory use so that quotas can be
enforced, which costs a few percent.  Performance work targets the build
without it; add `-tags noquotas` to time that one:

```sh
go test -tags noquotas -run '^$' -bench . -count 6 ./benchmarks/ > new.txt
```

Each benchmark has a sub-benchmark per implementation, named `impl=golua` and
`impl=lua`.  Set `GOLUA_BENCH_LUA` to the path of a reference Lua interpreter
to add `impl=lua`, and to have the test check its results too:

```sh
GOLUA_BENCH_LUA=/usr/local/bin/lua go test -run '^$' -bench . -count 6 ./benchmarks/ > new.txt
```

golua runs in-process, and each iteration is one call of the benchmark.  The
reference Lua runs as a separate process for all of a benchmark's iterations,
so its time includes starting it and loading the benchmark, spread over the
iterations.

The `golua` command is built with a profile (see [below](#the-profile)), which
`go test` does not use: add `-pgo=default.pgo` to time what a build of the
command gets.

To see the effect of a change, compare runs before and after it with
[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat):

```sh
benchstat old.txt new.txt
```

To set golua beside the reference Lua in one run:

```sh
benchstat -col /impl new.txt
```

## Progress over revisions

[`gauge.sh`](gauge.sh) times golua at any number of revisions against C Lua
and prints a table: each benchmark's time at each revision as a multiple of
C Lua's, and their geomean.

```sh
benchmarks/gauge.sh -l /path/to/lua ed8ba02 lua5.5 my-branch
```

Every revision runs this checkout's benchmarks, so old revisions are timed on
programs added since, and all of them are built with `-tags noquotas`, and
with the revision's own profile if it has one.  The
revisions run in turn for a few rounds (`-n`, 3 by default) and the best time
counts.  A benchmark that a revision fails is shown as `-` and left out of
the geomean.  Each revision is a separate binary, so a difference of a few
percent on one benchmark can come from where the Go linker puts code; to
measure one change, compare the same binary with the change switched on and
off.  [`notes/benchmark-checkpoints.md`](../notes/benchmark-checkpoints.md)
keeps the results over time.

## The profile

[`default.pgo`](../default.pgo), at the root of the repository, is a CPU
profile that the Go compiler optimises golua with (profile-guided
optimisation): it inlines the calls the profile shows are hot, and turns hot
calls through an interface into direct ones.  `go build` and `go install` find
it beside `main.go` by themselves; a program that embeds golua has to be given
it (see the main [README](../README.md#a-faster-build-with-goluas-profile)).

[`pgo.sh`](pgo.sh) makes it: it runs every benchmark for the same time, in the
build with quotas and in the one without, both compiled without a profile, and
merges the two profiles.

```sh
benchmarks/pgo.sh       # make the profile, about 3 minutes
benchmarks/pgo.sh -c    # check that it is up to date
```

Four things to know about it:

  - **It is not tuned to the benchmarks.**  A profile made from the 14 Are We
    Fast Yet programs alone speeds up the 9 other programs, which it has never
    seen, as much as the full profile does (4.4% against 4.4% when this was
    introduced): what it records is which paths of the interpreter are hot,
    and those are much the same for any Lua program.
  - **It goes stale, one line at a time.**  The profile names functions and
    the lines of the calls in them, counted from the start of the function.
    So one line added or removed in a function, a line of comment included,
    moves every call after it in that function, and the profile no longer
    applies to those; the calls before it, and the other functions, keep it.
    In the run loop (`RunInThread`) that can be most of what the compiler
    does there, about a third of the gain, until the profile is made again.
    Nothing breaks: a call the compiler cannot match is compiled as without a
    profile.

    It shows as benchmarks that have nothing to do with the change getting
    slower, in instructions as well as in time.  A change to what a return
    does, made with one more line of comment in the run loop, measured
    fannkuch-redux at +4.9% instructions and sieve at +3.6%, neither of which
    returns from anything in its loop; the same change written in the same
    number of lines measured neither.  An edit of a hot function that keeps
    its number of lines keeps the profile.
  - **It is made again for each release, not for each change.**  The profile
    is 90K that git cannot store as a difference, and one commit in four
    changes the run loop: making it again each time would soon outweigh the
    rest of the repository.  A release is what `go install` gives, so that is
    when it has to be right.  `pgo.sh` records the run loop it made the
    profile for in [`pgo.sum`](pgo.sum), `pgo.sh -c` fails if the run loop has
    changed since, and CI runs that check on a release tag.  Before tagging,
    run the check, and make the profile again if it fails.
  - **It gets in the way of measuring such a change.**  When two revisions
    differ in the lines of the run loop, building both with the same profile
    favours the one the profile was made from: a comparison with the profile
    on both sides is good only for an edit that keeps the number of lines.
    Otherwise compare them with `-pgo=off` on both sides, or with a profile
    made for each, never with a new profile on one side and an older one on
    the other.

    Two profiles are not the same measurement either.  With a profile made
    for each side, benchmarks that a change does not touch have moved by up to
    3.6% either way, because the compiler inlined something else: read the
    whole suite and the instruction counts with `-pgo=off`, not one benchmark
    with a profile.

## Are We Fast Yet

[`awfy/`](awfy) holds the Lua port of the 14 benchmarks of
[Are We Fast Yet](https://github.com/smarr/are-we-fast-yet) (Marr, Daloze and
Mössenböck, *Cross-Language Compiler Benchmarking: Are We Fast Yet?*, DLS
2016), unchanged from commit 74306fe.  The suite was designed to compare
language implementations on the same object-oriented code, and covers method
calls, closures, table access, strings and allocation.

| Benchmark | What it does |
|---|---|
| bounce | balls bouncing in a box; field access and method calls |
| cd | aircraft collision detection with a red-black tree |
| deltablue | a constraint solver |
| havlak | loop recognition in a large control-flow graph; allocation |
| json | parsing a JSON document |
| list | building and walking linked lists |
| mandelbrot | the Mandelbrot set; floating-point arithmetic |
| nbody | the solar system's planets; floating-point arithmetic on fields |
| permute | generating permutations recursively |
| queens | the eight queens problem |
| richards | an operating system's task scheduler |
| sieve | the sieve of Eratosthenes |
| storage | building a tree of arrays; allocation |
| towers | the towers of Hanoi |

Its own harness is not included, as Go's testing package does the timing.
Each benchmark checks its own result, except nbody, which only knows its
result after 1 or 250,000 steps.  The test runs it for 1000 steps and checks
its energy against what PUC Lua computes.

The suite chooses between bitwise operators and the `bit32` library by
comparing `_VERSION` with `"Lua 5.3"`.  golua's `"Golua 5.5"` sorts before
it, so `bench_test.go` sets `_VERSION` to `"Lua 5.5"` before loading the
benchmarks rather than change the vendored files.

The files keep their license headers: most are MIT, havlak is Apache 2.0,
richards and deltablue carry Mario Wolczko's terms, and nbody comes from the
Benchmarks Game.  See [`awfy/LICENSE.md`](awfy/LICENSE.md) and
[`awfy/AUTORS.md`](awfy/AUTORS.md).

## The Computer Language Benchmarks Game

[`clbg/`](clbg) holds seven of the
[Benchmarks Game](https://benchmarksgame-team.pages.debian.net/benchmarksgame/)'s
Lua programs.  They are under the Benchmarks Game's revised BSD license,
[`clbg/LICENSE`](clbg/LICENSE).

Three of them, by Mike Pall, are numeric and Are We Fast Yet lacks them.
They come from [gligneul/Lua-Benchmarks](https://github.com/gligneul/Lua-Benchmarks)
by way of [apogee](https://github.com/matjam/apogee), which changed each to
return a function computing its result in place of printing it.

| Benchmark | What it does |
|---|---|
| binary-trees | allocating and walking binary trees, depth 12; the garbage collector |
| fannkuch-redux | permutations of 9 elements in arrays |
| spectral-norm | the spectral norm of a 200×200 matrix; calls and arithmetic |

The other four cover what the rest of the suite leaves out (see
[Coverage](#coverage)).  fasta, k-nucleotide and regex-dna come from
gligneul/Lua-Benchmarks, and coroutine-ring, the Benchmarks Game's
thread-ring, from [LuaJIT-test-cleanup](https://github.com/LuaJIT/LuaJIT-test-cleanup).
Each was changed to return a function computing its output, in place of
reading stdin and writing stdout; each file's header says how.

| Benchmark | What it does |
|---|---|
| fasta | generating 250 KB of DNA sequences; `%`, string.sub, string.char with 2047 arguments, varargs, load |
| k-nucleotide | counting the substrings of a sequence; string keys, an `__index` metamethod, table.sort with a comparison function |
| regex-dna | matching and substituting patterns in a sequence; the string library's pattern matching |
| coroutine-ring | passing a token around a ring of 503 coroutines 100,000 times; coroutine.resume and coroutine.yield |

k-nucleotide and regex-dna read the output of fasta, which the test computes
once before timing them.

## Other programs

[`extra/`](extra) holds four programs from neither suite.

| Benchmark | What it does | From |
|---|---|---|
| md5 | hashing 16 KB of text 20 times; the bitwise operators | md5test.lua from [Lua BitOp](https://bitop.luajit.org/) 1.0.3, public domain |
| life | 200 generations of Conway's Game of Life on 40×20 cells; building strings by concatenation, global variables | test/life.lua from Lua 5.1.5, MIT |
| arrays | arrays of 200 numbers built and walked 800 times; appending with `t[#t + 1]` and `table.insert`, a stack popped with `table.remove`, `ipairs`, the length operator | written for these benchmarks |
| records | 100 records made and walked 400 times; constructors with fields, a dictionary indexed by computed strings, `pairs` | written for these benchmarks |

md5 used the bit library, which Lua 5.3 replaced with operators.  It now
uses the operators, and still passes the original's test vectors.  life drew
each generation on a terminal; it now returns the last one.

## Loading

The benchmarks above time running a program, not loading it.  `BenchmarkLoad`
times `load` on source that [`extra/load.lua`](extra/load.lua) reads or makes:

| Benchmark | What it loads |
|---|---|
| programs | 11 files of these benchmarks: many functions, none very long |
| table | a table constructor with 2,000 records, as in a data file |
| statements | 2,000 lines of assignments and calls on the same two locals |
| branches | 2,000 `if` statements |

The last three are one long function each.  They show a compiler pass whose
work grows faster than the code: v0.4.2 had one, and took 50 times as long as
v0.4.1 to load the table.

They are a suite of their own, so that the results of the other one can still
be compared with older ones, and are not part of the profile.  **Before a
release, compare both suites with the previous release:**

```sh
benchmarks/gauge.sh v0.4.1 lua5.5
benchmarks/gauge.sh -s Load v0.4.1 lua5.5
```

## Coverage

Are We Fast Yet keeps to features that all its languages share: objects,
closures, arrays and maps.  So it leaves out most of what is particular to
Lua, and the three numeric Benchmarks Game programs add little of it.
Counting the opcodes each benchmark executes showed that the first 17
benchmarks never run string concatenation or floor division, hardly ever
`^`, and run the bitwise operators and `%` at under 2% of their opcodes.
They rarely call the string library, and never resume a coroutine.  A
change that made those slower would not show.

The last six benchmarks fill those gaps:

| | in the first 17, at most | in the new ones |
|---|---|---|
| bitwise operators | 1.7% of opcodes (storage) | 21% (md5) |
| `%` | 1.7% (storage) | 3.1% (fasta) |
| concatenation | never | 1.7% (life), with strings growing to 820 bytes |
| coroutines | never | 100,000 switches each way (coroutine-ring) |
| string library | rarely | 70% of regex-dna's time, in pattern matching; string.sub on every step of k-nucleotide |

Floor division, `^` and error handling with `pcall` are still not covered.

Tables are in every benchmark, but mostly as Are We Fast Yet uses them:
objects with fields named in the source, and arrays indexed by a counter.
What Lua programs do with tables all the time hardly appears.  The length
operator is 0.13% of the opcodes of those 23 benchmarks, and 2% of the one
that uses it most (json); few of them append to an array in a loop that
matters, make records with a constructor, index a table by a string they
have computed, or walk one with `pairs`.  The last two benchmarks do little
else:

| | in the other 23 | in arrays and records |
|---|---|---|
| the length operator | 0.13% of opcodes, at most 2% (json) | 6.6% (arrays) |
| a store with a computed key, `t[k] = v` | 4.5%, mostly into slots that hold a value already | 8.1% (arrays), nearly all appends |
| iterator calls of `pairs` and `ipairs` | rare | a fifth of records' opcodes receive their results |

## Sizes

The first 17 benchmarks run at the sizes apogee uses, so results can be set
beside its own: cd with 10 aircraft, deltablue with chains of 1000 variables,
havlak at its smallest size, mandelbrot at 500×500, and one inner iteration
for the others.  The last eight have sizes chosen to take 10 to 50
milliseconds in PUC Lua.
