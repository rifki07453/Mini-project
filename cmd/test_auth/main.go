package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	baseURL := "http://localhost:8080/api/v1"

	// Register user
	registerPayload := map[string]string{
		"name":     "John Doe",
		"email":    "john@example.com",
		"phone":    "081234567890",
		"password": "password123",
	}
	jsonData, _ := json.Marshal(registerPayload)
	resp, err := http.Post(baseURL+"/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Register failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("Register Response:", string(body))

	// Login user
	loginPayload := map[string]string{
		"email":    "john@example.com",
		"password": "password123",
	}
	jsonData, _ = json.Marshal(loginPayload)
	resp, err = http.Post(baseURL+"/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Login failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Login Response:", string(body))
}
