package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func bfs(graph map[int][]int, src int, dist []int) {
	q := []int{src}
	n := len(graph)
	seen := make([]bool, n)
	seen[src] = true

	for len(q) > 0 {
		u := q[0]
		q = q[1:]

		for _, v := range graph[u] {
			if !seen[v] {
				seen[v] = true
				dist[v] = dist[u] + 1
				q = append(q, v)
			}
		}
	}
}

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	graph := make(map[int][]int)
	nodeMap := make(map[int]int)
	i := 0

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "-")
		u, _ := strconv.Atoi(line[0])
		neighbors := strings.Split(line[1], ",")

		x, ok := nodeMap[u]
		if !ok {
			x = i
			nodeMap[u] = i
			i++
		}

		for _, vStr := range neighbors {
			v, _ := strconv.Atoi(vStr)
			y, ok := nodeMap[v]
			if !ok {
				y = i
				nodeMap[v] = i
				i++
			}
			graph[x] = append(graph[x], y)
			graph[y] = append(graph[y], x)
		}
	}

	n := len(graph)
	corners := []int{}

	for u := range n {
		if len(graph[u]) == 2 {
			corners = append(corners, u)
		}
	}

	fullDist := [][]int{}

	for k := range n {
		dist := make([]int, n)
		bfs(graph, k, dist)
		fullDist = append(fullDist, dist)
	}

	for u := range n {
		if fullDist[u][corners[0]] == fullDist[u][corners[1]] &&
			fullDist[u][corners[1]] == fullDist[u][corners[2]] &&
			fullDist[u][corners[2]] == fullDist[u][corners[3]] {
			for k, v := range nodeMap {
				if v == u {
					fmt.Println(k)
					break
				}
			}
		}
	}
}
