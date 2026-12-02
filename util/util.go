package util

import (
	"bufio"
	"iter"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func LenInt(i int) int {
	if i == 0 {
		return 1
	}
	count := 0
	for i != 0 {
		i /= 10
		count++
	}
	return count
}

func QuickAtoi(str string) int {
	n, err := strconv.Atoi(str)
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func SplitParseLine(line string, skip int) []int {
	parts := strings.Split(line, " ")
	parts = slices.DeleteFunc(parts, func(s string) bool {
		return s == ""
	})

	elements := make([]int, 0, len(parts))
	for i := skip; i < len(parts); i++ {
		el := QuickAtoi(strings.TrimSpace(parts[i]))
		elements = append(elements, el)
	}
	return elements
}

func IntAbs(n int) int {
	if n < 0 {
		return n * -1
	}
	return n
}

func FileScanner(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		file, err := os.Open(path)
		if err != nil {
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			if !yield(scanner.Text()) {
				return
			}
		}
		if scanner.Err() != nil {
			return
		}
	}
}

func NumSliceToNum[T ~int](slice []T) int {
	num := 0
	for _, s := range slice {
		num = num*10 + int(s)
	}
	return num
}

func Min[T ~int](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T ~int](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Range struct {
	Start int
	End   int
}

func CmpRange(a, b Range) int {
	if a.Start != b.Start {
		return a.Start - b.Start
	}
	return a.End - b.End
}

func (a Range) Overlaps(b Range) bool {
	return a.Start <= b.End && a.End >= b.Start
}
