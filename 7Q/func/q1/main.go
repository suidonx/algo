package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var t int
	fmt.Fscan(reader, &t)

	for range t {
		var n int
		fmt.Fscan(reader, &n)

		a := make([]int, n)
		for i := range n {
			fmt.Fscan(reader, &a[i])
		}
		fmt.Println(solver(a))
	}

}

func solver(x []int) int {
	ans := 0
	for _, num := range x {
		if num%2 == 0 {
			continue
		}
		ans++
	}
	return ans
}
