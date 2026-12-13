package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Point struct {
	name    string
	x       int
	y       int
	known   bool
	between bool
	ref1    string
	ref2    string
}

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	points := map[string]Point{}

	atRegex := regexp.MustCompile(`([A-Z]+) is at ([+-]?\d+),([+-]?\d+)`)
	fromRegex := regexp.MustCompile(`([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)`)
	betweenRegex := regexp.MustCompile(`([A-Z]+) is between ([A-Z]+) and ([A-Z]+)`)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "at") {
			match := atRegex.FindAllStringSubmatch(line, -1)[0]
			name := match[1]
			x, _ := strconv.Atoi(match[2])
			y, _ := strconv.Atoi(match[3])
			points[name] = Point{name: name, x: x, y: y, known: true}
		} else if strings.Contains(line, "from") {
			match := fromRegex.FindAllStringSubmatch(line, -1)[0]
			name := match[1]
			x, _ := strconv.Atoi(match[2])
			y, _ := strconv.Atoi(match[3])
			ref := match[4]
			points[name] = Point{name: name, x: x, y: y, known: false, between: false, ref1: ref}
		} else {
			// Between
			match := betweenRegex.FindAllStringSubmatch(line, -1)[0]
			name := match[1]
			ref1 := match[2]
			ref2 := match[3]
			points[name] = Point{name: name, known: false, between: true, ref1: ref1, ref2: ref2}
		}
	}

	for !points["SHOVEL"].known {
		for _, p := range points {
			if p.known {
				continue
			} else if p.between {
				if points[p.ref1].known && points[p.ref2].known {
					q := points[p.ref1]
					s := points[p.ref2]
					p.known = true
					p.x = (q.x + s.x) / 2
					p.y = (q.y + s.y) / 2
					points[p.name] = p
				}
			} else {
				if points[p.ref1].known {
					q := points[p.ref1]
					p.known = true
					p.x = q.x + p.x
					p.y = q.y + p.y
					points[p.name] = p
				}
			}
		}
	}

	fmt.Printf("%d,%d\n", points["SHOVEL"].x, points["SHOVEL"].y)
}
