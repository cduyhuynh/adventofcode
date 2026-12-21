// three least common ids
// topic: array, hash table, bucket sort

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	fmt.Println("Advent of Code Day 1: Dusty Shed Part Two")
	file, err := os.Open("day_1_input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var input []int
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		input = append(input, num)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	solution := Solution(input)
	fmt.Println("Solution: ", solution)
}

func Solution(ids []int) int {
	idMap := make(map[int]int)
	for _, id := range ids {
		idMap[id]++
	}

	idSlice := make([][]int, len(ids)+1)
	for k, f := range idMap {
		idSlice[f] = append(idSlice[f], k)
	}

	commons := 3
	result := 1

	for i := 0; i < len(ids) && commons > 0; i++ {
		for _, num := range idSlice[i] {
			result *= num
			commons--
		}
	}

	return result
}
