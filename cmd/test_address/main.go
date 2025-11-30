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

	// 2. Create Address
	addressPayload := map[string]string{
		"title":       "Home",
		"recipient":   "John Doe",
		"phone":       "081234567890",
		"detail":      "Jalan Mawar No. 1",
		"city":        "Jakarta",
		"province":    "DKI Jakarta",
		"postal_code": "12345",
	}
	jsonData, _ = json.Marshal(addressPayload)
	req, _ := http.NewRequest("POST", baseURL+"/addresses/", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Create Address failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Create Address Response:", string(body))

	// 3. Get Addresses
	req, _ = http.NewRequest("GET", baseURL+"/addresses/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Get Addresses failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Get Addresses Response:", string(body))
}
