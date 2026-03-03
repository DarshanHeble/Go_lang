package main

import (
	"fmt"
)

type Processor interface {
	Process(nums ...int) float64
}

type SumProcessor struct{}
type AvgProcessor struct{}
type MaxProcessor struct{}

func main() {
	sum := getOperation("sum")
	multiply := getOperation("multiply")
	avg := getOperation("avg")

	fmt.Println(sum(1, 2, 3, 4, 5))
	fmt.Println(multiply(2, 3, 4))
	fmt.Println(avg(1, 2, 3, 4))
}

var operations = map[string]func(...int) float64{
	"sum":      sum,
	"multiply": multiply,
	"avg":      avg,
}

func sum(nums ...int) float64 {
	sum := 0.0

	for _, v := range nums {
		sum += float64(v)
	}

	return sum
}

func avg(nums ...int) float64 {
	sum := 0.0

	for _, v := range nums {
		sum += float64(v)
	}

	avg := sum / float64(len(nums))
	return avg
}

func multiply(nums ...int) float64 {
	mul := 1.0

	for _, v := range nums {
		mul *= float64(v)
	}

	return mul
}

func getOperation(op string) func(...int) float64 {
	val, exists := operations[op]

	if !exists {
		return nil
	}
	return val
}
