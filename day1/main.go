package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type count int

func main() {
	fileName := "input.txt"

	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	inputMap := make(map[int64]count)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		num, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			continue
		}
		inputMap[num]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	keys := slices.SortedFunc(maps.Keys(inputMap), func(a, b int64) int {
		if res := cmp.Compare(inputMap[b], inputMap[a]); res != 0 {
			return res
		}
		return cmp.Compare(a, b)
	})

	limit := min(3, len(keys))
	top3CommonIds := keys[:limit]
	top3LeastCommonIds := keys[len(keys)-limit:]

	for _, ids := range top3CommonIds {
		fmt.Println(ids)
	}

	fmt.Println("------------------------")
	for _, ids := range top3LeastCommonIds {
		fmt.Println(ids)
	}
}
