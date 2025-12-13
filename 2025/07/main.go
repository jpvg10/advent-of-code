package main

import (
	"bufio"
	"fmt"
	"os"
)

func part1() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	rays := map[int]bool{}
	splitters := []int{}
	splitCount := 0

	for scanner.Scan() {
		line := []rune(scanner.Text())
		empty := true

		for i, c := range line {
			if c == 'S' {
				rays[i] = true
			} else if c == '^' {
				splitters = append(splitters, i)
				empty = false
			}
		}

		if empty {
			continue
		}

		for r, active := range rays {
			if !active {
				continue
			}
			for _, s := range splitters {
				if r == s {
					splitCount++
					rays[s] = false
					rays[s-1] = true
					rays[s+1] = true
				}
			}
		}
		splitters = []int{}
	}

	fmt.Println(splitCount)
}

func part2() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	input := [][]rune{}

	for scanner.Scan() {
		line := []rune(scanner.Text())
		input = append(input, line)
	}

	m := len(input)
	n := len(input[0])
	grid := make([][]int, m)
	for i := range m {
		grid[i] = make([]int, n)
	}

	for i := range m {
		for j := range n {
			c := input[i][j]
			if i == 0 {
				if c == 'S' {
					grid[i][j] = 1
				}
				continue
			}
			if c == '^' {
				grid[i][j-1] += grid[i-1][j]
				grid[i][j+1] += grid[i-1][j]
			} else {
				grid[i][j] = grid[i][j] + grid[i-1][j]
			}
		}
	}

	paths := 0
	for j := range n {
		paths += grid[m-1][j]
	}

	fmt.Println(paths)
}

func main() {
	part1()
	part2()
}
