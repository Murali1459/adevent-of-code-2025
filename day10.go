package main

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

func switchLights(light string, switchh []int) string {
	l := []rune(light)
	for _, sw := range switchh {
		l[sw] = '.' ^ '#' ^ l[sw]
	}
	return string(l)
}

func findShortestDist(start, target string, switches [][]int, ind int, vis map[string]int) int {
	ans := strconv.IntSize
	if start == target {
		// fmt.Println("FOUND:::")
		return 0
	}
	// fmt.Println("start: ", start)
	if ind >= len(switches) {
		return strconv.IntSize
	}
	key := start + strconv.Itoa(ind)
	if vis[key] > 0 {
		return vis[key]
	}
	for _, swi := range switches[ind:] {
		newStart := switchLights(start, swi)
		// fmt.Println("Found new start: ", newStart, "using: ", swi)
		used := findShortestDist(newStart, target, switches, ind+1, vis)
		ans = min(ans, used+1)
	}
	used := findShortestDist(start, target, switches, ind+1, vis)
	ans = min(ans, used)
	vis[key] = ans
	return ans
}

func HashAInt(a []int) string {
	s := ""
	for _, v := range a {
		s += fmt.Sprint(v)
	}
	return s
}

func solve101(inputs []string) {
	lights := []string{}
	switches := make(map[int][][]int)
	for i, v := range inputs {
		spl := strings.Split(v, " ")
		light := spl[0][1 : len(spl[0])-1]
		lights = append(lights, light)
		for _, v1 := range spl[1 : len(spl)-1] {
			v1 = v1[1 : len(v1)-1]
			num := []int{}
			for v := range strings.SplitSeq(v1, ",") {
				n, _ := strconv.Atoi(v)
				num = append(num, n)
			}
			switches[i] = append(switches[i], num)
		}
	}
	ans := 0
	// fmt.Println(switchLights("...", []int{0, 0}))
	for i, v := range lights {
		start := strings.Repeat(".", len(v))
		a := findShortestDist(start, v, switches[i], 0, make(map[string]int))
		ans += a
	}
	fmt.Println("Ans: ", ans)
}

func convertAtoI(a []string) []int {
	b := []int{}
	for _, v := range a {
		c, _ := strconv.Atoi(v)
		b = append(b, c)
	}
	return b
}
func Increment(start string, add []int) string {
	s := convertAtoI(strings.Split(start, ","))
	res := make([]int, len(s))
	copy(res, s)
	for _, v := range add {
		res[v]++
	}
	ret := ""
	for _, v := range res {
		ret += strconv.Itoa(v) + ","
	}
	ret = ret[:len(ret)-1]
	return ret
}

func findShortestDist2(start, target string, switches [][]int, ind int, vis map[string]int) int {
	const INF = math.MaxInt
	ans := INF
	if ind >= len(switches) {
		return INF
	}
	if reflect.DeepEqual(start, target) {
		// fmt.Println("FOOUND!!!")
		return 0
	}
	notUsed := findShortestDist2(start, target, switches, ind+1, vis)
	ans = min(ans, notUsed)
	key := start + "-" + strconv.Itoa(ind)
	if vis[key] > 0 {
		return vis[key]
	}
	// fmt.Println("start ", start)
	newStart := Increment(start, switches[ind])
	isValid := true
	targets := convertAtoI(strings.Split(target, ","))
	for ii, v := range convertAtoI(strings.Split(newStart, ",")) {
		if v > targets[ii] {
			isValid = false
		}
	}
	if isValid {
		used := findShortestDist2(newStart, target, switches, ind, vis)
		if used != INF {
			ans = min(ans, used+1)
		}
	}
	vis[key] = ans
	return ans
}

// x5 + x6 = 3
// x2 + x6 = 5
// x3 + x4 + x5 = 4
// x1 + x2 + x4 = 7

func solve102(inputs []string) {
	lights := []string{}
	switches := make(map[int][][]int)
	target := [][]int{}
	for i, v := range inputs {
		spl := strings.Split(v, " ")
		light := spl[0][1 : len(spl[0])-1]
		lights = append(lights, light)
		for _, v1 := range spl[1 : len(spl)-1] {
			v1 = v1[1 : len(v1)-1]
			num := []int{}
			for v := range strings.SplitSeq(v1, ",") {
				n, _ := strconv.Atoi(v)
				num = append(num, n)
			}
			switches[i] = append(switches[i], num)
		}
		lastN := len(spl) - 1
		tar := spl[lastN][1 : len(spl[lastN])-1]
		vl := strings.Split(tar, ",")
		t := []int{}
		for _, v1 := range vl {
			n, _ := strconv.Atoi(v1)
			t = append(t, n)
		}
		target = append(target, t)
	}
	ans := 0
	// fmt.Println(switchLights("...", []int{0, 0}))
	for i, v := range lights {
		fmt.Printf("Processing: %d\r", i)
		start := []string{}
		tartget := []string{}
		for j := range len(v) {
			start = append(start, "0")
			tartget = append(tartget, strconv.Itoa(target[i][j]))
		}
		starts := strings.Join(start, ",")
		targets := strings.Join(tartget, ",")
		// fmt.Println("start: ", start)
		// fmt.Println("tartget: ", tt)
		// fmt.Println("switches: ", switches)
		a := findShortestDist2(starts, targets, switches[i], 0, make(map[string]int))
		ans += a
	}
	fmt.Println("Ans: ", ans)
}
