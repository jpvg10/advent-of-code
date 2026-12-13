package main

import (
	"bufio"
	"fmt"
	"os"
)

func getDist(curr, next int) int {
	if curr < next {
		return next - curr
	} else {
		return (6 - curr) + next
	}
}

func part1(program []int) {
	dist := 0
	curr := 0
	for _, next := range program {
		dist += getDist(curr, next)
		curr = next
	}
	fmt.Println(dist)
}

func part2(program []int) {
	counts := map[int]int{}
	for _, i := range program {
		count, ok := counts[i]
		if ok {
			counts[i] = count + 1
		} else {
			counts[i] = 1
		}
	}

	curr := 0
	dist := 0

	for len(counts) > 0 {
		maxDist := -1
		maxInstruction := -1

		for i := range 6 {
			_, ok := counts[i]
			if !ok {
				continue
			}

			d := getDist(curr, i)
			if d > maxDist {
				maxDist = d
				maxInstruction = i
			}
		}

		dist += maxDist
		curr = maxInstruction

		newCount := counts[maxInstruction] - 1
		if newCount == 0 {
			delete(counts, maxInstruction)
		} else {
			counts[maxInstruction] = newCount
		}
	}

	fmt.Println(dist)
}

func main() {
	// file, _ := os.Open("sample1.txt")
	// file, _ := os.Open("sample2.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	programString := scanner.Text()

	program := []int{}
	for _, c := range programString {
		switch c {
		case 'r':
			program = append(program, 0)
		case 'o':
			program = append(program, 1)
		case 'y':
			program = append(program, 2)
		case 'g':
			program = append(program, 3)
		case 'b':
			program = append(program, 4)
		case 'v':
			program = append(program, 5)
		}
	}

	part1(program)
	part2(program)
}
