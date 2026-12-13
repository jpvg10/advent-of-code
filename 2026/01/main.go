package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type kv struct {
	key   int
	value int
}

func main() {
	// file, _ := os.Open("sample.txt")
	file, _ := os.Open("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)

	idMap := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		id, _ := strconv.Atoi(line)

		count, ok := idMap[id]
		if ok {
			idMap[id] = count + 1
		} else {
			idMap[id] = 1
		}
	}

	n := len(idMap)
	kvList := []kv{}
	for k, v := range idMap {
		kvList = append(kvList, kv{k, v})
	}

	slices.SortFunc(kvList, func(i, j kv) int {
		return i.value - j.value
	})

	ans1 := kvList[n-1].key * kvList[n-2].key * kvList[n-3].key
	fmt.Println(ans1)

	ans2 := kvList[0].key * kvList[1].key * kvList[2].key
	fmt.Println(ans2)
}
