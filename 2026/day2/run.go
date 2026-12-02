package day2

// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)
var colorId = [256]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

// for debug prints
const colors = "roygbv"

func distance(from, to byte) int {
	return (colorId[to]-colorId[from]+5)%6 + 1
}

func Part1(input []byte) int {
	res := 0
	var current byte = 'r'
	for _, next := range input {
		res += distance(current, next)
		current = next
	}

	return res
}

func findFarthestAvail(id int, avail [6]int) (int, int) {
	for d := 5; d > 0; d-- {
		candidate := (id + d) % 6
		if avail[candidate] > 0 {
			return candidate, d
		}
	}

	return 0, 0
}

func Part2(input []byte) int {
	freq := [6]int{}
	for _, c := range input {
		freq[colorId[c]] += 1
	}

	distance := 0
	current := colorId['r']
	var d int
	for {
		distance += freq[current] * 6
		freq[current] = 0
		current, d = findFarthestAvail(current, freq)
		if d == 0 {
			break
		}

		// count distance to that letter and lower it from freq so we dont count the full 6 again
		distance += d
		freq[current] -= 1
	}

	return distance
}
