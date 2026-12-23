package day01

import (
	"fmt"
	"sort"
	"strings"
)

func SolvePuzzle1(input string) int {
	arr := strings.Split(input, "\n")
	dict := make(map[string]int)
	for _, num := range arr {
		dict[num] = dict[num] + 1
	}

	keys := make([]string, 0, len(dict))

	for key := range dict {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return dict[keys[i]] < dict[keys[j]]
	})
	fmt.Println(dict)
	fmt.Println(keys)
	return 0
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
