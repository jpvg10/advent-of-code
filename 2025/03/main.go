package main

import (
	"bufio"
	"fmt"
	"os"
)

func readInput() [][]int {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	banks := [][]int{}

	for scanner.Scan() {
		line := []rune(scanner.Text())
		batteries := make([]int, len(line))
		for i, b := range line {
			batteries[i] = int(b - '0')
		}
		banks = append(banks, batteries)
	}

	return banks
}

func solve(n int) {
	banks := readInput()
	sum := 0

	for _, bank := range banks {
		start := 0
		end := len(bank) - n
		added := 0
		solution := 0

		for added < n {
			maxIndex := -1
			max := -1
			for i := start; i <= end; i++ {
				if bank[i] > max {
					max = bank[i]
					maxIndex = i
				}
			}

			solution = solution*10 + max
			start = maxIndex + 1
			end++
			added++
		}

		sum += solution
	}

	fmt.Println(sum)
}

func part1() {
	solve(2)
}

func part2() {
	solve(12)
}

func main() {
	part1()
	part2()
}
