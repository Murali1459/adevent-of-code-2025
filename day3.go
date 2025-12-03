package main

import (
	"fmt"
	"strconv"
)

func getFirstMax(s string) (idx int, val int) {
	m := rune(0)
	for i, v := range s {
		mm := rune(v) - '0'
		if mm > m {
			m = mm
			idx = i
		}
	}
	return idx, int(m)
}

func getStackJoltage(s string) int {
	m := ""
	c := 0
	maxRemoval := len(s) - 12
	for _, v := range s {
		if len(m) == 0 {
			m += string(v)
			continue
		}
		for c < maxRemoval && len(m) >= 1 {
			last := int(m[len(m)-1] - '0')
			if last < int(v-'0') {
				m = m[:len(m)-1]
				c++
			} else {
				break
			}
		}
		m += string(v)
	}
	val, _ := strconv.Atoi(m[:12])
	return val
}

func solve31(input []string) {
	ans := 0
	for _, v := range input {
		fidx, fmax := getFirstMax(v[:len(v)-1])
		_, smax := getFirstMax(v[fidx+1:])
		ans += (fmax*10 + smax)
	}
	fmt.Println("Ans: ", ans)
}

func solve32(input []string) {
	ans := 0
	for _, v := range input {
		ans += getStackJoltage(v)
	}
	fmt.Println("Ans: ", ans)
}
