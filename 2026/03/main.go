package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

type Point int

const (
	tree Point = iota
	ground
)

func (p Point) String() string {
	switch p {
	case tree:
		return "#"
	case ground:
		return "."
	}
	return ""
}

func parsePoint(r rune) Point {
	switch r {
	case '#':
		return tree
	case '.':
		return ground
	}
	panic("only supported rune '#' or '.'")
}

type Grid struct {
	points [][]Point
}

func parseGrid(forest []byte) Grid {
	var points [][]Point
	for l := range bytes.Lines(forest) {
		runes := bytes.Runes(l)
		var columns []Point
		for _, r := range runes {
			if r == '\n' {
				continue
			}

			p := parsePoint(r)
			columns = append(columns, p)
		}
		points = append(points, columns)
	}
	return Grid{points: points}
}

func main() {
	forest, err := os.ReadFile("puzzle.txt")
	if err != nil {
		log.Fatalf("%v", err)
	}
	countSquares(forest)
}

func countSquares(forest []byte) int {
	fmt.Println(string(forest))
	return 0
}
