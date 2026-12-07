# 2026 Challenges

**Table of contents:**

- [Day 1](/2026/day-01)
- [Day 2](/2026/day-02)
- [Day 3](/2026/day-03)
- [Day 4](/2026/day-04)
- [Day 5](/2026/day-05)
- [Day 6](/2026/day-06)
- [Day 7](/2026/day-07)

## Instructions

### Create day directory from a template

```bash
make new-day DAY=1
```

### Run tests

To run all the tests:

```bash
make test
```

To run a specific day's tests:

```bash
make test-day DAY=1
```

### Run day solution

```bash
make run-day DAY=1
```

## Structure

Each day is in its own directory, like so:

```
2026/
├── day-01/
│   ├── solution.go
│   ├── solution_test.go
│   └── input.txt
└── day-02/
    ├── solution.go
    ├── solution_test.go
    └── input.txt
```
