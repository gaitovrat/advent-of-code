package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

const colors = "roygbv"
const numColors = len(colors)
const startColor = 'r'

func position(c rune) (int, bool) {
	i := strings.IndexRune(colors, c)
	return i, i >= 0
}

func travel(current rune, target rune) (int, error) {
	curPos, ok := position(current)
	if !ok {
		return 0, fmt.Errorf("%q is not a waypoint", current)
	}
	tarPos, ok := position(target)
	if !ok {
		return 0, fmt.Errorf("%q is not a waypoint", target)
	}

	if tarPos == curPos {
		return numColors, nil
	}

	if tarPos > curPos {
		return tarPos - curPos, nil
	}
	return (numColors - curPos) + tarPos, nil
}

func totalDistance(start rune, path string) (int, error) {
	if path == "" {
		return 0, fmt.Errorf("empty path")
	}
	curPos := start
	sum := 0

	for i, tarPos := range path {
		result, err := travel(curPos, tarPos)
		if err != nil {
			return 0, fmt.Errorf("travel at position %d (%q -> %q): %w", i, curPos, tarPos, err)
		}

		sum += result
		curPos = tarPos
	}

	return sum, nil
}

func reArrange(path string) string {
	startPos, _ := position(startColor)
	rank := func(r rune) int {
		pos, _ := position(r)
		return (startPos - pos + numColors) % numColors
	}

	runes := []rune(path)
	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(rank(a), rank(b))
	})

	return string(runes)
}

func parseProgram(content []byte) string {
	return strings.TrimSpace(string(content))
}

func main() {
	log.SetFlags(0)

	var input string
	flag.StringVar(&input, "input", "", "Path to input file")
	flag.Parse()

	if input == "" {
		log.Fatal("ERROR: empty input is not supported")
	}

	content, err := os.ReadFile(input)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}

	program := parseProgram(content)

	result, err := totalDistance(startColor, program)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	fmt.Printf("Distance: %d\n", result)

	rearranged := reArrange(program)
	result, err = totalDistance(startColor, rearranged)
	if err != nil {
		log.Fatalf("ERROR: %v", err)
	}
	fmt.Printf("Distance rearranged: %d\n", result)
}
