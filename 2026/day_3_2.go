// topic: array

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Advent of Code Day 3: Foggy Forest Part Two")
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
	cols := len(forest[0])
	rows := len(forest)
	var trees [][]int

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if forest[row][col] == '#' {
				trees = append(trees, []int{row, col})
			}
		}
	}

	for i, tree := range trees {
		r1 := tree[0]
		c1 := tree[1]
		for j := i + 1; j < len(trees); j++ {
			r2 := trees[j][0]
			c2 := trees[j][1]
			dc := c2 - c1
			if dc <= 0 {
				continue
			}
			dr := r2 - r1
			r3 := r1 + dc
			c3 := c1 - dr
			if r3 < rows && c3 >= 0 && forest[r3][c3] == '#' {
				r4 := r2 + dc
				c4 := c2 - dr
				if r4 < rows && c4 >= 0 && forest[r4][c4] == '#' {
					squares++
				}
			}
		}
	}
	return squares
}
