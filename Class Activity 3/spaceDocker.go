package main

import (
	"fmt"
	"sort"
)

func main() {
	cargo := []int{50, 42, 100, 12, 18, 55, 60, 24, 5}
	containerTags := []string{"level", "gamma", "area", "trust", "radar",
		"sense"}

	// 1.
	expressCargo := []int{}
	for i := 0; i < len(cargo); i++ {
		if cargo[i]%2 == 0 && cargo[i]%10 != 0 {
			expressCargo = append(expressCargo, cargo[i])
		}
	}

	// 2.
	secureTags := make(map[string]int)

	for i := 0; i < len(containerTags); i++ {
		tag := containerTags[i]
		if containerTags[i][0] == containerTags[i][len(containerTags[i])-1] {
			secureTags[tag] = len(tag)
		}
	}

	// 3.
	validBays := make(map[string][]int)

	validBays["bayA"] = []int{}
	validBays["bayB"] = []int{}

	for i := 0; i < len(cargo); i++ {
		if cargo[i] > 20 {
			validBays["bayA"] = append(validBays["bayA"], cargo[i])
		} else if cargo[i] <= 20 {
			validBays["bayB"] = append(validBays["bayB"], cargo[i])
		}
	}

	// 4.
	heavyCargo := []int{}

	for i := 0; i < len(cargo); i++ {
		if cargo[i] > 40 {
			heavyCargo = append(heavyCargo, cargo[i])
		}
	}

	sort.Ints(heavyCargo)

	priorityReport := []int{}

	if len(heavyCargo) > 2 {
		priorityReport = heavyCargo[0:2]
	} else {
		priorityReport = heavyCargo
	}

	fmt.Println("Express Cargo:", expressCargo)
	fmt.Println("Secure Tags:", secureTags)
	fmt.Println("Valid Bays:", validBays)
	fmt.Println("Priority Report:", priorityReport)
}
