package main

import (
	"bufio"
	"fmt"
	"os"
)

// Q回クエリ

// 1回のクエリで名前sを名乗る
// sの口座が存在→ID
// sの口座がない->名前sの口座を作って、idを出力

// 名前sの口座がキー、idがvalueのmapを作る
// O(1)

func main() {
	var Q int
	reader := bufio.NewReader(os.Stdin)
	fmt.Fscan(reader, &Q)

	bankAccounts := make(map[string]int)
	id := 1
	for range Q {
		var s string
		fmt.Fscan(reader, &s)

		value, ok := bankAccounts[s]
		if !ok {
			bankAccounts[s] = id
			fmt.Println(id)
			id++
			continue
		}
		fmt.Println(value)
	}
}
