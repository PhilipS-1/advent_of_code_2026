package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	input := string(data)
	fmt.Printf("\n Part 2 result = %d", part1(input))
	fmt.Printf("\n Part 2 result = %d", part2(input))
}

func part1(input string) int {
	keys := inputToSortedKeys(input)
	result := multiply(keys, true)
	return result
}

func part2(input string) int {
	keys := inputToSortedKeys(input)
	result := multiply(keys, false)
	return result
}

func inputToSortedKeys(input string) []int {
	lines := strings.Split(input, "\n")
	counts := make(map[int]int)
	for _, s := range lines {
		a, _ := strconv.Atoi(s)
		counts[a]++
	}
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	return keys
}

func multiply(slice []int, reverse bool) int {
	if reverse {
		slices.Reverse(slice)
	}
	result := 1
	for _, i := range slice[0:3] {
		result *= i
	}
	return result
}
