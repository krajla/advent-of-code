package main

import (
	"adventofcode/day1"
	"adventofcode/day2"
	"adventofcode/day3"
	"adventofcode/day4"
	"adventofcode/day5"
	"adventofcode/runner"
)

var days = map[int]runner.Runner{
	1: runner.Day(day1.Part1, day1.Part2),
	2: runner.Day(day2.Part1, day2.Part2),
	3: runner.Day(day3.Part1, day3.Part2),
	4: runner.Day(day4.Part1, day4.Part2),
	5: runner.Day(day5.Part1, day5.Part2),
}

func main() { runner.Main(days) }
