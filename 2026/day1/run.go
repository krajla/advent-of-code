package day1

import (
	"adventofcode/util"
	"bytes"
)

type StuffCount struct {
	ID    int
	Count int
}

func parse(input []byte) map[int]int {
	hits := make(map[int]int)
	for line := range bytes.Lines(input) {
		hits[util.QuickAtoi(string(bytes.TrimSpace(line)))]++
	}
	return hits
}

func Part1(input []byte) int {
	hits := parse(input)
	h := util.NewHeap(func(a, b StuffCount) bool { return a.Count > b.Count })
	for id, c := range hits {
		h.Push(StuffCount{id, c})
	}

	res := 1
	for range 3 {
		res *= h.Pop().ID
	}
	return res
}

func Part2(input []byte) int {
	hits := parse(input)
	h := util.NewHeap(func(a, b StuffCount) bool { return a.Count < b.Count })
	for id, c := range hits {
		h.Push(StuffCount{id, c})
	}

	res := 1
	for range 3 {
		res *= h.Pop().ID
	}
	return res
}
