package main

import (
	"fmt"
	"time"
)

type EmployeeID int
type Status string

type Employee struct {
	ID   EmployeeID
	Name string
	Lat  float64
	Lon  float64
}

const (
	Present Status = "PRESENT"
	Late    Status = "LATE"
	Absent  Status = "ABSENT"
)

var officeLat, officeLon float64 = 12.9716, 77.5946

func main() {
	fmt.Println("=== AI Smart Attendance System ===\n")

	var totalEmployees int = 3
	var systemName string = "SmartAttend"
	var isActive bool

	var zeroInt int
	var zeroStr string
	var zeroBool bool
	fmt.Printf("Zero Values: int=%d, string='%s', bool=%t\n\n", zeroInt, zeroStr, zeroBool)

	workStart := 9
	currentHour := time.Now().Hour()
	isActive = true

	fmt.Printf("System: %s | Active: %t\n", systemName, isActive)
	fmt.Printf("Work Start: %d:00 | Current: %d:00\n\n", workStart, currentHour)

	employees := []Employee{
		{ID: EmployeeID(101), Name: "Alice", Lat: 12.9716, Lon: 77.5946},
		{ID: EmployeeID(102), Name: "Bob", Lat: 12.9900, Lon: 77.6100},
		{ID: EmployeeID(103), Name: "Charlie", Lat: 12.9716, Lon: 77.5946},
	}

	seen := make(map[EmployeeID]int)
	presentCount := 0

	fmt.Println("--- Processing Attendance ---")
	for i := 0; i < len(employees); i++ {
		emp := employees[i]
		status := checkAttendance(emp, currentHour, workStart)
		seen[emp.ID]++

		if status != Absent {
			presentCount++
		}
		fmt.Printf("%s (ID:%d) -> %s\n", emp.Name, int(emp.ID), string(status))
	}

	fmt.Println("\n--- Duplicate Check ---")
	for id, count := range seen {
		if count > 1 {
			fmt.Printf("WARNING: ID %d has %d entries!\n", int(id), count)
		}
	}
	fmt.Println("Check complete.")

	rate := float64(presentCount) / float64(totalEmployees) * 100
	fmt.Printf("\n--- Stats ---\nAttendance Rate: %.1f%%\n", rate)

	empIDasInt := int(employees[0].ID)
	fmt.Printf("First Employee ID (converted): %d\n", empIDasInt)
}

func checkAttendance(emp Employee, hour int, start int) Status {
	if !inOffice(emp.Lat, emp.Lon) {
		fmt.Printf("  [%s] Outside geo-fence!\n", emp.Name)
		return Absent
	}

	switch {
	case hour < 6:
		fmt.Printf("  [%s] Time anomaly: too early\n", emp.Name)
		return Present
	case hour > start:
		return Late
	default:
		return Present
	}
}

func inOffice(lat, lon float64) bool {
	latDiff := lat - officeLat
	lonDiff := lon - officeLon
	if latDiff < 0 {
		latDiff = -latDiff
	}
	if lonDiff < 0 {
		lonDiff = -lonDiff
	}
	return latDiff < 0.01 && lonDiff < 0.01
}
