package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Button struct {
	op string
	a  int
	b  string
	c  string
}

func pressButton(btn Button, current string) string {
	if btn.op == "bksp" {
		if len(current) == 1 {
			return "0"
		} else {
			return current[:len(current)-1]
		}
	} else if btn.op == "oct" {
		value, _ := strconv.Atoi(current)
		return strconv.FormatInt(int64(value), 8)
	} else if btn.op == "*" {
		value, _ := strconv.Atoi(current)
		value = value * btn.a
		return strconv.Itoa(value)
	} else if btn.op == "/" {
		value, _ := strconv.Atoi(current)
		value = value / btn.a
		return strconv.Itoa(value)
	} else if btn.op == "->" {
		return strings.ReplaceAll(current, btn.b, btn.c)
	} else if current == "0" {
		return btn.op
	}
	return current + btn.op
}

func sumResults(results map[string]bool) {
	sum := 0
	for r := range results {
		num, _ := strconv.Atoi(r)
		sum += num
	}
	fmt.Println(sum)
}

func part1(buttonList []Button) {
	results := map[string]bool{"0": true}

	for range 3 {
		keys := make([]string, len(results))
		copy(keys, slices.Collect(maps.Keys(results)))
		for _, r := range keys {
			for _, btn := range buttonList {
				newResult := pressButton(btn, r)
				results[newResult] = true
			}
		}
	}

	sumResults(results)
}

func part2(buttonList []Button) {
	results := map[string]bool{"0": true}

	for {
		keys := make([]string, len(results))
		copy(keys, slices.Collect(maps.Keys(results)))
		for _, r := range keys {
			for _, btn := range buttonList {
				newResult := pressButton(btn, r)
				if len(newResult) <= 4 {
					results[newResult] = true
				}
			}
		}
		if len(keys) == len(results) {
			break
		}
	}

	sumResults(results)
}

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	scanner.Scan()
	buttons := strings.Split(scanner.Text(), " ")
	buttonList := []Button{}

	for _, b := range buttons {
		btn := b[1 : len(b)-1]

		if strings.Contains(btn, "*") {
			num, _ := strconv.Atoi(btn[1:])
			buttonList = append(buttonList, Button{op: "*", a: num})
		} else if strings.Contains(btn, "/") {
			num, _ := strconv.Atoi(btn[1:])
			buttonList = append(buttonList, Button{op: "/", a: num})
		} else if strings.Contains(btn, ">") {
			nums := strings.Split(btn, "->")
			buttonList = append(buttonList, Button{op: "->", b: nums[0], c: nums[1]})
		} else {
			buttonList = append(buttonList, Button{op: btn})
		}
	}

	part1(buttonList)
	part2(buttonList)
}
