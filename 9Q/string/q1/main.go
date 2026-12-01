package main

import "fmt"

func main() {
	var a, b int
	var op string
	fmt.Scan(&a, &op, &b)

	var ans int

	if op == "+" {
		ans = a + b
	} else {
		ans = a - b
	}
	fmt.Println(ans)
}
