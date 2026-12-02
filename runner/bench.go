package runner

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Runner func(day int, path string)

func Run[Out any](name string, read time.Duration, input []byte, solve func([]byte) Out) {
	t0 := time.Now()
	out := solve(input)
	t1 := time.Now()
	fmt.Printf("%s: %v | io read %v | solve %v\n", name, out, read, t1.Sub(t0))
}

func Day[Out any](parts ...func(input []byte) Out) Runner {
	return func(day int, path string) {
		t0 := time.Now()
		input, err := os.ReadFile(path)
		if err != nil {
			log.Fatal(err)
		}
		read := time.Since(t0)
		for i, part := range parts {
			name := fmt.Sprintf("Day%d Pt%d", day, i+1)
			Run(name, read, input, part)
		}
	}
}
