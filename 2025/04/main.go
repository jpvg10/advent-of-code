package main

import (
	"bufio"
	"fmt"
	"os"
)

func readInput() [][]rune {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lines := [][]rune{}
	for scanner.Scan() {
		line := []rune(scanner.Text())
		lines = append(lines, []rune(line))
	}
	return lines
}

func part1() {
	grid := readInput()
	m := len(grid)
	n := len(grid[0])
	isAccessible := 0

	for i := range m {
		for j := range n {
			if grid[i][j] != '@' {
				continue
			}

			adjacent := 0
			for a := i - 1; a <= i+1; a++ {
				if a < 0 || a >= m {
					continue
				}
				for b := j - 1; b <= j+1; b++ {
					if b < 0 || b >= n || (a == i && b == j) {
						continue
					}
					if grid[a][b] == '@' {
						adjacent++
					}
				}
			}
			if adjacent < 4 {
				isAccessible++
			}
		}
	}

	fmt.Println(isAccessible)
}

func part2() {
	grid := readInput()
	m := len(grid)
	n := len(grid[0])
	neighbors := make([][]int, m)
	for i := range m {
		neighbors[i] = make([]int, n)
	}

	for i := range m {
		for j := range n {
			if grid[i][j] != '@' {
				continue
			}

			adjacent := 0
			for a := i - 1; a <= i+1; a++ {
				if a < 0 || a >= m {
					continue
				}
				for b := j - 1; b <= j+1; b++ {
					if b < 0 || b >= n || (a == i && b == j) {
						continue
					}
					if grid[a][b] == '@' {
						adjacent++
					}
				}
			}
			neighbors[i][j] = adjacent
		}
	}

	removed := 0
	canRemove := true
	for canRemove {
		canRemove = false

		for i := range m {
			for j := range n {
				if grid[i][j] != '@' {
					continue
				}

				if neighbors[i][j] >= 0 && neighbors[i][j] < 4 {
					canRemove = true
					removed++
					neighbors[i][j] = -1
					for a := i - 1; a <= i+1; a++ {
						if a < 0 || a >= m {
							continue
						}
						for b := j - 1; b <= j+1; b++ {
							if b < 0 || b >= n || (a == i && b == j) {
								continue
							}
							neighbors[a][b]--
						}
					}
				}
			}
		}
	}

	fmt.Println(removed)
}

func main() {
	part1()
	part2()
}
