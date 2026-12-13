package main

import (
	"bufio"
	"fmt"
	"os"
)

func bfs(graph [][]int, src int, dist []int) {
	q := []int{src}
	n := len(graph)
	seen := make([]bool, n)
	seen[src] = true
	dist[src] = 0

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

func solve(matrix [][]rune) int {
	m := len(matrix)
	n := len(matrix[0])

	g := make([][]int, m*n)
	robots := []int{}
	shelters := []int{}
	totalDistance := 0

	for i := range m {
		for j := range n {
			u := i*n + j

			if matrix[i][j] != '#' {
				if matrix[i][j] == '@' {
					robots = append(robots, u)
				} else if matrix[i][j] == 'S' {
					shelters = append(shelters, u)
				}

				if i < m-1 && matrix[i+1][j] != '#' {
					v := (i+1)*n + j
					g[u] = append(g[u], v)
					g[v] = append(g[v], u)
				}
				if j < n-1 && matrix[i][j+1] != '#' {
					v := i*n + j + 1
					g[u] = append(g[u], v)
					g[v] = append(g[v], u)
				}
			}
		}
	}

	for _, r := range robots {
		dist := make([]int, m*n)
		for i := range dist {
			dist[i] = -1
		}
		bfs(g, r, dist)

		for _, s := range shelters {
			if dist[s] != -1 {
				totalDistance += dist[s]
			}
		}
	}

	return totalDistance
}

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	matrix := [][]rune{}
	ans := 1

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			ans = ans * solve(matrix)
			matrix = [][]rune{}
			continue
		}
		matrix = append(matrix, []rune(line))
	}

	ans = ans * solve(matrix)
	fmt.Println(ans)
}
