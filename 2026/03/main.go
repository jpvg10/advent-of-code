package main

import (
	"bufio"
	"fmt"
	"os"
)

func part1(grid [][]rune) {
	m := len(grid)
	n := len(grid[0])
	totalSquares := 0

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '.' {
				continue
			}

			maxLen := min(m-i-1, n-j-1)

			for k := 1; k <= maxLen; k++ {
				if grid[i][j+k] == '#' && grid[i+k][j] == '#' && grid[i+k][j+k] == '#' {
					totalSquares++
				}
			}
		}
	}

	fmt.Println(totalSquares)
}

func main() {
	// file, _ := os.Open("sample1.txt")
	// file, _ := os.Open("sample2.txt")
	// file, _ := os.Open("sample3.txt")
	// file, _ := os.Open("sample4.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	var grid [][]rune
	for scanner.Scan() {
		line := []rune(scanner.Text())
		grid = append(grid, []rune(line))
	}

	part1(grid)
}
