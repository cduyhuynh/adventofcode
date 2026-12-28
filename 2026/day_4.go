// topic: array

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Advent of Code Day 4: Perilous Pier")
	file, err := os.Open("day_4_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var input []string
	for scanner.Scan() {
		line := scanner.Text()
		if err != nil {
			log.Fatal(err)
		}
		input = append(input, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	solution := Day4Solution(input)
	fmt.Println("Solution: ", solution)
}

func Day4Solution(instructions []string) int {
	total := 0
	return total
}
