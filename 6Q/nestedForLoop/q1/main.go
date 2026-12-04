package main

import (
	"fmt"
	"strings"
)

func main() {
	var s string
	fmt.Scan(&s)

	for i := range 26 {
		compareAscii := string('a' + rune(i))
		if !strings.Contains(s, compareAscii) {
			fmt.Println(compareAscii)
			return
		}
	}
}
