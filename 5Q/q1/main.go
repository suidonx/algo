package main

import "fmt"

func main() {
	var n, y int
	fmt.Scan(&n, &y)

	for i := range int(2e3 + 1) {
		for j := range int(2e3 + 1) {
			k := n - i - j
			if k < 0 {
				continue
			}
			total := 10000*i + 5000*j + 1000*k
			if total == y {
				fmt.Println(i, j, k)
				return
			}
		}
	}
	fmt.Println(-1, -1, -1)
}
