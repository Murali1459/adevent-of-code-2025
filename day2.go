package main

import (
	"fmt"
	"strconv"
	"strings"
)

func IsInvalidId(s string) bool {
	if len(s)%2 == 1 {
		return false
	}
	half := len(s) / 2
	return s[:half] == s[half:]
}

func IsInvalidId2(s string) bool {
	cs := []byte{}
	for i := range s {
		if i >= len(s)/2 {
			return false
		}
		cs = append(cs, s[i])
		if len(s)%len(cs) != 0 {
			continue
		}
		mulFactor := len(s) / len(cs)
		fs := strings.Repeat(string(cs), mulFactor)
		if s == fs {
			return true
		}
	}
	return false
}

func solve21(inputs []string) {
	ans := 0
	input := strings.SplitSeq(inputs[0], ",")
	for v := range input {
		spli := strings.Split(v, "-")
		left, _ := strconv.Atoi(spli[0])
		right, _ := strconv.Atoi(spli[1])
		for j := left; j <= right; j++ {
			if IsInvalidId(strconv.Itoa(j)) {
				ans += j
			}
		}
	}
	fmt.Println("Ans: ", ans)
}

func solve22(inputs []string) {
	ans := 0
	input := strings.SplitSeq(inputs[0], ",")
	for v := range input {
		spli := strings.Split(v, "-")
		left, _ := strconv.Atoi(spli[0])
		right, _ := strconv.Atoi(spli[1])
		for j := left; j <= right; j++ {
			if IsInvalidId2(strconv.Itoa(j)) {
				// fmt.Println("Found at: ", j)
				ans += j
			}
		}
	}
	fmt.Println("Ans: ", ans)
}
