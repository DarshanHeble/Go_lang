package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var x, v, a, m float64
	var steps int

	// Initial Position
	scanner.Scan()
	x, _ = strconv.ParseFloat(scanner.Text(), 64)

	// Initial Velocity
	scanner.Scan()
	v, _ = strconv.ParseFloat(scanner.Text(), 64)

	// Acceleration
	scanner.Scan()
	a, _ = strconv.ParseFloat(scanner.Text(), 64)

	// Mass
	scanner.Scan()
	m, _ = strconv.ParseFloat(scanner.Text(), 64)

	// Steps
	scanner.Scan()
	steps64, _ := strconv.ParseInt(scanner.Text(), 10, 32)
	steps = int(steps64)

	fmt.Println("1D Motion Simulator")

	for t := 1; t <= steps; t++ {
		v = v + a
		x = x + v
		ke := 0.5 * m * v * v

		fmt.Printf("t=%d | x=%.2f | v=%.2f | KE=%.2f\n", t, x, v, ke)

		if v < 0 {
			fmt.Println("Object reversed direction")
		}

		if ke < 0.1 {
			fmt.Println("Motion nearly stopped")
		}

		if x > 20.0 {
			fmt.Println("Object left simulation boundary")
			break
		}
	}
}