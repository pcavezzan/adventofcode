module main

import os
import math

// r=red o=orange y=yellow g=green b=blue v=violet
const pattern = 'roygbv'.runes()
const pattern_as_str = pattern.string()
const pattern_length = pattern.len

fn main() {
	puzzle_file_name := 'puzzle.txt'
	program := os.read_file(puzzle_file_name)!
	// starting at red point
	println(part_one(program))
	println(part_two(program))
}

fn part_one(program string) int {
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
	return total
}

fn part_two(program string) int {
	starting_point := 0 // We start on red waypoint
	program_sorted := sort_program_by_farest_instructions(program, starting_point)
	return part_one(program_sorted)
}

fn sort_program_by_farest_instructions(program string, offset int) string {
	mut instructions := program.runes()
	mut sorted_instructions := []rune{len: instructions.len}
	mut i := offset

	farest_pattern := farest_pattern_from_offset(offset)

	for p in farest_pattern {
		for inst in instructions {
			if p == inst {
				sorted_instructions[i] = inst
				i++
			}
		}
	}
	return sorted_instructions.string()
}

fn farest_pattern_from_offset(offset int) []rune {
	mut result := []rune{len: pattern_length}
	// fill out backward
	mut idx := 0
	for i := offset; i >= 0; i-- {
		result[idx++] = pattern[i]
	}
	// fill out forward
	for i := pattern_length - 1; i > offset; i-- {
		result[idx++] = pattern[i]
	}
	return result
}
