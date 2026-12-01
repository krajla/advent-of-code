package main

import (
	"adventofcode/day1"
	"adventofcode/runner"
)

var days = map[int]runner.Runner{
	1: runner.Day(day1.Parse, day1.Part1, day1.Part2),
}

func main() { runner.Main(days) }
