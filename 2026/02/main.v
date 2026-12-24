module main

import os
import math

// r=red o=orange y=yellow g=green b=blue v=violet
const pattern = "roygbv".runes()
const pattern_as_str = pattern.string()
const pattern_length = pattern.len

fn main() {
	puzzle_file_name := "puzzle.txt"
	program := os.read_file(puzzle_file_name)!
	println(program)
	// starting at red point
	mut pos := 0
	mut total := 0
	for instruction in program.runes() {
		if !pattern_as_str.contains(instruction.str()) {
			continue
		}

		for i, p in pattern {
			if p == instruction {
				mut distance := i - pos
				if distance <= 0 {
					distance = pattern_length - math.abs(distance)
				}
				total += distance
				pos = i
			}
		}
	}
	println(total)
}
