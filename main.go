package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: jitter <次数> [base毫秒] [factor] [cap毫秒]")
		os.Exit(2)
	}
	n := atoi(os.Args[1])
	base := 100 * time.Millisecond
	factor := 2.0
	capd := 10 * time.Second
	if len(os.Args) > 2 {
		base = time.Duration(atoi(os.Args[2])) * time.Millisecond
	}
	if len(os.Args) > 3 {
		fmt.Sscanf(os.Args[3], "%f", &factor)
	}
	if len(os.Args) > 4 {
		capd = time.Duration(atoi(os.Args[4])) * time.Millisecond
	}
	b := New(base, factor, capd)
	for i := 0; i < n; i++ {
		fmt.Println(b.Next())
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
