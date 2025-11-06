package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type DecodeRequest struct {
	InputString string `json:"inputString"`
}

type DecodeResponse struct {
	JsonString string `json:"jsonString"`
}

type VersionResponse struct {
	Version string `json:"version"`
}

func makeRequest(ctx context.Context, method, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	return client.Do(req)
}

func main() {
	baseURL := "http://localhost:8081"

	fmt.Println("Testing GET /version")
	ctx := context.Background()
	resp, err := makeRequest(ctx, "GET", baseURL+"/version", nil)
	if err != nil {
		log.Printf("Error calling /version: %v", err)
	} else {
		defer resp.Body.Close()
		var versionResp VersionResponse
		if err := json.NewDecoder(resp.Body).Decode(&versionResp); err != nil {
			log.Printf("Error decoding version response: %v", err)
		} else {
			fmt.Println(versionResp.Version)
		}
	}

	fmt.Println("Testing POST /decode")
	testString := "hello world"
	encoded := base64.StdEncoding.EncodeToString([]byte(testString))
	decodeReq := DecodeRequest{InputString: encoded}
	reqBody, _ := json.Marshal(decodeReq)

	resp, err = makeRequest(ctx, "POST", baseURL+"/decode", bytes.NewReader(reqBody))
	if err != nil {
		log.Printf("Error calling /decode: %v", err)
	} else {
		defer resp.Body.Close()
		var decodeResp DecodeResponse
		if err := json.NewDecoder(resp.Body).Decode(&decodeResp); err != nil {
			log.Printf("Error decoding decode response: %v", err)
		} else {
			fmt.Println(decodeResp.JsonString)
		}
	}

	fmt.Println("Testing GET /hard-op with 15 second timeout")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	start := time.Now()
	resp, err = makeRequest(ctx, "GET", baseURL+"/hard-op", nil)
	duration := time.Since(start)

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Printf("false, timeout after %.2f seconds\n", duration.Seconds())
		} else {
			log.Printf("Error calling /hard-op: %v", err)
		}
	} else {
		defer resp.Body.Close()
		fmt.Printf("true, %d\n", resp.StatusCode)
	}
}