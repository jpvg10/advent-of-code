package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readInput(fileName string) map[string][]string {
	file, _ := os.Open(fileName)
	defer file.Close()
	scanner := bufio.NewScanner(file)

	graph := map[string][]string{}

	for scanner.Scan() {
		line := strings.Fields(scanner.Text())
		src := strings.TrimSuffix(line[0], ":")
		dst := line[1:]
		graph[src] = dst
	}

	return graph
}

func dfsPart1(graph map[string][]string, start string, end string, endCounter int) int {
	if start == end {
		return endCounter + 1
	}
	for _, u := range graph[start] {
		endCounter = dfsPart1(graph, u, end, endCounter)
	}
	return endCounter
}

func part1() {
	// graph := readInput("sample1.txt")
	graph := readInput("input.txt")
	result := dfsPart1(graph, "you", "out", 0)
	fmt.Println(result)
}

func dfsPart2(graph map[string][]string, start string, end string, visitedDac bool, visitedFft bool, cache map[string]int) int {
	switch start {
	case "dac":
		visitedDac = true
	case "fft":
		visitedFft = true
	}

	key := fmt.Sprintf("%s:%v:%v", start, visitedDac, visitedFft)
	if val, ok := cache[key]; ok {
		return val
	}

	localCount := 0
	if start == end {
		if visitedDac && visitedFft {
			localCount = 1
		}
	} else {
		for _, u := range graph[start] {
			localCount += dfsPart2(graph, u, end, visitedDac, visitedFft, cache)
		}
	}

	cache[key] = localCount
	return localCount
}

func part2() {
	// graph := readInput("sample2.txt")
	graph := readInput("input.txt")
	cache := map[string]int{}
	result := dfsPart2(graph, "svr", "out", false, false, cache)
	fmt.Println(result)
}

func main() {
	part1()
	part2()
}
