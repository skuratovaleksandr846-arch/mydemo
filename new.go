package main

import "fmt"

func main() {
	score := 16
	if score > 10 {
		if score > 15 {
			fmt.Println("лев")
		} else {
			fmt.Println("tigr")
		}
	} else {
		fmt.Println("idinax")
	}
}
