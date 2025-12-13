package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type point struct {
	x, y int
}

func part1() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	points := []point{}

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ",")
		x, _ := strconv.Atoi(line[0])
		y, _ := strconv.Atoi(line[1])
		points = append(points, point{x, y})
	}

	best := 0
	for _, p := range points {
		for _, q := range points {
			l := max(p.x-q.x, q.x-p.x) + 1
			w := max(p.y-q.y, q.y-p.y) + 1
			best = max(best, l*w)
		}
	}

	fmt.Println(best)
}

func main() {
	part1()
}
