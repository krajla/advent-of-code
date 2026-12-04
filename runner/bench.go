package runner

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"testing"
	"time"
)

type Runner func(day int, path string, bench bool)

func Run[Out any](name string, read time.Duration, input []byte, solve func([]byte) Out) {
	t0 := time.Now()
	out := solve(input)
	t1 := time.Now()
	fmt.Printf("%s: %v | io read %v | solve %v\n", name, out, read, t1.Sub(t0))
}

func Bench[Out any](name string, read time.Duration, input []byte, solve func([]byte) Out) {
	out := solve(bytes.Clone(input))
	buf := make([]byte, len(input))

	// StopTimer and StartTimer read memstats with a stop-the-world on each call,
	// which makes fast parts take minutes, so the copy is timed with the solve
	// and subtracted after.
	const copies = 1000
	t0 := time.Now()
	for range copies {
		copy(buf, input)
	}
	cp := time.Since(t0) / copies

	r := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			copy(buf, input)
			solve(buf)
		}
	})
	fmt.Printf("%s: %v | io read %v | solve %v/op %d B/op %d allocs/op (n=%d)\n",
		name, out, read, time.Duration(r.NsPerOp())-cp, r.AllocedBytesPerOp(), r.AllocsPerOp(), r.N)
}

func Day[Out any](parts ...func(input []byte) Out) Runner {
	return func(day int, path string, bench bool) {
		t0 := time.Now()
		input, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		read := time.Since(t0)
		for i, part := range parts {
			name := fmt.Sprintf("Day%d Pt%d", day, i+1)
			if bench {
				Bench(name, read, input, part)
			} else {
				Run(name, read, input, part)
			}
		}
	}
}
