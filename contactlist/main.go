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

type Contact struct {
	Name        string    `json:"name"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
}

type Contacts []Contact

func main() {
	fmt.Println("simple contact list:=>")
	var contacts Contacts

	// var Name string
	// var PhoneNumber string

	err := load(&contacts, "contact.json")
	if err != nil {
		fmt.Println("Error loading contacts:", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("--------------------------------")
	fmt.Println("1. Add Contact")
	fmt.Println("2. Update Contact")
	fmt.Println("3. Delete Contact")
	fmt.Println("4. List Contacts")
	fmt.Println("--------------------------------")

	// fmt.Println("Enter the Name of the contact: ")

	// fmt.Scanln(&Name)

	// name, _ := reader.ReadString('\n')
	// name = strings.TrimSpace(name)

	// fmt.Println("Enter the PhoneNumber of the contact: ")

	// fmt.Scanln(&PhoneNumber)

	// phoneNumber, _ := reader.ReadString('\n')
	// phoneNumber = strings.TrimSpace(phoneNumber)

	// contacts.add(name, phoneNumber)
	// add(&contacts, name, phoneNumber)

	choice := readInput(reader, "choose option:")

	switch choice {
	case "1":
		name := readInput(reader, "Enter the Name of the contact:")
		phoneNumber := readInput(reader, "Enter the PhoneNumber of the contact:")

		add(&contacts, name, phoneNumber)

	case "2":
		print(contacts)

		index, err := readContactIndex(reader)
		if err != nil {
			fmt.Println(err)
			return
		}

		name := readInput(reader, "Enter new name:")
		phoneNumber := readInput(reader, "Enter new phone number:")

		err = updateContact(&contacts, index, name, phoneNumber)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println("Contact Updated :=>")
		
	case "3":
		print(contacts)

		index, err := readContactIndex(reader)
		if err != nil {
			fmt.Println(err)
			return
		}

		err = deleteContact(&contacts, index)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println("Contact Deleted :=>")

	case "4":
		print(contacts)
		return

	default:
		fmt.Println("Invalid option")
		return

	}

	// fmt.Println("All Contacts:=>")
	// contacts.print()

	err = save(&contacts, "contact.json")
	if err != nil {
		fmt.Println("Error saving contact:", err)
		return
	}

}

// func (contacts *Contacts) add(name, phoneNumber string) {
// 	contact := Contact{
// 		Name:        name,
// 		PhoneNumber: phoneNumber,
// 		CreatedAt:   time.Now(),
// 	}
// 	*contacts = append(*contacts, contact)
// 	fmt.Println("Contact Saved:=>")
// }

func readInput(reader *bufio.Reader, message string) string {
	fmt.Println(message)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readContactIndex(reader *bufio.Reader) (int, error) {
	input := readInput(reader, "Enter Contact No:")

	number, err := strconv.Atoi(input)
	if err != nil {
		return -1, fmt.Errorf("invalid contact number")
	}

	return number - 1, nil
}

func add(contacts *Contacts, name, phoneNumber string) {
	contact := Contact{
		Name:        name,
		PhoneNumber: phoneNumber,
		CreatedAt:   time.Now(),
	}
	*contacts = append(*contacts, contact)
	fmt.Println("Contact Saved:=>")
}

func updateContact(contacts *Contacts, index int, name, phoneNumber string) error {
	err := validateIndex(*contacts, index)
	if err != nil {
		return err
	}

	(*contacts)[index].Name = name
	(*contacts)[index].PhoneNumber = phoneNumber

	return nil
}

func deleteContact(contacts *Contacts, index int) error {
	err := validateIndex(*contacts, index)
	if err != nil {
		return err
	}

	*contacts = append((*contacts)[:index], (*contacts)[index+1:]...)

	return nil
}

func validateIndex(contacts Contacts, index int) error {
	if index < 0 || index >= len(contacts) {
		return fmt.Errorf("invalid contact number")
	}

	return nil
}

func save(contacts *Contacts, fileName string) error {
	fileData, err := json.MarshalIndent(contacts, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, fileData, 0644)
}

func load(contacts *Contacts, fileName string) error {
	fileData, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(fileData) == 0 {
		return nil
	}

	return json.Unmarshal(fileData, contacts)
}

func (contacts Contacts) print() {
	for index, contact := range contacts {
		fmt.Println("----------------------------------------")
		fmt.Println("Contact No : ", index+1)
		fmt.Println("Name : ", contact.Name)
		fmt.Println("PhoneNumber : ", contact.PhoneNumber)
		fmt.Println("CreatedAt : ", contact.CreatedAt)
	}
}
