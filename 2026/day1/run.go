package day1

import (
	"adventofcode/util"
)

type StuffCount struct {
	ID    int
	Count int
}

func Parse(path string) map[int]int {
	hits := make(map[int]int)
	for line := range util.FileScanner(path) {
		hits[util.QuickAtoi(line)]++
	}
	return hits
}

func Part1(hits map[int]int) int {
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

func Part2(hits map[int]int) int {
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
