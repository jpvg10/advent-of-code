package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	acc := 2026
	sumRegex := regexp.MustCompile(`acc = acc \+ (-?[-\d]+)( if acc ([><]) (-?[\d]+))?`)
	subRegex := regexp.MustCompile(`acc = (-?[\d]+) \- acc( if acc ([><]) (-?[\d]+))?`)

	for scanner.Scan() {
		instruction := scanner.Text()
		matchSum := sumRegex.FindAllStringSubmatch(instruction, -1)
		matchSub := subRegex.FindAllStringSubmatch(instruction, -1)

		if len(matchSum) > 0 {
			match := matchSum[0]
			num, _ := strconv.Atoi(match[1])
			if match[2] != "" {
				op := match[3]
				condition, _ := strconv.Atoi(match[4])
				if op == "<" && acc < condition || op == ">" && acc > condition {
					acc = acc + num
				}
			} else {
				acc = acc + num
			}
		} else if len(matchSub) > 0 {
			match := matchSub[0]
			num, _ := strconv.Atoi(match[1])
			if match[2] != "" {
				op := match[3]
				condition, _ := strconv.Atoi(match[4])
				if op == "<" && acc < condition || op == ">" && acc > condition {
					acc = num - acc
				}
			} else {
				acc = num - acc
			}
		}
	}

	fmt.Println(acc)
}
