package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	// must be sorted
	list := []int{-20, -11, -8, -3, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19}

	target, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Please provide a valid integer as an argument.")
		return
	}
	//target := 11

	index := binarySearch(list, target)

	if index != -1 {
		fmt.Printf("Found %d at index: %d \n", target, index)
	} else {
		fmt.Printf("%d not found in the list\n", target)
	}
}

func binarySearch(list []int, target int) int {
	low := 0
	high := len(list) - 1
	iterations := 0

	for low <= high {
		iterations++
		fmt.Printf("Iteration %d: low=%d, high=%d\n", iterations, low, high)

		mid := (low + high) / 2

		if list[mid] == target {
			return mid
		} else if list[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}
