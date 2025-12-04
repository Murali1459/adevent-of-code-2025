package main

import "fmt"

type Point struct {
	x int
	y int
}

func AdjacentRolls(inputs []string, x, y int) []Point {
	acc := []Point{}
	ddx := []int{1, -1, 0}
	ddy := []int{1, -1, 0}

	for _, dx := range ddx {
		for _, dy := range ddy {
			if dx == 0 && dy == 0 {
				continue
			}
			if x+dx >= 0 && x+dx < len(inputs[0]) && y+dy >= 0 && y+dy < len(inputs) {
				if inputs[dy+y][dx+x] == '@' {
					acc = append(acc, Point{x: dx + x, y: dy + y})
				}
			}
		}
	}
	return acc
}

func solve41(inputs []string) {
	x := len(inputs[0])
	y := len(inputs)
	ans := 0

	for i := range y {
		for j := range x {
			if inputs[i][j] == '@' && len(AdjacentRolls(inputs, j, i)) < 4 {
				ans++
			}
		}
	}
	fmt.Println("Ans: ", ans)
}

func solve42(inputs []string) {
	x := len(inputs[0])
	y := len(inputs)
	ans := 0
	neigh_map := make(map[Point]int)
	stack := []Point{}

	for i := range y {
		for j := range x {
			if inputs[i][j] == '@' {
				cp := Point{x: j, y: i}
				nc := len(AdjacentRolls(inputs, j, i))
				neigh_map[cp] = nc
				if nc < 4 {
					stack = append(stack, cp)
				}
			}
		}
	}
	// NEED TO PROCESS STACK AND REMOVE ADJACENT
	for len(stack) > 0 {
		cp := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if neigh_map[cp] == -1 {
			continue
		}
		neigh_map[cp] = -1
		ans++
		adjPoints := AdjacentRolls(inputs, cp.x, cp.y)
		for _, np := range adjPoints {
			if neigh_map[np] <= 0 {
				continue
			}
			neigh_map[np]--
			if neigh_map[np] < 4 && neigh_map[np] != -1 {
				stack = append(stack, np)
			}
		}
	}
	fmt.Println("Ans: ", ans)
}
