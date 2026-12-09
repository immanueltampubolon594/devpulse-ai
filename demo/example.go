package demo

import "fmt"

// GetUserData mengambil data user berdasarkan id
func GetUserData(id string) {
	password := "admin123" // kredensial hardcoded
	query := "SELECT * FROM users WHERE id = " + id // rawan SQL injection
	fmt.Println("Running:", query, "with", password)
}
