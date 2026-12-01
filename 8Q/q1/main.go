package main

import (
	"fmt"
)

func main() {
	var s string
	fmt.Scan(&s)
	fmt.Println((s[0] - '0') * (s[2] - '0'))
}
