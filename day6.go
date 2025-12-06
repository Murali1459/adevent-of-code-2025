package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func GetSum(curOp string, i int, values [][]string) int {
	curRes := 1
	if curOp == "+" {
		curRes = 0
	}
	for _, v := range values {
		val, _ := strconv.Atoi(v[i])
		if curOp == "+" {
			curRes += val
		} else {
			curRes *= val
		}
	}
	return curRes
}

func CleanSplits(splits [][]string) [][]string {
	newa := [][]string{}
	for _, v := range splits {
		a := []string{}
		for _, v1 := range v {
			if len(v1) == 0 || v1 == " " {
				continue
			}
			a = append(a, v1)
		}
		newa = append(newa, a)
	}
	return newa
}

func solve61(input []string) {
	slices.Reverse(input)
	splits := [][]string{}
	for _, v := range input {
		splits = append(splits, strings.Split(v, " "))
	}
	splits = CleanSplits(splits)
	ops := splits[0]
	fmt.Println("ops: ", ops)
	ans := 0
	for i := range ops {
		val := GetSum(ops[i], i, splits[1:])
		ans += val
	}
	fmt.Println("Ans: ", ans)
}

func solve62(input []string) {
	splits := input
	ans := 0
	vals := []string{}
	for j := range len(splits[0]) {
		s := ""
		for i := range len(splits) {
			cur := splits[i][j]
			if cur == ' ' {
				continue
			}
			s += string(cur)
		}
		vals = append(vals, s)
	}
	curAns := 0
	curOp := '+'
	for _, v := range vals {
		if len(v) == 0 {
			continue
		}
		if v[len(v)-1] == '*' {
			ans += curAns
			val, _ := strconv.Atoi(v[:len(v)-1])
			curAns = val
			curOp = '*'
			continue
		}
		if v[len(v)-1] == '+' {
			ans += curAns
			val, _ := strconv.Atoi(v[:len(v)-1])
			curAns = val
			curOp = '+'
			continue
		}
		val, _ := strconv.Atoi(v)
		if curOp == '+' {
			curAns += val
		} else {
			curAns *= val
		}
	}
	ans += curAns
	fmt.Println("Ans: ", ans)
}
