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

	// 1. Login
	loginPayload := map[string]string{
		"email":    "john@example.com",
		"password": "password123",
	}
	jsonData, _ := json.Marshal(loginPayload)
	resp, err := http.Post(baseURL+"/login", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Login failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	var loginResp map[string]interface{}
	json.Unmarshal(body, &loginResp)
	data := loginResp["data"].(map[string]interface{})
	token := data["token"].(string)
	fmt.Println("Token obtained")

	// 2. Create Category (Should succeed if admin)
	categoryPayload := map[string]string{
		"name": "Electronics",
	}
	jsonData, _ = json.Marshal(categoryPayload)
	req, _ := http.NewRequest("POST", baseURL+"/categories/", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Create Category failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Create Category Response:", string(body))
}
