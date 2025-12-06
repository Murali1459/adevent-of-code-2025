package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Range struct {
	l int
	r int
}

func solve51(inputs []string) {
	ind := 0
	ans := 0
	for i, v := range inputs {
		if len(v) == 0 {
			ind = i
			break
		}
	}
	ranges := inputs[:ind]
	queries := inputs[ind+1:]
	rangee := []Range{}
	for _, v := range ranges {
		ls := strings.Split(v, "-")[0]
		rs := strings.Split(v, "-")[1]
		l, _ := strconv.Atoi(ls)
		r, _ := strconv.Atoi(rs)
		rangee = append(rangee, Range{l: l, r: r})
	}

	for _, v := range queries {
		vint, _ := strconv.Atoi(v)
		if InRange(rangee, vint) {
			ans++
		}
	}
	fmt.Println("Ans: ", ans)
}

func InRange(rangee []Range, t int) bool {
	for _, v := range rangee {
		if v.l <= t && t <= v.r {
			return true
		}
	}
	return false
}

func IsOverlapping(v1, v2 Range) bool {
	if v1.l <= v2.l && v2.l <= v1.r {
		return true
	}
	if v2.l <= v1.l && v1.l <= v2.r {
		return true
	}
	return false
}

func solve52(inputs []string) {
	ind := 0
	ans := 0
	for i, v := range inputs {
		if len(v) == 0 {
			ind = i
			break
		}
	}
	ranges := inputs[:ind]
	rangee := []Range{}
	ma := 0
	for _, v := range ranges {
		ls := strings.Split(v, "-")[0]
		rs := strings.Split(v, "-")[1]
		l, _ := strconv.Atoi(ls)
		r, _ := strconv.Atoi(rs)
		rangee = append(rangee, Range{l: l, r: r})
		ma = max(ma, r)
	}
	sort.Slice(rangee, func(i, j int) bool {
		if rangee[i].l == rangee[j].l {
			return rangee[i].r <= rangee[j].r
		}
		return rangee[i].l < rangee[j].l
	})
	finalRanges := []Range{}
	curRange := rangee[0]
	for i := 1; i < len(rangee); i++ {
		cur := rangee[i]
		if IsOverlapping(curRange, cur) {
			curRange.l = min(curRange.l, cur.l)
			curRange.r = max(curRange.r, cur.r)
		} else {
			finalRanges = append(finalRanges, curRange)
			curRange = cur
		}
	}
	finalRanges = append(finalRanges, curRange)

	for _, v := range finalRanges {
		ans += (v.r - v.l + 1)
	}

	fmt.Println("Ans: ", ans)
}
