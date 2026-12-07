package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var n, m int
	reader := bufio.NewReader(os.Stdin)
	fmt.Fscan(reader, &n, &m)

	s := make([]string, n)
	for i := range n {
		fmt.Fscan(reader, &s[i])
	}

	t := make([]string, m)
	for i := range m {
		fmt.Fscan(reader, &t[i])
	}

	// 投票用紙に書いてあるTjと1文字違いかを調べるために
	// Siを全探索、これを候補者N人分やる

	ans := make([]int, n)

	for j := range m {
		cnt := 0
		candidateId := -1
		isSame := false
		for i := range n {
			if t[j] == s[i] {
				ans[i]++
				isSame = true
			} else if oneDiffString(t[j], s[i]) {
				cnt++
				candidateId = i
			}
		}
		if cnt == 1 && !isSame {
			ans[candidateId]++
		}
	}

	for i := range n {
		fmt.Println(ans[i])
	}

}

// 1文字違いが調べる solver
func oneDiffString(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	cnt := 0
	for i := range len(s) {
		if s[i] != t[i] {
			cnt++
		}
	}
	return cnt == 1
}
