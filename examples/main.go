package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	gohttpx "github.com/vanduc0209/go-httpx"
)

// User represents a user in the API
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Post represents a post in the API
type Post struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	fmt.Println("=== go-httpx Examples ===\n")

	// Run different examples
	basicExample()
	clientInstanceExample()
	errorHandlingExample()
	interceptorsExample()
	apiClientExample()
	batchRequestsExample()
}

// Example 1: Basic usage
func basicExample() {
	fmt.Println("1. Basic Usage Example")
	fmt.Println("----------------------")

	// Simple GET request
	resp, err := gohttpx.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("Status: %d %s\n", resp.Status, resp.StatusText)
	fmt.Printf("Data: %+v\n\n", resp.Data)

	// POST request with JSON data
	user := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	resp, err = gohttpx.Post("https://jsonplaceholder.typicode.com/users", user)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("POST Status: %d\n", resp.Status)
	fmt.Printf("POST Data: %+v\n\n", resp.Data)
}

// Example 2: Client instance with configuration
func clientInstanceExample() {
	fmt.Println("2. Client Instance Example")
	fmt.Println("--------------------------")

	// Create a configured client
	config := &gohttpx.Config{
		BaseURL: "https://jsonplaceholder.typicode.com",
		Timeout: 30 * time.Second,
		Headers: map[string]string{
			"Content-Type": "application/json",
			"User-Agent":   "go-httpx-example/1.0",
		},
		KeepAlive:           true,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
	}

	client := gohttpx.NewHttpX(config)

	// Use the client for multiple requests
	resp1, err := client.Get("/users")
	if err != nil {
		log.Printf("Error getting users: %v", err)
		return
	}

	resp2, err := client.Get("/posts")
	if err != nil {
		log.Printf("Error getting posts: %v", err)
		return
	}

	fmt.Printf("Users response status: %d\n", resp1.Status)
	fmt.Printf("Posts response status: %d\n", resp2.Status)

	// Parse users data
	if userData, ok := resp1.Data.([]interface{}); ok {
		fmt.Printf("Found %d users\n", len(userData))
		if len(userData) > 0 {
			if firstUser, ok := userData[0].(map[string]interface{}); ok {
				fmt.Printf("First user: %s (%s)\n", firstUser["name"], firstUser["email"])
			}
		}
	}

	fmt.Println()
}

// Example 3: Error handling
func errorHandlingExample() {
	fmt.Println("3. Error Handling Example")
	fmt.Println("-------------------------")

	// Test with a non-existent URL
	resp, err := gohttpx.Get("https://httpbin.org/status/404")
	if err != nil {
		if httpxErr, ok := err.(*gohttpx.Error); ok {
			fmt.Printf("Error Code: %s\n", httpxErr.Code)
			fmt.Printf("Error Message: %s\n", httpxErr.Message)
			if httpxErr.Response != nil {
				fmt.Printf("HTTP Status: %d\n", httpxErr.Response.Status)
			}
		} else {
			fmt.Printf("Unexpected Error: %v\n", err)
		}
	} else {
		fmt.Printf("Unexpected success: %d\n", resp.Status)
	}

	// Test with a server error
	resp, err = gohttpx.Get("https://httpbin.org/status/500")
	if err != nil {
		if httpxErr, ok := err.(*gohttpx.Error); ok {
			fmt.Printf("Server Error: %s - %s\n", httpxErr.Code, httpxErr.Message)
		}
	}

	fmt.Println()
}

// Example 4: Interceptors
func interceptorsExample() {
	fmt.Println("4. Interceptors Example")
	fmt.Println("-----------------------")

	client := gohttpx.NewHttpX(nil)

	// Add request interceptor for logging
	client.Interceptors.Request = append(
		client.Interceptors.Request,
		func(req *gohttpx.Request) error {
			fmt.Printf("[REQUEST] %s %s\n", req.Method, req.URL)
			return nil
		},
	)

	// Add response interceptor for logging
	client.Interceptors.Response = append(
		client.Interceptors.Response,
		func(resp *gohttpx.Response) error {
			fmt.Printf("[RESPONSE] %s %s - %d %s\n",
				resp.Config.Method,
				resp.Config.URL,
				resp.Status,
				resp.StatusText)
			return nil
		},
	)

	// Make requests with interceptors
	resp, err := client.Get("https://jsonplaceholder.typicode.com/users/1")
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	if userData, ok := resp.Data.(map[string]interface{}); ok {
		fmt.Printf("User data: %s (%s)\n", userData["name"], userData["email"])
	}

	fmt.Println()
}

// Example 5: API Client pattern
func apiClientExample() {
	fmt.Println("5. API Client Pattern Example")
	fmt.Println("-----------------------------")

	api := NewAPIClient("https://jsonplaceholder.typicode.com")

	// Get users with pagination
	users, err := api.GetUsers(1, 5)
	if err != nil {
		log.Printf("Error getting users: %v", err)
		return
	}

	fmt.Printf("Retrieved %d users:\n", len(users))
	for i, user := range users {
		fmt.Printf("  %d. %s (%s)\n", i+1, user.Name, user.Email)
	}

	// Create a new user
	newUser := User{
		Name:  "Jane Smith",
		Email: "jane@example.com",
	}

	err = api.CreateUser(newUser)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		return
	}

	fmt.Println("User created successfully")
	fmt.Println()
}

