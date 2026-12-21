// 2 pointers
// topic: array, hash map

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Advent of Code Day 2: Fulminating Farmland")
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
	steps := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	max_steps := len(steps)
	for i := 0; i < len(waypoints); i++ {
		if i == 0 {
			distance += steps[waypoints[0]]
			continue
		}
		curr := steps[waypoints[i-1]]
		next := steps[waypoints[i]]
		if curr == next {
			distance += max_steps
		} else if curr > next {
			distance += (max_steps - curr) + next
		} else {
			distance += next - curr
		}
	}

	return distance
}
