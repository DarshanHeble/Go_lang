package main

import (
	"fmt"
	"time"
)

// ==================== STRUCT - Introduction ====================
// Basic struct for facial features
type FacialFeatures struct {
	EyeDistance    float64
	NoseWidth      float64
	JawLine        float64
	ForeheadHeight float64
}

// ==================== STRUCT - Embedded Structs ====================
// Person struct that embeds FacialFeatures
type Person struct {
	ID             int
	Name           string
	FacialFeatures // Embedded struct - fields are promoted
}

// Employee struct with embedded Person
type Employee struct {
	Person     // Embedded struct
	Department string
	JoinDate   time.Time
}

// ==================== STRUCT - Anonymous Structs ====================
// Function that uses anonymous struct
func createTempRecord() {
	// Anonymous struct - useful for one-time use
	record := struct {
		Timestamp time.Time
		Action    string
		Success   bool
	}{
		Timestamp: time.Now(),
		Action:    "FacialScan",
		Success:   true,
	}
	fmt.Printf("Anonymous Struct Record: %+v\n", record)
}

func main() {
	fmt.Println("=== Facial Recognition Attendance System - Lab 2 ===\n")

	// ==================== ARRAY ====================
	fmt.Println("--- ARRAY Demo ---")
	// Fixed-size array for storing confidence scores of 5 scans
	var confidenceScores [5]float64
	confidenceScores[0] = 0.95
	confidenceScores[1] = 0.87
	confidenceScores[2] = 0.92
	confidenceScores[3] = 0.78
	confidenceScores[4] = 0.99

	// Array with initialization
	thresholds := [3]float64{0.70, 0.85, 0.95} // Low, Medium, High confidence
	fmt.Printf("Confidence Thresholds: %v\n", thresholds)
	fmt.Printf("Today's Scan Scores: %v\n\n", confidenceScores)

	// ==================== SLICE - Composite Literal ====================
	fmt.Println("--- SLICE - Composite Literal ---")
	// Slice using composite literal (no size specified)
	employees := []Employee{
		{
			Person: Person{
				ID:   101,
				Name: "Alice",
				FacialFeatures: FacialFeatures{
					EyeDistance: 6.2, NoseWidth: 3.5, JawLine: 12.1, ForeheadHeight: 5.8,
				},
			},
			Department: "Engineering",
			JoinDate:   time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			Person: Person{
				ID:   102,
				Name: "Bob",
				FacialFeatures: FacialFeatures{
					EyeDistance: 6.5, NoseWidth: 3.8, JawLine: 13.0, ForeheadHeight: 6.1,
				},
			},
			Department: "HR",
			JoinDate:   time.Date(2022, 6, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			Person: Person{
				ID:   103,
				Name: "Charlie",
				FacialFeatures: FacialFeatures{
					EyeDistance: 5.9, NoseWidth: 3.2, JawLine: 11.5, ForeheadHeight: 5.5,
				},
			},
			Department: "Finance",
			JoinDate:   time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC),
		},
	}
	fmt.Printf("Total Employees Registered: %d\n\n", len(employees))

	// ==================== SLICE - For Range ====================
	fmt.Println("--- SLICE - For Range ---")
	fmt.Println("Registered Employees:")
	for index, emp := range employees {
		// Accessing embedded struct fields directly (field promotion)
		fmt.Printf("  [%d] ID: %d, Name: %s, Dept: %s, Eye Distance: %.1f\n",
			index, emp.ID, emp.Name, emp.Department, emp.EyeDistance)
	}
	fmt.Println()

	// ==================== SLICE - Slicing a Slice ====================
	fmt.Println("--- SLICE - Slicing a Slice ---")
	firstTwo := employees[0:2]   // First two employees
	lastTwo := employees[1:3]    // Last two employees
	allButFirst := employees[1:] // All except first
	allButLast := employees[:2]  // All except last

	fmt.Printf("First Two: %s, %s\n", firstTwo[0].Name, firstTwo[1].Name)
	fmt.Printf("Last Two: %s, %s\n", lastTwo[0].Name, lastTwo[1].Name)
	fmt.Printf("All But First: ")
	for _, e := range allButFirst {
		fmt.Printf("%s ", e.Name)
	}
	fmt.Printf("\nAll But Last: ")
	for _, e := range allButLast {
		fmt.Printf("%s ", e.Name)
	}
	fmt.Println("\n")

	// ==================== SLICE - Append ====================
	fmt.Println("--- SLICE - Append to Slice ---")
	newEmployee := Employee{
		Person: Person{
			ID:   104,
			Name: "Diana",
			FacialFeatures: FacialFeatures{
				EyeDistance: 6.0, NoseWidth: 3.3, JawLine: 11.8, ForeheadHeight: 5.6,
			},
		},
		Department: "Marketing",
		JoinDate:   time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC),
	}
	employees = append(employees, newEmployee)
	fmt.Printf("After Append - Total Employees: %d\n", len(employees))
	fmt.Printf("New Employee Added: %s (ID: %d)\n\n", newEmployee.Name, newEmployee.ID)

	// ==================== SLICE - Delete from Slice ====================
	fmt.Println("--- SLICE - Delete from Slice ---")
	// Delete employee at index 1 (Bob)
	indexToDelete := 1
	deletedName := employees[indexToDelete].Name
	employees = append(employees[:indexToDelete], employees[indexToDelete+1:]...)
	fmt.Printf("Deleted Employee: %s\n", deletedName)
	fmt.Printf("After Delete - Total Employees: %d\n", len(employees))
	fmt.Print("Remaining: ")
	for _, e := range employees {
		fmt.Printf("%s ", e.Name)
	}
	fmt.Println("\n")

	// ==================== SLICE - Make ====================
	fmt.Println("--- SLICE - Make ---")
	// Using make to create slices with length and capacity
	scanResults := make([]float64, 3, 10) // length=3, capacity=10
	fmt.Printf("Scan Results - Length: %d, Capacity: %d\n", len(scanResults), cap(scanResults))

	// Pre-allocate slice for face encodings (128 dimensions typical in face recognition)
	faceEncoding := make([]float64, 0, 128)
	faceEncoding = append(faceEncoding, 0.123, 0.456, 0.789, 0.321)
	fmt.Printf("Face Encoding - Length: %d, Capacity: %d, Values: %v\n\n",
		len(faceEncoding), cap(faceEncoding), faceEncoding)

	// ==================== SLICE - Multi-dimensional Slice ====================
	fmt.Println("--- SLICE - Multi-dimensional Slice ---")
	// 2D slice representing facial landmark coordinates (x, y for each point)
	// 5 facial landmarks with x, y coordinates
	facialLandmarks := [][]float64{
		{45.2, 120.5}, // Left eye
		{85.3, 121.0}, // Right eye
		{65.0, 145.8}, // Nose tip
		{50.1, 175.2}, // Left mouth corner
		{80.5, 175.0}, // Right mouth corner
	}
	landmarkNames := []string{"Left Eye", "Right Eye", "Nose Tip", "Left Mouth", "Right Mouth"}

	fmt.Println("Facial Landmarks:")
	for i, landmark := range facialLandmarks {
		fmt.Printf("  %s: X=%.1f, Y=%.1f\n", landmarkNames[i], landmark[0], landmark[1])
	}
	fmt.Println()

	// 3D slice: Multiple faces, each with multiple landmarks
	multipleFaces := [][][]float64{
		{{45.2, 120.5}, {85.3, 121.0}}, // Face 1 landmarks
		{{48.0, 118.2}, {88.1, 119.5}}, // Face 2 landmarks
	}
	fmt.Printf("Multi-face Detection: %d faces detected\n\n", len(multipleFaces))

	// ==================== MAP - Introduction ====================
	fmt.Println("--- MAP - Introduction ---")
	// Map to store attendance status
	attendanceStatus := map[int]string{
		101: "Present",
		103: "Present",
		104: "Late",
	}
	fmt.Printf("Attendance Map: %v\n", attendanceStatus)

	// Map with make
	faceDatabase := make(map[int]FacialFeatures)
	fmt.Printf("Empty Face Database created - Length: %d\n\n", len(faceDatabase))

	// ==================== MAP - Add Element & Range ====================
	fmt.Println("--- MAP - Add Element & Range ---")
	// Adding elements to map
	faceDatabase[101] = FacialFeatures{EyeDistance: 6.2, NoseWidth: 3.5, JawLine: 12.1, ForeheadHeight: 5.8}
	faceDatabase[103] = FacialFeatures{EyeDistance: 5.9, NoseWidth: 3.2, JawLine: 11.5, ForeheadHeight: 5.5}
	faceDatabase[104] = FacialFeatures{EyeDistance: 6.0, NoseWidth: 3.3, JawLine: 11.8, ForeheadHeight: 5.6}

	fmt.Println("Face Database Entries:")
	for empID, features := range faceDatabase {
		fmt.Printf("  Employee %d: Eye=%.1f, Nose=%.1f, Jaw=%.1f\n",
			empID, features.EyeDistance, features.NoseWidth, features.JawLine)
	}
	fmt.Println()

	// Checking if key exists
	if features, exists := faceDatabase[102]; exists {
		fmt.Printf("Employee 102 found: %+v\n", features)
	} else {
		fmt.Println("Employee 102 not found in database")
	}
	fmt.Println()

	// ==================== MAP - Delete ====================
	fmt.Println("--- MAP - Delete ---")
	fmt.Printf("Before Delete - Database size: %d\n", len(faceDatabase))
	delete(faceDatabase, 104) // Remove employee 104
	fmt.Printf("After Delete (removed 104) - Database size: %d\n", len(faceDatabase))

	// Verify deletion
	if _, exists := faceDatabase[104]; !exists {
		fmt.Println("Confirmed: Employee 104 has been removed\n")
	}

	// ==================== ANONYMOUS STRUCT Demo ====================
	fmt.Println("--- ANONYMOUS STRUCT Demo ---")
	createTempRecord()

	// Inline anonymous struct for scan result
	scanResult := struct {
		EmployeeID int
		Confidence float64
		Matched    bool
		Features   FacialFeatures
	}{
		EmployeeID: 101,
		Confidence: 0.97,
		Matched:    true,
		Features:   faceDatabase[101],
	}
	fmt.Printf("Scan Result: Employee %d, Confidence: %.0f%%, Matched: %t\n\n",
		scanResult.EmployeeID, scanResult.Confidence*100, scanResult.Matched)

	// ==================== EMBEDDED STRUCT Field Access ====================
	fmt.Println("--- EMBEDDED STRUCT Field Access ---")
	emp := employees[0]
	// Direct access to embedded fields (field promotion)
	fmt.Printf("Employee: %s\n", emp.Name)
	fmt.Printf("  Direct access - emp.Name: %s\n", emp.Name)
	fmt.Printf("  Explicit access - emp.Person.Name: %s\n", emp.Person.Name)
	fmt.Printf("  Deeply embedded - emp.EyeDistance: %.1f\n", emp.EyeDistance)
	fmt.Printf("  Explicit deep - emp.Person.FacialFeatures.EyeDistance: %.1f\n\n",
		emp.Person.FacialFeatures.EyeDistance)

	// ==================== Final Summary ====================
	fmt.Println("=== Lab 2 Summary ===")
	fmt.Printf("Total Registered Employees: %d\n", len(employees))
	fmt.Printf("Face Database Entries: %d\n", len(faceDatabase))
	fmt.Printf("Facial Landmarks per Face: %d\n", len(facialLandmarks))
}
