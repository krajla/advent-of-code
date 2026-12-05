package day5

import (
	"strings"
)

type applyFunc func(n int) int

// [A]: When pressed, appends A to the displayed value. (If the displayed value was 0, it is replaced with A instead.) So, if the screen currently shows 0, pushing [3] once would change the value to 3, and pushing it a second time would change the value to 33.
func digit(b byte) applyFunc {
	d := int(b)
	return func(n int) int {
		return n*10 + d
	}
}

// [*A]: When pressed, multiplies the displayed value by A. If the screen currently shows 0, pushing [*11] once would leave the value as 0; if the screen currently shows 123, pushing [*11] would change the value to 1353.
func mult(b byte) applyFunc {
	d := int(b)
	return func(n int) int {
		return n * d
	}
}

// [/A]: When pressed, divides the displayed value by A, rounded down. If the screen currently shows 118, pushing [/7] would change the value to 16; pushing [/7] again would change the value to 2.
func div(b byte) applyFunc {
	d := int(b)
	return func(n int) int {
		return n / d
	}
}

// [A->B]: When pressed, replaces all instances of A in the displayed value with B. If the screen currently shows 101, pushing [1->8] would change the value to 808. If the screen currently shows 0, pushing [0->8] would change the value to 8.
func replace(ab, bb byte) applyFunc {
	a := int(ab)
	b := int(bb)

	return func(n int) int {
		if n == 0 {
			if a == 0 {
				return b
			}
			return 0
		}
		r, place := 0, 1
		for n > 0 {
			d := n % 10
			if d == a {
				d = b
			}
			r += d * place
			place *= 10
			n /= 10
		}
		return r
	}
}

// [oct]: When pressed, replaces the displayed value with the digits of its octal representation. If the screen currently shows 123, pushing [oct] would change the value to 173; pushing [oct] a second time would change the value to 255.
func oct() applyFunc {
	return func(n int) int {
		o, place := 0, 1
		for n > 0 {
			o += (n % 8) * place
			place *= 10
			n /= 8
		}
		return o
	}
}

// [bksp]: When pressed, removes the rightmost digit of the displayed value. (If the displayed value only had one digit, the value becomes 0 instead.) If the screen currently shows 26, pushing [bksp] would change the value to 2; pushing [bksp] a second time would change the value to 0, and pushing [bksp] again would leave the value as 0.
func bksp() applyFunc {
	return func(n int) int {
		return n / 10
	}
}

func mapAppliers(strs []string) []applyFunc {
	appliers := make([]applyFunc, len(strs))
	for i, s := range strs {
		switch {
		case s[1] == '*':
			appliers[i] = mult(s[2] - '0')
		case s[1] == '/':
			appliers[i] = div(s[2] - '0')
		case s[1] == 'o':
			appliers[i] = oct()
		case s[1] == 'b':
			appliers[i] = bksp()
		case s[2] == '-':
			appliers[i] = replace(s[1]-'0', s[4]-'0')
		default:
			appliers[i] = digit(s[1] - '0')
		}
	}

	return appliers
}

func Part1(input []byte) int {
	res := 0
	// Results small enough with 3 operations to fit into 1000
	var visited [1000]int
	visited[0] = 1
	visit := func(n, tier int) bool {
		tierDid := visited[n]
		if tierDid != 0 && int(tierDid) <= tier+1 {
			return true
		}
		if tierDid == 0 {
			res += n
		}
		visited[n] = tier + 1
		return false
	}

	appliers := mapAppliers(strings.Split(string(input), " "))
	for _, a1 := range appliers {
		n1 := a1(0)
		if visit(n1, 1) {
			continue
		}

		for _, a2 := range appliers {
			n2 := a2(n1)

			if visit(n2, 2) {
				continue
			}
			for _, a3 := range appliers {
				n3 := a3(n2)
				visit(n3, 3)
			}
		}
	}

	return res
}

func Part2(input []byte) int {
	res := 0
	// We stop searching if results over 4 digits, so its safe at 10000
	var visited [10000]bool

	appliers := mapAppliers(strings.Split(string(input), " "))
	var applyRec func(n int)
	applyRec = func(n int) {
		visited[n] = true
		res += n
		for _, a := range appliers {
			if nn := a(n); nn < 10000 && !visited[nn] {
				applyRec(nn)
			}
		}
	}
	applyRec(0)

	return res
}
