package main

import "fmt"

func main() {
	arr := []int{1, 2, 3, 4}
	i, sum := 0, 0
	j := len(arr) - 1

	for i <= j {
		sum += arr[i] + arr[j]
		i++
		j--
	}

	fmt.Println(sum)
}

// using standard loop
func sumOfArr(arr []int) int {
	sum := 0
	for _, val := range arr {
		sum += val
	}
	return sum
}
