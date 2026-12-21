// hash map
// topic: array, hash map

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Advent of Code Day 2: Fulminating Farmland Part Two")
	file, err := os.Open("day_2_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var input string
	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		input = scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	solution := Solution(input)
	fmt.Println("Solution: ", solution)
}

func Solution(waypoints string) int {
	distance := 0
	step_distances := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	points := make(map[byte]int)
	max_steps := len(step_distances)

	for i := 0; i < len(waypoints); i++ {
		points[waypoints[i]]++
	}

	curr := byte('r')
	next := curr
	furthest := 1
	for furthest > 0 {
		distance += max_steps * points[curr]
		points[curr] = 0
		furthest = 0
		for point, steps := range points {
			if steps <= 0 {
				continue
			}

			curr_dst := step_distances[curr]
			next_dst := step_distances[point]
			if curr_dst > next_dst {
				if (max_steps-curr_dst)+next_dst > furthest {
					furthest = (max_steps - curr_dst) + next_dst
					next = point
				}
			} else {
				if next_dst-curr_dst > furthest {
					furthest = next_dst - curr_dst
					next = point
				}
			}
		}
		if furthest > 0 {
			distance += furthest
			curr = byte(next)
			points[curr]--
		}
	}

	return distance
}
