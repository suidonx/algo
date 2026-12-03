package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	var x int
	fmt.Fscan(reader, &x)

	fmt.Println(x % 21)
}
