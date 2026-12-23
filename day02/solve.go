package day02

import (
	"strings"
)

func SolvePuzzle1(input string) int {
	arr := strings.Split(input, "")
	instructions := [6]string{"r", "o", "y", "g", "b", "v"}
	previousIndex := 0
	sum := 0

	for _, element := range arr {
		v := indexOf(element, instructions[:])

		if previousIndex < v {
			sum += v - previousIndex
		} else if previousIndex > v {
			interim := 6 - previousIndex
			sum += v + interim
		} else {
			sum += 6
		}
		previousIndex = v
	}
	// TODO: solve puzzle 1
	return sum
}

func SolvePuzzle2(input string) int {
	arr := strings.Split(input, "")
	furthestInstructions := [6]string{"r", "v", "b", "g", "y", "o"}
	emptyString := ""

	for _, element := range furthestInstructions {
		for _, element2 := range arr {
			if element == element2 {
				emptyString = emptyString + element2
			}
		}
	}

	// TODO: solve puzzle 2
	return SolvePuzzle1(emptyString)
}

func indexOf(word string, data []string) int {
	for k, v := range data {
		if word == v {
			return k
		}
	}
	return -1
}
