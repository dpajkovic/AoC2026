# Advent of Code 2026 - Go Solutions

[![Go tests](https://github.com/dpajkovic/AoC2026/actions/workflows/test.yml/badge.svg)](https://github.com/dpajkovic/AoC2026/actions/workflows/test.yml) ![day](https://img.shields.io/badge/day%20📅-12-blue) ![stars](https://img.shields.io/badge/stars%20⭐-24-yellow) ![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/dpajkovic/AoC2026?filename=%2Fd01%2Fgo.mod&logo=go) ![GitHub License](https://img.shields.io/github/license/dpajkovic/AoC2026)

This repository contains my solutions for [Advent of Code 2026](https://adventofcode.com/2026) implemented in Go.

## Overview

Advent of Code is an annual event featuring a series of coding challenges released daily from December 1st through December 12th. Each day presents two related problems of increasing difficulty.

## Project Structure

![Project structure](./AoC2026.svg)

Each day (`dXX`) is organized as a separate module containing:

- **main.go**: Entry point that reads input and calls both part solvers
- **input.txt**: The actual puzzle input
- **testinput.txt**: Sample input for testing (typically from problem description)
- **p1/**: Part 1 solution with tests
- **p2/**: Part 2 solution with tests

## Days Completed

- [x] Day 01 - Dusty Shed
- [x] Day 02 - Fulminating Farmland
- [x] Day 03 - Foggy Forest
- [x] Day 04 - Perilous Pier
- [x] Day 05 - Rhythmic Factory
- [x] Day 06 - Obscured Airfield
- [x] Day 07 - Lava Flows
- [x] Day 08 - Word Pass
- [x] Day 09 - Peaceful Parlor
- [x] Day 10 - Icy Expanse
- [x] Day 11 - Sprawling Warehouse
- [x] Day 12 - Unfathomable Workshop

## Scaffolding new day

Use provided cookiecutter template:

```bash
cookiecutter --no-input cookiecutter-AoC2026.zip day_number=XX
```

## Building & Running

### Run a specific day's solution

```bash
cd dXX
go run main.go
```

### Run tests for a specific part

```bash
cd dXX/p1
go test -v
```

Or for part 2:

```bash
cd dXX/p2
go test -v
```

### Run all tests

```bash
go test ./...
```

## Code Style

- Follows [Effective Go](https://golang.org/doc/effective_go) conventions
- Clear, readable variable and function names
- Comprehensive test coverage for each solution
- Minimal external dependencies (mostly standard library)

## Tools & Environment

- **Language**: Go 1.27+
- **Testing**: Go's built-in `testing` package
- **IDE**: VS Code, Helix

## Notes

This is a learning exercise focusing on:

- Problem-solving and algorithmic thinking
- Go language idioms and best practices
- Writing efficient, clean code under time constraints

## Resources

- [Advent of Code 2026](https://adventofcode.com/2026)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Documentation](https://golang.org/doc/)

---

**Start Date**: December 1, 2026  
**Language**: Go  
**Status**: In Progress
