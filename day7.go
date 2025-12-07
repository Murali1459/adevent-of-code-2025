package main

import (
	"fmt"
	"strings"
)

func solve71(inputs []string) {
	ans := 0
	prev := strings.Split(inputs[0], "")
	cur := strings.Split(inputs[1], "")
	for i := 1; i < len(inputs); i++ {
		for j := range len(cur) {
			if prev[j] == "S" {
				cur[j] = "|"
				continue
			}
			if prev[j] == "|" && cur[j] == "^" {
				// left
				if j-1 >= 0 {
					cur[j-1] = "|"
				}
				//right
				if j+1 < len(cur) {
					cur[j+1] = "|"
				}
				ans++
				continue
			}
			if prev[j] == "|" {
				cur[j] = "|"
			}
		}
		prev = cur
		cur = strings.Split(inputs[i], "")
	}
	fmt.Println("Ans: ", ans)
}

func WalkDown(inputs []string, sp Point, memo map[Point]int) int {
	if sp.x < 0 || sp.x >= len(inputs[0]) || sp.y >= len(inputs) || inputs[sp.y][sp.x] != '|' {
		return 0
	}
	if val, ok := memo[sp]; ok {
		return val
	}
	if sp.y == len(inputs)-1 {
		return 1
	}
	leftPoint := Point{x: sp.x - 1, y: sp.y + 1}
	rightPoint := Point{x: sp.x + 1, y: sp.y + 1}
	straightPoint := Point{x: sp.x, y: sp.y + 1}
	below := inputs[sp.y+1][sp.x]
	res := 0
	if below == '^' {
		res = WalkDown(inputs, leftPoint, memo) + WalkDown(inputs, rightPoint, memo)
	} else {
		res = WalkDown(inputs, straightPoint, memo)
	}
	memo[sp] = res
	return memo[sp]
}

func solve72(inputs []string) {
	p := Point{}
	for i := 1; i < len(inputs); i++ {
		prev := strings.Split(inputs[i-1], "")
		cur := strings.Split(inputs[i], "")
		for j := range len(cur) {
			if prev[j] == "S" {
				p = Point{x: j, y: i}
				cur[j] = "|"
				continue
			}
			if prev[j] == "|" && cur[j] == "^" {
				// left
				if j-1 >= 0 {
					cur[j-1] = "|"
				}
				//right
				if j+1 < len(cur) {
					cur[j+1] = "|"
				}
				continue
			}
			if prev[j] == "|" {
				cur[j] = "|"
			}
		}
		inputs[i] = strings.Join(cur, "")
		prev = cur
		cur = strings.Split(inputs[i], "")
	}
	memo := make(map[Point]int)
	fmt.Println("WalkDown: ", WalkDown(inputs, p, memo))
}
