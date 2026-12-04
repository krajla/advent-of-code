package day4

import (
	"adventofcode/util"
)

func check(set, in []byte) bool {
	for i := range set {
		want := set[i]
		for slot := i; slot < len(in); slot += len(set) {
			if in[slot] == '?' {
				continue
			}
			// our set's wildcard ? remain so until it becomes concrete in the check simulation
			if want == '?' {
				want = in[slot]
				continue
			}
			if want != in[slot] {
				return false
			}
		}
	}

	return true
}

func Part1(input []byte) int {
	res := 0
	for _, line := range util.Lines(input) {
		for i := 1; i <= len(input); i++ {
			if check(line[:i], line) {
				res += i
				break
			}
		}
	}

	return res
}

func Part2(input []byte) int {
	input = util.DeleteByte(input, '\n')

	for i := 1; i <= len(input); i++ {
		if check(input[:i], input) {
			return i
		}
	}

	return -1
}
