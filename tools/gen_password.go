package main

import (
	"fmt"
	"encoding/json"
	"os"
	"golang.org/x/crypto/bcrypt"
)

const usersFile = "../users.json"

type Users struct {
	Users map[string]string `json:"users"`
}

func generatePasswordFromString(password string) string {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashedPassword)
}

func updateUsersFile(users Users) error {
	data, err := json.Marshal(users)
	if err != nil {
		return err
	}
	return os.WriteFile(usersFile, data, 0644)
}

func loadUsersFromFile() (Users, error) {
	var users Users
	data, err := os.ReadFile(usersFile)
	if err != nil {
		return users, err
	}
	err = json.Unmarshal(data, &users)
	return users, err
}

func writeUsersToFile(users Users) error {
	data, err := json.Marshal(users)
	if err != nil {
		return err
	}
	return os.WriteFile(usersFile, data, 0644)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run gen_password.go <username> <password>")
		return
	}
	username := os.Args[1]
	password := os.Args[2]
	hashedPassword := generatePasswordFromString(password)
	users, err := loadUsersFromFile()
	if err != nil {
		fmt.Printf("Error loading users file: %v\n", err)
		return
	}
	users.Users[username] = hashedPassword
	if err := writeUsersToFile(users); err != nil {
		fmt.Printf("Error updating users file: %v\n", err)
		return
	}
	fmt.Println("Password hash generated and users file updated successfully.")
}
