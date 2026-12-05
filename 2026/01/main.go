package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readFile(path string) ([]int, error) {
	var numbers []int

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Error reading file %s", path)
	}

	for i, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("Error parsing number %s at line %d", line, i+1)
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}

func countFreq(numbers []int) map[int]int {
	counter := make(map[int]int)

	for _, number := range numbers {
		counter[number]++
	}

	return counter
}

func topN(counts map[int]int, n int) []int {
	keys := slices.Collect(maps.Keys(counts))

	slices.SortFunc(keys, func(a int, b int) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]),
			cmp.Compare(a, b),
		)
	})

	return keys[:min(n, len(keys))]
}

func main() {
	var input string
	product := 1

	flag.StringVar(&input, "input", "", "Path to input file")

	flag.Parse()

	if input == "" {
		log.Fatal("ERROR: Empty input is not supported")
	}

	numbers, err := readFile(input)
	if err != nil {
		log.Fatal("ERROR: %w", err)
	}

	count := countFreq(numbers)
	top3 := topN(count, 3)

	for _, v := range top3 {
		product *= v
	}

	fmt.Println(product)
}
