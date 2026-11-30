package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var a1, a2, a3 int
	fmt.Fscan(reader, &a1, &a2, &a3)

	fmt.Println(a1 + a2 + a3)
}
