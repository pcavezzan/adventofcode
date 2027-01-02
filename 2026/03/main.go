package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
)

var errNotSquare = errors.New("only square accepted")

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

func (g Grid) length() int {
	return len(g.points)
}

func (g Grid) SquareCount() int {
	length := g.length()
	limit := length - 1
	counter := 0
	for rn := range length {
		r := g.points[rn]
		for cn := range length {
			if cn == limit {
				break
			}

			p := r[cn]

			if p == tree {
				if c := g.squareDetectedFrom(rn, cn); c >= 0 {
					counter += c
				}
			}
		}

		if rn == limit {
			break
		}
	}
	return counter
}

// walk through all point in grid, applying a callback to the targeted point at given coordinates (row, column)
// and return whether the walk has been interrupted or not.
func (g Grid) walk(apply func(r, c int, p Point) bool) bool {
	length := g.length()
	for rn := range length {
		r := g.points[rn]
		for cn := range length {
			if !apply(rn, cn, r[cn]) {
				return false
			}
		}
	}

	return true
}

func (g Grid) squareDetectedFrom(row int, column int) int {
	limit := g.length() - 1
	counter := 0
	nextTreeX := -1
	nextVisit := column + 1
	for nextVisit < limit {
		for i := nextVisit; i <= limit; i++ {
			nextVisit = i + 1
			if g.points[row][i] == tree {
				nextTreeX = i
				break
			}
		}

		if nextTreeX == -1 {
			return counter
		}

		distance := nextTreeX - column
		if row+distance <= limit && g.points[row+distance][column] == tree && g.points[row+distance][column+distance] == tree {
			counter++
			nextTreeX = -1
		}

	}

	return counter
}

func parseGrid(forest []byte) (Grid, error) {
	var points [][]Point
	length := 0
	for l := range bytes.Lines(forest) {
		runes := bytes.Runes(l)
		var columns []Point
		length = len(l)
		for _, r := range runes {
			if r == '\n' {
				continue
			}

			p := parsePoint(r)
			columns = append(columns, p)
		}
		points = append(points, columns)
	}

	if !hasSameLength(points, length) {
		return Grid{}, errNotSquare
	}

	return Grid{points: points}, nil
}

func hasSameLength(points [][]Point, length int) bool {
	return length == len(points)
}

func main() {
	forest, err := os.ReadFile("puzzle.txt")
	if err != nil {
		log.Fatalf("%v", err)
	}
	forestCount, err := countSquares(forest)
	if err != nil {
		log.Fatalf("%v", err)
	}
	fmt.Println("Forest Count: ", forestCount)

}

func countSquares(forest []byte) (int, error) {
	fmt.Println(string(forest))
	g, err := parseGrid(forest)
	if err != nil {
		return 0, err
	}

	return g.SquareCount(), nil
}
