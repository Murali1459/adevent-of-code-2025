package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func getArea(p1, p2 Point) int {
	xDist := abs(p1.x-p2.x) + 1
	yDist := abs(p1.y-p2.y) + 1
	return xDist * yDist
}

func solve91(inputs []string) {
	points := []Point{}
	for _, v := range inputs {
		fs := strings.Split(v, ",")
		l, _ := strconv.Atoi(fs[0])
		r, _ := strconv.Atoi(fs[1])
		points = append(points, Point{x: l, y: r})
	}
	ans := 0
	for i, v := range points {
		for j := i + 1; j < len(points); j++ {
			ans = max(ans, getArea(v, points[j]))
		}
	}
	fmt.Println("Ans: ", ans)
}

func fillHorizantal(s [][]rune, xi, yi int) {
	for y := range yi {
		f := []int{}
		// go horizantally
		for x := range xi {
			if s[y][x] == '#' {
				f = append(f, x)
			}
		}
		if len(f) <= 1 {
			continue
		}
		for i := f[0] + 1; i <= f[len(f)-1]-1; i++ {
			s[y][i] = '@'
		}
	}
}

func fillRemaining(s [][]rune, xi, yi int) {
	for y := range yi {
		f := []int{}
		// go horizantally
		for x := range xi {
			if s[y][x] == '#' || s[y][x] == '@' {
				f = append(f, x)
			}
		}
		if len(f) <= 1 {
			continue
		}
		for i := f[0] + 1; i <= f[len(f)-1]-1; i++ {
			s[y][i] = '@'
		}
	}
}

func fillVertical(s [][]rune, xi, yi int) {
	for x := range xi {
		f := []int{}
		for y := range yi {
			if s[y][x] == '#' {
				f = append(f, y)
			}
		}
		if len(f) <= 1 {
			continue
		}
		for i := f[0] + 1; i <= f[len(f)-1]-1; i++ {
			s[i][x] = '@'
		}
	}
}

func IsValidSquare(s [][]rune, p1, p2 Point) bool {
	for y := min(p1.y, p2.y); y <= max(p1.y, p2.y); y++ {
		for x := min(p1.x, p2.x); x <= max(p1.x, p2.x); x++ {
			if s[y][x] == '.' {
				return false
			}
		}

	}
	return true
}

func solve92(inputs []string) {
	points := []Point{}
	maxY := 0
	maxX := 0
	minX := math.MaxInt
	minY := math.MaxInt
	pointsMap := make(map[Point]bool)
	for _, v := range inputs {
		fs := strings.Split(v, ",")
		l, _ := strconv.Atoi(fs[0])
		r, _ := strconv.Atoi(fs[1])
		maxX = max(maxX, l)
		maxY = max(maxY, r)
		minX = min(minX, l)
		minY = min(minY, r)
		pointsMap[Point{x: l, y: r}] = true
		points = append(points, Point{x: l, y: r})
	}
	maxX += 2
	maxY += 2
	fmt.Println(minX, maxX)
	fmt.Println(minY, maxY)
	ans := 0
	grid := [][]rune{}
	for y := range maxY {
		s := []rune{}
		for x := range maxX {
			if pointsMap[Point{x: x, y: y}] {
				s = append(s, '#')
			} else {
				s = append(s, '.')
			}
		}
		grid = append(grid, s)
	}
	fillHorizantal(grid, maxX, maxY)
	fillVertical(grid, maxX, maxY)
	fillRemaining(grid, maxX, maxY)
	fmt.Println("oooo")
	for i, v := range points {
		for j := i + 1; j < len(points); j++ {
			fmt.Printf("Checking: %d,%d \r ", i, j)
			if IsValidSquare(grid, v, points[j]) {
				ans = max(ans, getArea(v, points[j]))
			}
		}
	}
	// for _, v := range grid {
	// 	for _, x := range v {
	// 		fmt.Printf("%s ", string(x))
	// 	}
	// 	fmt.Println()
	// }
	fmt.Println("Ans: ", ans)
}
