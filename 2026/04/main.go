package main

import (
	"bufio"
	"fmt"
	"os"
)

func getInstructionCount(barcode []rune) int {
	n := len(barcode)

	for size := 1; size <= n; size++ {
		okSize := true

		for i := 0; i < size && okSize; i++ {
			prev := barcode[i]
			for j := i + size; j < n; j += size {
				current := barcode[j]

				if prev == '?' && current != '?' {
					prev = current
				} else if prev != '?' && current != '?' && prev != current {
					okSize = false
					break
				}
			}
		}

		if okSize {
			return size
		}
	}

	return -1 // Make the compiler happy. This will never hit
}

func part1() {
	// file, _ := os.Open("sample1.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	totalInstructions := 0

	for scanner.Scan() {
		barcode := []rune(scanner.Text())
		totalInstructions += getInstructionCount(barcode)
	}

	fmt.Println(totalInstructions)
}

func part2() {
	// file, _ := os.Open("sample2.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	bigBarcode := []rune{}

	for scanner.Scan() {
		barcode := []rune(scanner.Text())
		bigBarcode = append(bigBarcode, barcode...)
	}

	fmt.Println(getInstructionCount(bigBarcode))
}

func main() {
	part1()
	part2()
}
