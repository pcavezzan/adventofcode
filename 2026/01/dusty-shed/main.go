package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

//var puzzleInput = []int{
//	57,
//	57,
//	55,
//	57,
//	76,
//	78,
//	57,
//	45,
//	43,
//	78,
//	43,
//	76,
//	43,
//	78,
//	57,
//	45,
//	57,
//	76,
//	43,
//	43,
//	76,
//}

func main() {
	puzzleInput, err := openPuzzleFromFile("puzzle.txt")
	if err != nil {
		log.Fatal(err)
	}
	idsCounter := make(map[int]int)
	// gather counter by ID
	for _, id := range puzzleInput {
		counter, ok := idsCounter[id]
		if !ok {
			counter = 0
		}
		idsCounter[id] = counter + 1
	}
	var distinctIDS []int
	for id := range idsCounter {
		distinctIDS = append(distinctIDS, id)
	}
	sortByCounterDesc(distinctIDS, idsCounter)
	fmt.Println("=== PART ONE ===")
	fmt.Println(distinctIDS[0] * distinctIDS[1] * distinctIDS[2])
	fmt.Println("=== PART TWO ===")
	length := len(distinctIDS)
	fmt.Println(distinctIDS[length-3] * distinctIDS[length-2] * distinctIDS[length-1])
}

func openPuzzleFromFile(filePath string) ([]int, error) {
	rawContent, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	content := string(rawContent)
	var puzzle []int
	for line := range strings.Lines(content) {
		n, convErr := strconv.Atoi(strings.ReplaceAll(line, "\n", ""))
		if convErr != nil {
			log.Printf("WARN: %s could not be converted into int\n", line)
			continue
		}
		puzzle = append(puzzle, n)
	}
	return puzzle, err
}

func sortByCounterDesc(s []int, counter map[int]int) {
	for i := 0; i < len(s); i++ {
		swapped := false

		for j := 0; j < len(s)-1; j++ {
			if counter[s[j]] < counter[s[j+1]] {
				tmp := s[j]
				s[j] = s[j+1]
				s[j+1] = tmp
				swapped = true
			}
		}

		if !swapped {
			break
		}
	}
}
