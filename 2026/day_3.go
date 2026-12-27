// topic: array

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Advent of Code Day 3: Foggy Forest")
	file, err := os.Open("day_3_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var input [][]byte
	for scanner.Scan() {
		line := scanner.Text()
		if err != nil {
			log.Fatal(err)
		}
		var tmp []byte
		for i := 0; i < len(line); i++ {
			tmp = append(tmp, line[i])
		}
		input = append(input, tmp)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	solution := Solution(input)
	fmt.Println("Solution: ", solution)
}

func Solution(forest [][]byte) int {
	squares := 0
	m := len(forest[0])
	n := len(forest)

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if forest[i][j] == '#' {
				for r := i + 1; r < m; r++ {
					if forest[r][j] == '#' {
						side_end := j + r - i
						if side_end < n && forest[i][side_end] == '#' && forest[r][side_end] == '#' {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}
