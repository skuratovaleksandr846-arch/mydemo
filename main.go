package main

import "fmt"

func main() {
	a := []int{5, 1, 2, 5, 3}
	b := []int{4, 1, 5}

	// Уникальные значения из а и б
	uniq := make([]int, 0)

	// слайс а
	for _, value := range a {
		isUniq := true

		// слайс б
		for _, value2 := range b {
			if value == value2 {
				isUniq = false
				break
			}
		}

		if isUniq == true {
			uniq = append(uniq, value)
		}
	}

	fmt.Println(uniq)
}
