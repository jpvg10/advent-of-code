package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func part1() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	nums := [][]int{}
	ops := []string{}
	for scanner.Scan() {
		line := strings.Fields(scanner.Text())
		current := []int{}
		for _, l := range line {
			n, err := strconv.Atoi(l)
			if err != nil {
				ops = line
				break
			}
			current = append(current, n)
		}
		if len(current) > 0 {
			nums = append(nums, current)
		}
	}

	m := len(nums)
	n := len(nums[0])
	total := 0
	for j := range n {
		op := ops[j]
		result := 0
		if op == "*" {
			result = 1
		}
		for i := range m {
			num := nums[i][j]
			if op == "+" {
				result = result + num
			} else {
				result = result * num
			}
		}
		total += result
	}
	fmt.Println(total)
}

func part2() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	chars := [][]rune{}
	for scanner.Scan() {
		chars = append(chars, []rune(scanner.Text()))
	}

	m := len(chars)
	n := len(chars[0])
	var op rune
	nums := []int{}
	total := 0

	for j := range n {
		current := []rune{}
		for i := range m {
			if chars[i][j] == '+' || chars[i][j] == '*' {
				op = chars[i][j]
			} else if chars[i][j] != ' ' {
				current = append(current, chars[i][j])
			}
		}
		if len(current) > 0 {
			x, _ := strconv.Atoi(string(current))
			nums = append(nums, x)
		}
		if len(current) == 0 || j == n-1 {
			result := 0
			if op == '*' {
				result = 1
			}
			for _, x := range nums {
				if op == '+' {
					result = result + x
				} else {
					result = result * x
				}
			}
			total += result
			nums = []int{}
		}
	}

	fmt.Println(total)
}

func main() {
	part1()
	part2()
}
