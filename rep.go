package main

import (
	"fmt"
)

func main() {
	var s []int = []int{1, 4, 3, 4, 5, 6, 7}

	for i, ele := range s {
		for j, ele2 := range s {
			if ele == ele2 && i != j {
				fmt.Println("Repi")
			}
		}
	}
}
