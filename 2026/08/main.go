package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	scanner.Scan()
	seed := []rune(strings.Split(scanner.Text(), " ")[1])

	scanner.Scan()
	start, _ := strconv.Atoi(strings.Split(scanner.Text(), " ")[2])

	scanner.Scan()
	length, _ := strconv.Atoi(strings.Split(scanner.Text(), " ")[2])

	pass := seed
	i := 1
	for len(pass) < start+length {
		chunk := make([]rune, i)
		copy(chunk, pass[i-1:i-1+i])
		slices.Reverse(chunk)
		pass = append(pass, chunk...)
		i++
	}

	fmt.Println(string(pass[start-1 : start-1+length]))
}
