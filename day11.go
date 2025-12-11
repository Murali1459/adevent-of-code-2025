package main

import (
	"fmt"
	"strconv"
	"strings"
)

func dfs(start, end string, m map[string][]string, vis map[string]int) int {
	if start == end {
		return 1
	}
	if _, ok := vis[start]; ok {
		return vis[start]
	}
	ans := 0
	for _, v := range m[start] {
		ans += dfs(v, end, m, vis)
	}
	vis[start] = ans
	return ans
}

func solve111(inputs []string) {
	m := make(map[string][]string)
	for _, v := range inputs {
		a := strings.Split(v, ": ")
		source := a[0]
		dest := strings.SplitSeq(a[1], " ")
		for v1 := range dest {
			m[source] = append(m[source], v1)
		}
	}
	ans := dfs("you", "out", m, make(map[string]int))
	fmt.Println(ans)
}

func dfs2(start, end string, m map[string][]string, vis map[string]int, count map[string]int) int {
	if start == end {
		if count["fft"] > 0 && count["dac"] > 0 {
			return 1
		}
		return 0
	}
	key := start + "-" + strconv.Itoa(count["fft"]) + "-" + strconv.Itoa(count["dac"])
	if _, ok := vis[key]; ok {
		return vis[key]
	}
	ans := 0
	for _, v := range m[start] {
		count[v]++
		ans += dfs2(v, end, m, vis, count)
		count[v]--
	}
	vis[key] = ans
	return ans
}

func solve112(inputs []string) {
	m := make(map[string][]string)
	for _, v := range inputs {
		a := strings.Split(v, ": ")
		source := a[0]
		dest := strings.SplitSeq(a[1], " ")
		for v1 := range dest {
			m[source] = append(m[source], v1)
		}
	}
	ans := dfs2("svr", "out", m, make(map[string]int), make(map[string]int))
	fmt.Println(ans)
}
