package main

import (
	"fmt"
	"time"
)

func fibIterative(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}

	prev2, prev1 := 0, 1
	current := 0

	for i := 2; i <= n; i++ {
		current = prev1 + prev2
		prev2 = prev1
		prev1 = current
	}
	return current
}

func fibRecursive(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}

	return fibRecursive(n-1) + fibRecursive(n-2)
}

func main() {
	inputs := []int{5, 10, 15, 20, 25, 30, 35, 38}
	fmt.Printf("%-5s | %-12s | %-15s | %-15s\n", "N", "Nilai F(n)", "Iteratif (ms)", "Rekursif (ms)")
	fmt.Println("---------------------------------------------------------------")

	for _, n := range inputs {
		startIter := time.Now()
		var resIter int
		for r := 0; r < 1000; r++ {
			resIter = fibIterative(n)
		}
		durIter := float64(time.Since(startIter).Nanoseconds()) / 1e6 / 1000.0

		startRec := time.Now()
		_ = fibRecursive(n)
		durRec := float64(time.Since(startRec).Nanoseconds()) / 1e6

		fmt.Printf("%-5d | %-12d | %-15.4f | %-15.4f\n", n, resIter, durIter, durRec)
	}
}