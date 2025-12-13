package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"uf/unionFind"
)

type point struct {
	x, y, z int
}

type distPair struct {
	i, j int
	d    int
}

func dist(p, q point) int {
	dx := p.x - q.x
	dy := p.y - q.y
	dz := p.z - q.z
	return dx*dx + dy*dy + dz*dz
}

func readInput() ([]point, []distPair) {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	points := []point{}
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ",")
		x, _ := strconv.Atoi(line[0])
		y, _ := strconv.Atoi(line[1])
		z, _ := strconv.Atoi(line[2])
		points = append(points, point{x, y, z})
	}

	n := len(points)
	queue := []distPair{}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			queue = append(queue, distPair{i, j, dist(points[i], points[j])})
		}
	}

	slices.SortFunc(queue, func(a, b distPair) int {
		return a.d - b.d
	})
	return points, queue
}

func part1() {
	points, queue := readInput()
	uf := unionFind.New(len(points))

	// rounds := 10
	rounds := 1000
	for range rounds {
		closest := queue[0]
		queue = queue[1:]
		uf.Union(closest.i, closest.j)
	}

	sizes := uf.Sizes()
	slices.SortFunc(sizes, func(a, b int) int {
		return b - a
	})

	fmt.Println(sizes[0] * sizes[1] * sizes[2])
}

func part2() {
	points, queue := readInput()
	uf := unionFind.New(len(points))
	lastI, lastJ := -1, -1
	for uf.Components() > 1 {
		closest := queue[0]
		queue = queue[1:]
		uf.Union(closest.i, closest.j)
		lastI = closest.i
		lastJ = closest.j
	}
	fmt.Println(points[lastI].x * points[lastJ].x)
}

func main() {
	part1()
	part2()
}
