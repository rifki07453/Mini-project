package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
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

	// 2. Create Product with Image
	// Create a dummy image file
	dummyFile := "dummy.jpg"
	ioutil.WriteFile(dummyFile, []byte("dummy image content"), 0644)
	defer os.Remove(dummyFile)

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, _ := w.CreateFormFile("image", dummyFile)
	file, _ := os.Open(dummyFile)
	io.Copy(fw, file)
	file.Close()

	w.WriteField("name", "Laptop Gaming")
	w.WriteField("category_id", "1") // Assuming category 1 exists
	w.WriteField("price", "15000000")
	w.WriteField("stock", "10")
	w.WriteField("description", "High end laptop")
	w.Close()

	req, _ := http.NewRequest("POST", baseURL+"/products/", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Create Product failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Create Product Response:", string(body))

	// 3. Get Products
	req, _ = http.NewRequest("GET", baseURL+"/products/", nil)
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("Get Products failed:", err)
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)
	fmt.Println("Get Products Response:", string(body))
}
