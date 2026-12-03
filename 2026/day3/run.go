package day3

import (
	"adventofcode/util"
	"slices"
)

func diagCoord(i, j, rows int) int {
	return j - i + rows - 1
}

func Part1(input []byte) int {
	columns := slices.Index(input, '\n')
	diagCandidates := make([][]int, columns*2-1)

	hitAt := func(row, column int) bool {
		// +1 because of newline
		return input[row*(columns+1)+column] == '#'
	}

	res := 0
	for row, line := range util.Lines(input) {
		for column, c := range line {
			if c != '#' {
				continue
			}
			diag := diagCoord(row, column, columns)

			for _, candidateRow := range diagCandidates[diag] {
				side := row - candidateRow
				if hitAt(candidateRow, column) && hitAt(row, column-side) {
					res++
				}
			}
			diagCandidates[diag] = append(diagCandidates[diag], row)
		}
	}
	return res
}

type point struct{ row, column int }

func Part2(input []byte) int {
	columns := slices.Index(input, '\n')

	hitAt := func(p point) bool {
		inside := p.row >= 0 && p.row < columns && p.column >= 0 && p.column < columns
		// +1 because of newline
		return inside && input[p.row*(columns+1)+p.column] == '#'
	}

	var candidates []point
	res := 0
	for row, line := range util.Lines(input) {
		for column, c := range line {
			if c != '#' {
				continue
			}
			for _, candidate := range candidates {
				sideRow, sideColumn := row-candidate.row, column-candidate.column
				fromCurrent := point{row - sideColumn, column + sideRow}
				fromCandidate := point{candidate.row - sideColumn, candidate.column + sideRow}
				if hitAt(fromCurrent) && hitAt(fromCandidate) {
					res++
				}
			}
			candidates = append(candidates, point{row, column})
		}
	}

	return res / 2
}
