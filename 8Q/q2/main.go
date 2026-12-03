package main

import (
	"fmt"
	"strings"
)

func main() {
	var n int
	fmt.Scan(&n)
	fmt.Println("L" + strings.Repeat("o", n) + "n" + "g")
}
