package main

import (
	"fmt"
	"sort"
)

func main() {
	villageYears := []int{1990, 1947, 2000, 2012, 2023, 2024, 2100, 1985, 1975}
	itemNames := []string{"naman", "12321", "sweets", "malayam", "mela", "101", "isro"}

	// 1.
	shubh := []int{}

	for i := 0; i < len(villageYears); i++ {
		year := villageYears[i]
		if year%4 == 0 {
			if year%100 != 0 {
				shubh = append(shubh, year)
			}

			if (year%100 == 0) && (year%400 == 0) {
				shubh = append(shubh, year)
			}
		}
	}

	// 2.
	anokhi := make(map[string]int)

	for i := 0; i < len(itemNames); i++ {
		name := itemNames[i]
		if isAnokhi(name) {
			anokhi[name] = len(name)
		}
	}

	// 3.
	ghats := make(map[string][]int)

	ghats["Gate-0"] = []int{}
	ghats["Gate-1"] = []int{}
	ghats["Gate-2"] = []int{}

	for i := 0; i < len(shubh); i++ {
		year := shubh[i]

		if year%3 == 0 {
			ghats["Gate-0"] = append(ghats["Gate-0"], year)
		}
		if year%3 == 1 {
			ghats["Gate-1"] = append(ghats["Gate-1"], year)
		}
		if year%3 == 2 {
			ghats["Gate-2"] = append(ghats["Gate-2"], year)
		}
	}

	// 4.
	purvaj := []int{}

	for i := 0; i < len(villageYears); i++ {
		year := villageYears[i]

		if year%2 != 0 {
			purvaj = append(purvaj, year)
		}
	}

	sort.Ints(purvaj)

	// 5.
	for i, ele := range anokhi {
		fmt.Println(ele, " =", anokhi[i])
	}
	fmt.Println(shubh)
	fmt.Println(ghats["Gate-0"])
	fmt.Println(ghats["Gate-1"])
	fmt.Println(ghats["Gate-2"])

	for i := 0; i < len(purvaj); i++ {
		year := purvaj[i]
		fmt.Println(year, "people are invited")
	}
}

func isAnokhi(name string) bool {
	i := 0
	j := len(name) - 1

	for i < j {
		if name[i] != name[j] {
			return false
		}
		i++
		j--
	}

	return true
}
