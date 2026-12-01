package runner

import (
	"fmt"
	"time"
)

type Runner func(day int, path string)

func Run[In, Out any](name string, parse func() In, solve func(In) Out) {
	t0 := time.Now()
	in := parse()
	t1 := time.Now()
	out := solve(in)
	t2 := time.Now()
	fmt.Printf("%s: %v | io+parse %v | solve %v | total %v\n",
		name, out, t1.Sub(t0), t2.Sub(t1), t2.Sub(t0))
}

func Day[In, Out any](parse func(path string) In, parts ...func(In) Out) Runner {
	return func(day int, path string) {
		for i, part := range parts {
			name := fmt.Sprintf("Day%d Pt%d", day, i+1)
			Run(name, func() In { return parse(path) }, part)
		}
	}
}