// Example 6: Batch requests
func batchRequestsExample() {
	fmt.Println("6. Batch Requests Example")
	fmt.Println("-------------------------")

	urls := []string{
		"https://jsonplaceholder.typicode.com/users/1",
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://jsonplaceholder.typicode.com/comments/1",
	}

	responses, err := batchRequests(urls)
	if err != nil {
		log.Printf("Batch request failed: %v", err)
		return
	}

	fmt.Printf("Batch completed. Retrieved %d responses:\n", len(responses))
	for i, resp := range responses {
		if resp != nil {
			fmt.Printf("  %d. %s - %d\n", i+1, resp.Config.URL, resp.Status)
		}
	}

	fmt.Println()
}

// APIClient represents a client for a specific API
type APIClient struct {
	client *gohttpx.HttpX
}

// NewAPIClient creates a new API client
func NewAPIClient(baseURL string) *APIClient {
	config := &gohttpx.Config{
		BaseURL: baseURL,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Timeout: 30 * time.Second,
	}

	client := gohttpx.NewHttpX(config)

	// Add logging interceptor
	client.Interceptors.Request = append(
		client.Interceptors.Request,
		func(req *gohttpx.Request) error {
			fmt.Printf("[API] %s %s\n", req.Method, req.URL)
			return nil
		},
	)

	return &APIClient{client: client}
}

// GetUsers retrieves users with pagination
func (api *APIClient) GetUsers(page, limit int) ([]User, error) {
	resp, err := api.client.Get("/users", &gohttpx.Request{
		Params: map[string]string{
			"_page":  strconv.Itoa(page),
			"_limit": strconv.Itoa(limit),
		},
	})

	if err != nil {
		return nil, err
	}

	var users []User
	if userData, ok := resp.Data.([]interface{}); ok {
		for _, user := range userData {
			if userMap, ok := user.(map[string]interface{}); ok {
				users = append(users, User{
					ID:    int(userMap["id"].(float64)),
					Name:  userMap["name"].(string),
					Email: userMap["email"].(string),
				})
			}
		}
	}

	return users, nil
}

// CreateUser creates a new user
func (api *APIClient) CreateUser(user User) error {
	resp, err := api.client.Post("/users", user)
	if err != nil {
		return err
	}

	fmt.Printf("Created user with status: %d\n", resp.Status)
	return nil
}

// batchRequests performs multiple requests concurrently
func batchRequests(urls []string) ([]*gohttpx.Response, error) {
	var errors []error

	// Use goroutines for concurrent requests
	ch := make(chan struct {
		resp *gohttpx.Response
		err  error
		idx  int
	}, len(urls))

	for i, url := range urls {
		go func(idx int, u string) {
			resp, err := gohttpx.Get(u)
			ch <- struct {
				resp *gohttpx.Response
				err  error
				idx  int
			}{resp, err, idx}
		}(i, url)
	}

	// Collect results
	results := make([]*gohttpx.Response, len(urls))
	for i := 0; i < len(urls); i++ {
		result := <-ch
		if result.err != nil {
			errors = append(errors, result.err)
		} else {
			results[result.idx] = result.resp
		}
	}

	if len(errors) > 0 {
		return results, fmt.Errorf("some requests failed: %v", errors)
	}

	return results, nil
}

// Example usage functions for different scenarios

// FileUploadExample demonstrates file upload
func FileUploadExample() {
	fmt.Println("File Upload Example")
	fmt.Println("-------------------")

	// Create a test file
	testData := []byte("This is a test file content")

	// Upload file data
	resp, err := gohttpx.Post("https://httpbin.org/post", testData, &gohttpx.Request{
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
	})

	if err != nil {
		log.Printf("Upload error: %v", err)
		return
	}

	fmt.Printf("Upload successful: %d\n", resp.Status)
	fmt.Printf("Response: %+v\n", resp.Data)
}

// AuthenticationExample demonstrates authentication
func AuthenticationExample() {
	fmt.Println("Authentication Example")
	fmt.Println("---------------------")

	client := gohttpx.NewHttpX(nil)

	// Add authentication interceptor
	client.Interceptors.Request = append(
		client.Interceptors.Request,
		func(req *gohttpx.Request) error {
			if req.Headers == nil {
				req.Headers = make(map[string]string)
			}
			req.Headers["Authorization"] = "Bearer your-auth-token"
			return nil
		},
	)

	// Make authenticated request
	resp, err := client.Get("https://httpbin.org/headers")
	if err != nil {
		log.Printf("Auth error: %v", err)
		return
	}

	fmt.Printf("Authenticated request status: %d\n", resp.Status)
}

// RetryExample demonstrates retry logic
func RetryExample() {
	fmt.Println("Retry Example")
	fmt.Println("-------------")

	maxRetries := 3
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		_, err := gohttpx.Get("https://httpbin.org/status/500") // Simulate server error
		if err == nil {
			fmt.Printf("Request succeeded on attempt %d\n", i+1)
			return
		}

		lastErr = err
		fmt.Printf("Attempt %d failed: %v\n", i+1, err)

		if i < maxRetries-1 {
			time.Sleep(time.Second * time.Duration(i+1))
		}
	}

	fmt.Printf("All retries failed: %v\n", lastErr)
}

// RunExamples runs all examples
func RunExamples() {
	// Check if specific example is requested
	if len(os.Args) > 1 {
		example := os.Args[1]
		switch example {
		case "file-upload":
			FileUploadExample()
		case "auth":
			AuthenticationExample()
		case "retry":
			RetryExample()
		default:
			fmt.Printf("Unknown example: %s\n", example)
			fmt.Println("Available examples: file-upload, auth, retry")
		}
		return
	}

	// Run all examples
	main()
}
