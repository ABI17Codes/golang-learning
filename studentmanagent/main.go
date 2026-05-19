package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Student struct {
	Id        int
	Name      string
	Class     int
	Age       int
	Course    string
	CreatedAt time.Time
}

type Students []Student

func main() {

	fmt.Println("Student Managent App")

	var students Students

	err := load(&students, "students.json")
	if err != nil {
		fmt.Println("Error loading students:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("--------------------------------")
	fmt.Println("1. Add Student")
	fmt.Println("2. Update Student")
	fmt.Println("3. Delete Student")
	fmt.Println("4. List Student")
	fmt.Println("--------------------------------")

	choice := readInput(reader, "Choise Option : ")

	switch choice {
	case "1":
		name := readInput(reader, "Enter the Name Of the Student : ")
		ageInput := readInput(reader, "Enter the Age Of the Student : ")
		classInput := readInput(reader, "Enter the Class Of the Student : ")
		course := readInput(reader, "Enter the Course Of the Student : ")

		class, err := strconv.Atoi(classInput)
		if err != nil {
			fmt.Println(err)
			return
		}
		age, err := strconv.Atoi(ageInput)
		if err != nil {
			fmt.Println(err)
			return
		}

		add(&students, name, course, class, age)

	case "2":
		printStd(students)

		index, err := readStudentIndex(reader)
		if err != nil {
			fmt.Println(err)
			return
		}
		name := readInput(reader, "Enter the new Name Of the Student : ")
		ageInput := readInput(reader, "Enter the new Age Of the Student : ")
		classInput := readInput(reader, "Enter the new Class Of the Student : ")
		course := readInput(reader, "Enter the new Course Of the Student : ")

		class, err := strconv.Atoi(classInput)
		if err != nil {
			fmt.Println(err)
			return
		}
		age, err := strconv.Atoi(ageInput)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = updateStudent(&students, index, name, course, age, class)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println("Contact Updated :=>")

	case "3":
		printStd(students)

		index, err := readStudentIndex(reader)
		if err != nil {
			fmt.Println(err)
			return
		}
		err = deleteStudent(&students, index)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println("Contact Deleted :=>")

	case "4":
		printStd(students)
		return

	default:
		fmt.Println("Invalid option")
		return
	}

	err = save(&students, "students.json")
	if err != nil {
		fmt.Println("Error saving cosntact:", err)
		return
	}

}

func readInput(reader *bufio.Reader, message string) string {
	fmt.Println(message)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func add(students *Students, name, course string, class, age int) {
	student := Student{
		Id:        len(*students) + 1,
		Name:      name,
		Class:     class,
		Course:    course,
		Age:       age,
		CreatedAt: time.Now(),
	}
	*students = append(*students, student)
	fmt.Println("Student Saved:=>")
}

func updateStudent(students *Students, index int, name, course string, age, class int) error {
	err := validateIndex(*students, index)
	if err != nil {
		return err
	}

	(*students)[index].Name = name
	(*students)[index].Course = course
	(*students)[index].Age = age
	(*students)[index].Class = class

	return nil

}

func deleteStudent(students *Students, index int) error {
	err := validateIndex(*students, index)
	if err != nil {
		return err
	}
	*students = append((*students)[:index], (*students)[index+1:]...)
	return nil
}

func save(students *Students, filename string) error {
	filedata, err := json.MarshalIndent(students, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, filedata, 0644)
}

func load(students *Students, filename string) error {
	filedata, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(filedata) == 0 {
		return nil
	}

	return json.Unmarshal(filedata, students)
}

func validateIndex(students Students, index int) error {
	if index < 0 || index >= len(students) {
		return fmt.Errorf("invalid contact number")
	}

	return nil
}

func readStudentIndex(reader *bufio.Reader) (int, error) {
	input := readInput(reader, "Enter Student No: ")

	number, err := strconv.Atoi(input)
	if err != nil {
		return -1, fmt.Errorf("invalid contact number")
	}
	return number - 1, nil
}

func printStd(students Students) {
	for index, student := range students {
		fmt.Println("----------------------------------------")
		fmt.Println("Student No : ", index+1)
		fmt.Println("Name : ", student.Name)
		fmt.Println("Class : ", student.Class)
		fmt.Println("Age : ", student.Age)
		fmt.Println("Course : ", student.Course)
		fmt.Println("CreatedAt : ", student.CreatedAt)
	}
}
