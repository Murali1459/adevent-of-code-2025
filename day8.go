package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Point3 struct {
	x int
	y int
	z int
}

func (p Point3) distSq(q Point3) int {
	dx := p.x - q.x
	dy := p.y - q.y
	dz := p.z - q.z
	return dx*dx + dy*dy + dz*dz
}

type Dist struct {
	i    int
	j    int
	dist int
}

type UnionFind struct {
	par  []int
	size []int
}

func (u *UnionFind) countComponents() int {
	m := make(map[int]int)
	for _, v := range u.par {
		m[v]++
	}
	return len(m)
}

func NewUnionFind(n int) UnionFind {
	p := make([]int, n)
	s := make([]int, n)
	for i := range n {
		p[i] = i
		s[i] = 1
	}
	return UnionFind{par: p, size: s}
}

func (u *UnionFind) find(i int) int {
	if u.par[i] != i {
		u.par[i] = u.find(u.par[i])
	}
	return u.par[i]
}

func (u *UnionFind) union(i, j int) bool {
	ri := u.find(i)
	rj := u.find(j)
	if ri == rj {
		return false
	}
	if u.size[ri] < u.size[rj] {
		u.par[ri] = rj
		u.size[rj] += u.size[ri]
	} else {
		u.par[rj] = ri
		u.size[ri] += u.size[rj]
	}
	return true
}

func solve81(inputs []string) {
	points := make([]Point3, 0, len(inputs))
	for _, v := range inputs {
		parts := strings.Split(strings.TrimSpace(v), ",")
		if len(parts) != 3 {
			continue
		}
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		z, _ := strconv.Atoi(parts[2])
		points = append(points, Point3{x: x, y: y, z: z})
	}

	// build all pairwise distances (squared)
	dists := []Dist{}
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			d := points[i].distSq(points[j])
			dists = append(dists, Dist{i: i, j: j, dist: d})
		}
	}
	sort.Slice(dists, func(a, b int) bool { return dists[a].dist < dists[b].dist })
	fmt.Println(dists)

	uf := NewUnionFind(len(points))

	attempts := 1000

	for k := range attempts {
		e := dists[k]
		uf.union(e.i, e.j)
	}

	comp := make(map[int]int)
	for i := range len(points) {
		root := uf.find(i)
		comp[root]++
	}
	sizes := make([]int, 0, len(comp))
	for _, s := range comp {
		sizes = append(sizes, s)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	ans := 1
	for i := 0; i < 3 && i < len(sizes); i++ {
		ans *= sizes[i]
	}
	fmt.Println("Ans: ", ans)
}

func solve82(inputs []string) {
	// parse points
	points := make([]Point3, 0, len(inputs))
	for _, s := range inputs {
		p := strings.Split(s, ",")
		x, _ := strconv.Atoi(p[0])
		y, _ := strconv.Atoi(p[1])
		z, _ := strconv.Atoi(p[2])
		points = append(points, Point3{x, y, z})
	}
	n := len(points)
	edges := make([]Dist, 0, n*n/2)

	// build edge list
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			edges = append(edges, Dist{i, j, points[i].distSq(points[j])})
		}
	}

	// sort by distance
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].dist < edges[j].dist
	})

	uf := NewUnionFind(n)
	merges := 0
	var last Dist

	// Kruskal MST — find LAST merging edge
	for _, e := range edges {
		if uf.union(e.i, e.j) {
			merges++
			if merges == n-1 {
				last = e
				break
			}
		}
	}

	// answer
	ans := points[last.i].x * points[last.j].x
	fmt.Println(ans)
}
