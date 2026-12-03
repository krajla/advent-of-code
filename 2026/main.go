package main

import (
	"adventofcode/day1"
	"adventofcode/day2"
	"adventofcode/day3"
	"adventofcode/runner"
)

var days = map[int]runner.Runner{
	1: runner.Day(day1.Part1, day1.Part2),
	2: runner.Day(day2.Part1, day2.Part2),
	3: runner.Day(day3.Part1, day3.Part2),
}

func main() { runner.Main(days) }
