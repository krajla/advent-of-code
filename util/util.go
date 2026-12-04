package util

import (
	"bufio"
	"bytes"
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

// Lines splits input into lines, no alloc
func Lines(input []byte) iter.Seq2[int, []byte] {
	return func(yield func(int, []byte) bool) {
		rest := input
		for n := 0; len(rest) > 0; n++ {
			line := rest
			if i := bytes.IndexByte(rest, '\n'); i >= 0 {
				line, rest = rest[:i], rest[i+1:]
			} else {
				rest = nil
			}
			if !yield(n, line) {
				return
			}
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

// DeleteByte removes every c from s in place and returns the shortened slice, no alloc
func DeleteByte(s []byte, c byte) []byte {
	n := 0
	for _, b := range s {
		if b != c {
			s[n] = b
			n++
		}
	}
	return s[:n]
}
