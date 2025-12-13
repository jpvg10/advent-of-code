package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ingredientRange struct {
	left, right int
}

func part1() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	ranges := []ingredientRange{}
	ingredients := []int{}
	secondPart := false

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			secondPart = true
			continue
		}

		if !secondPart {
			parts := strings.Split(scanner.Text(), "-")
			l, _ := strconv.Atoi(parts[0])
			r, _ := strconv.Atoi(parts[1])
			ranges = append(ranges, ingredientRange{l, r})
		} else {
			i, _ := strconv.Atoi(scanner.Text())
			ingredients = append(ingredients, i)
		}
	}

	fresh := 0

	for _, i := range ingredients {
		for _, r := range ranges {
			if i >= r.left && i <= r.right {
				fresh++
				break
			}
		}
	}

	fmt.Println(fresh)
}

func part2() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	ranges := []ingredientRange{}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		parts := strings.Split(scanner.Text(), "-")
		l, _ := strconv.Atoi(parts[0])
		r, _ := strconv.Atoi(parts[1])
		ranges = append(ranges, ingredientRange{l, r})
	}

	slices.SortFunc(ranges, func(a, b ingredientRange) int {
		if a.left == b.left {
			return a.right - b.right
		}
		return a.left - b.left
	})

	finalRanges := []ingredientRange{ranges[0]}

	for i := 1; i < len(ranges); i++ {
		prev := finalRanges[len(finalRanges)-1]
		curr := ranges[i]

		if prev.left <= curr.left && prev.right >= curr.right {
			// curr is contained by prev
			continue
		} else if curr.left > prev.right {
			// separate
			finalRanges = append(finalRanges, curr)
		} else {
			// overlap
			finalRanges[len(finalRanges)-1].right = curr.right
		}
	}

	totalIngredients := 0

	for _, r := range finalRanges {
		totalIngredients += (r.right - r.left + 1)
	}

	fmt.Println(totalIngredients)
}

func main() {
	part1()
	part2()
}
