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

	// 2. Create Transaction
	// Assuming Address ID 1 and Product ID 1 exist (created in previous tests)
	transactionPayload := map[string]interface{}{
		"address_id":     1,
		"payment_method": "transfer",
		"details": []map[string]interface{}{
			{
				"product_id": 1,
				"quantity":   1,
			},
		},
	}
	jsonData, _ = json.Marshal(transactionPayload)
	req, _ := http.NewRequest("POST", baseURL+"/transactions/", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Create Transaction failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Create Transaction Response:", string(body))

	// 3. Get Transactions
	req, _ = http.NewRequest("GET", baseURL+"/transactions/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Get Transactions failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Get Transactions Response:", string(body))
}
