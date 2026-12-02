package runner

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
)

func Main(days map[int]Runner) {
	ex := flag.Bool("ex", false, "use example.txt instead of input.txt")
	bench := flag.Bool("bench", false, "benchmark each part with testing.Benchmark")
	flag.Parse()

	file := "input.txt"
	if *ex {
		file = "example.txt"
	}

	sorted := slices.Sorted(maps.Keys(days))
	var selected []int
	switch arg := flag.Arg(0); arg {
	case "":
		selected = sorted[len(sorted)-1:]
	case "all":
		selected = sorted
	default:
		day, err := strconv.Atoi(arg)
		if err != nil {
			log.Fatalf("invalid day %q", arg)
		}
		if _, ok := days[day]; !ok {
			log.Fatalf("day %d is not registered", day)
		}
		selected = []int{day}
	}

	for _, day := range selected {
		days[day](day, fmt.Sprintf("./day%d/%s", day, file), *bench)
	}
}
