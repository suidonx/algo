package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var n, k int
	reader := bufio.NewReader(os.Stdin)
	fmt.Fscan(reader, &n, &k)

	a := make([]int, n)
	for i := range n {
		fmt.Fscan(reader, &a[i])
	}

	ans := 0
	for i := range n - 1 {
		if min(a[i], a[i+1]) < k && k < max(a[i], a[i+1]) {
			ans++
		}
	}

	for i := range n {
		if a[i] == k {
			ans++
		}
	}
	fmt.Println(ans)
}
