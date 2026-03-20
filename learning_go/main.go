package main

import (
	"fmt"
	"learning_go/exercise"
)

// Can only import not export
// go build -o output_name file_name - use this to generate binary

// In Go, you make the function publicly accessible by capitalizing the first letter

type Person struct {
	Name   string
	Age    int
	Gender string
}

type Address struct {
	Street string
	City   string
}

type Contact struct {
	PhoneNumber string
	Address     Address
}

func main() {
	// Variables
	var action string = "Learning"
	fmt.Printf("Welcome to %s!\n", action)

	hours := 8
	fmt.Printf("Hours: %d\n", hours)

	var clean string
	clean = "Dishes"
	fmt.Printf("Clean: %s\n", clean)

	var activity, location string = "Jogging", "in the mountains"
	fmt.Printf("Activity: %s %s\n", activity, location)

	var (
		isStudent bool   = true
		school    string = "Not Here"
		year      int    = 2025
	)
	fmt.Printf("She was a %t student at %s at %d\n", isStudent, school, year)

	// Zero/Default values
	var defaultInt int
	var defaultBool bool
	var defaultFloat float64
	var defaultString string
	fmt.Printf("Default Int: %d\n", defaultInt)
	fmt.Printf("Default Bool: %t\n", defaultBool)
	fmt.Printf("Default Float: %.2f\n", defaultFloat)
	fmt.Printf("Default String: %s\n", defaultString)

	// const cannot be reassigned/changed
	const pi = 3.1415926
	fmt.Printf("PI: %f\n", pi)

	const (
		Monday    = 1
		Tuesday   = 2
		Wednesday = 3
		Thursday  = 4
	)
	fmt.Printf("Monday: %d, Tuesday %d and Thursday %d\n", Monday, Tuesday, Thursday)

	const typedYear int = 2024
	const untypedYear int = 2025

	// Go does not have native Enums
	const (
		Jan int = iota + 1
		Feb
		Mar
		Apr
	)
	fmt.Printf("January: %d, March: %d\n", Jan, Mar)

	// Show function result
	additionResult := add(33, 45)
	fmt.Printf("Addition result: %d\n", additionResult)

	// Show sumAndProductResult
	sumResult, productResult := sumAndProduct(49, 94)
	fmt.Printf("Sum result: %d\n", sumResult)
	fmt.Printf("Product result: %d\n", productResult)

	// Conditional Statements
	// if
	if sumResult < 140 {
		fmt.Println("Sum is less than 140")
	} else {
		fmt.Println("Sum is greater than 140")
	}

	// switch
	// Using switch datatype the case has to match the datatype to
	// switch {
	//case productResult < 1000:
	//	fmt.Printf("Product result: %d\n", productResult)
	//case productResult >= 100 && productResult <= 999:
	//	fmt.Println("Product has 3 digits")
	//default:
	//	fmt.Println("Product has 2 or less digits")
	//}

	// Loops
	for i := 0; i < 5; i++ {
		fmt.Println("This is ", i)
	}

	counter := 0
	for counter < 3 {
		counter++
		fmt.Println("Counter: ", counter)
	}

	// for {
	// // Condition has been met
	// break
	// // Condition is met
	// continue
	// }

	// Arrays/List
	numbers := [5]int{1, 2, 3, 4, 5}
	// numbers := [...]int{1, 2, 3, 4, 5}
	numbers[1] = 100
	fmt.Printf("Array of numbers: %v\n", numbers)
	const lengthOfNumbers = len(numbers)
	fmt.Println("Length: ", len(numbers))
	fmt.Println("Capacity: ", cap(numbers))
	fmt.Println("Last element: ", numbers[lengthOfNumbers-1])

	matrix := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println("Matrix: ", matrix)

	// Slices
	specificNumbers := numbers[:]
	slicedNumbers := numbers[2:4]
	fmt.Println("Specific slice of numbers: ", specificNumbers)
	fmt.Println("Slice of numbers: ", slicedNumbers)

	fruits := []string{"apple", "orange", "pineapple"}
	other := []string{"orange", "banana", "strawberry"}
	fruits = append(fruits, other...)
	fmt.Println("Slice of fruits: ", fruits)

	for index, value := range fruits {
		fmt.Printf("Index: %d, Value: %s\n", index, value)
	}

	// Hashmap
	rooms := map[string]string{
		"bedroom":     "where we sleep",
		"kitchen":     "where we cook",
		"living-room": "where we relax",
	}
	fmt.Println("Rooms: ", rooms)

	room, exists := rooms["bathroom"]
	if exists {
		fmt.Println("Room: ", room)
	}

	delete(rooms, "bedroom")
	fmt.Println("Rooms: ", rooms)

	// Native Data Structures
	// Structs - passed by value by default
	person1 := Person{
		Name:   "John Doe",
		Age:    42,
		Gender: "male",
	}
	person2 := Person{
		Name:   "Jane Smith",
		Age:    34,
		Gender: "female",
	}
	fmt.Printf("Person 1: %v\n", person1)
	fmt.Printf("Person 2: %+v\n", person2)

	// Anonymous Struct
	employee1 := struct {
		Name string
		Id   int
	}{
		Name: "John Doe",
		Id:   42,
	}
	fmt.Printf("Employee 1: %v\n", employee1)

	// Nested Struct
	contact1 := Contact{
		PhoneNumber: "123-456-789",
		Address: Address{
			Street: "Street",
			City:   "City",
		},
	}
	fmt.Printf("Contact 1: %v\n", contact1)

	// Passing parameters by value
	fmt.Println("Person1 Name before modify: ", person1.Name)
	modifyPersonName(person1)
	fmt.Println("Person1 Name after modify: ", person1.Name)

	// Passing parameters by reference
	fmt.Println("Person2 Name before modify: ", person2.Name)
	modifyPersonNamePermanently(&person2)
	fmt.Println("Person2 Name after modify: ", person2.Name)

	fmt.Println("Person 1 Age: ", person1.Age)
	person1.modifyPersonAge(40)
	fmt.Println("Person 1 Age: ", person1.Age)

	// Pointers
	x := 34
	pointerToX := &x
	fmt.Printf("Value of X: %d, with the pointer %p\n", x, pointerToX)
	// * is the dereference operator, it allows us to access the value that the pointer is pointing to
	*pointerToX++
	fmt.Printf("New value of X: %d, with the pointer %p\n", x, pointerToX)

	// More on arrays, pointers and structs
	players := exercise.Exercise()
	fmt.Println("Exercise: ", players)
}

func add(a, b int) int {
	return a + b
}

func sumAndProduct(a, b int) (int, int) {
	return a + b, a * b
}

func modifyPersonName(person Person) Person {
	person.Name = "New Name"
	return person
}

func modifyPersonNamePermanently(person *Person) Person {
	person.Name = "New Name"
	return *person
}

func (person *Person) modifyPersonAge(age int) Person {
	person.Age = age
	return *person
}

// This function would be exported
//func ModifyPerson () {}
