# go-httpx Usage Guide

This document provides detailed usage examples and best practices for the go-httpx library.

## Table of Contents

1. [Basic Usage](#basic-usage)
2. [Client Configuration](#client-configuration)
3. [HTTP Methods](#http-methods)
4. [Request Configuration](#request-configuration)
5. [Response Handling](#response-handling)
6. [Error Handling](#error-handling)
7. [Interceptors](#interceptors)
8. [Advanced Features](#advanced-features)
9. [Performance Optimization](#performance-optimization)
10. [Common Patterns](#common-patterns)

## Basic Usage

### Simple GET Request

```go
package main

import (
    "fmt"
    "log"
    "github.com/vanduc0209/go-httpx"
)

func main() {
    // Simple GET request
    resp, err := httpx.Get("https://jsonplaceholder.typicode.com/posts/1")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Status: %d\n", resp.Status)
    fmt.Printf("Data: %+v\n", resp.Data)
}
```

### Creating a Client Instance

```go
import (
    "time"
    "github.com/vanduc0209/go-httpx"
)

// Create a configured client
config := &httpx.Config{
    BaseURL: "https://api.example.com",
    Timeout: 30 * time.Second,
    Headers: map[string]string{
        "Authorization": "Bearer your-token",
        "Content-Type":  "application/json",
    },
    KeepAlive: true,
    MaxIdleConns: 100,
}

client := httpx.NewHttpX(config)

// Use the client
resp, err := client.Get("/users")
```

## Client Configuration

### Full Configuration Example

```go
config := &httpx.Config{
    // Basic settings
    BaseURL:      "https://api.example.com",
    Timeout:      30 * time.Second,
    MaxRedirects: 5,
    
    // Default headers
    Headers: map[string]string{
        "Authorization": "Bearer token",
        "User-Agent":   "MyApp/1.0",
        "Content-Type": "application/json",
    },
    
    // Keep-Alive settings
    KeepAlive:           true,
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    MaxConnsPerHost:     0, // No limit
    IdleConnTimeout:     90 * time.Second,
    KeepAliveTimeout:    30 * time.Second,
    
    // Transport settings
    DisableCompression:    false,
    TLSHandshakeTimeout:   10 * time.Second,
    ResponseHeaderTimeout: 30 * time.Second,
}

client := httpx.NewHttpX(config)
```

### Configuration Options Explained

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `BaseURL` | string | "" | Base URL for all requests |
| `Timeout` | time.Duration | 30s | Default request timeout |
| `MaxRedirects` | int | 0 | Maximum redirects to follow |
| `Headers` | map[string]string | nil | Default headers for all requests |
| `KeepAlive` | bool | false | Enable keep-alive connections |
| `MaxIdleConns` | int | 100 | Maximum idle connections |
| `MaxIdleConnsPerHost` | int | 10 | Maximum idle connections per host |
| `MaxConnsPerHost` | int | 0 | Maximum connections per host (0 = no limit) |
| `IdleConnTimeout` | time.Duration | 90s | Idle connection timeout |
| `KeepAliveTimeout` | time.Duration | 30s | Keep-alive timeout |
| `DisableCompression` | bool | false | Disable gzip compression |
| `TLSHandshakeTimeout` | time.Duration | 10s | TLS handshake timeout |
| `ResponseHeaderTimeout` | time.Duration | 30s | Response header timeout |

## HTTP Methods

### GET Requests

```go
// Simple GET
resp, err := httpx.Get("https://api.example.com/users")

// GET with query parameters
resp, err := httpx.Get("https://api.example.com/users", &httpx.Request{
    Params: map[string]string{
        "page": "1",
        "limit": "10",
        "sort": "name",
    },
})

// GET with custom headers
resp, err := httpx.Get("https://api.example.com/users", &httpx.Request{
    Headers: map[string]string{
        "Authorization": "Bearer token",
        "Accept": "application/json",
    },
    Params: map[string]string{
        "include": "profile,settings",
    },
})
```

### POST Requests

```go
// POST with JSON data
user := map[string]interface{}{
    "name":  "John Doe",
    "email": "john@example.com",
    "age":   30,
}

resp, err := httpx.Post("https://api.example.com/users", user)

// POST with custom configuration
resp, err := httpx.Post("https://api.example.com/users", user, &httpx.Request{
    Headers: map[string]string{
        "Authorization": "Bearer token",
        "Content-Type": "application/json",
    },
    Timeout: 10 * time.Second,
})

// POST with string data
resp, err := httpx.Post("https://api.example.com/logs", "User logged in", &httpx.Request{
    Headers: map[string]string{
        "Content-Type": "text/plain",
    },
})

// POST with binary data
fileData, _ := os.ReadFile("document.pdf")
resp, err := httpx.Post("https://api.example.com/upload", fileData, &httpx.Request{
    Headers: map[string]string{
        "Content-Type": "application/pdf",
    },
})
```

### PUT Requests

```go
// PUT with data
updateData := map[string]interface{}{
    "name": "Jane Doe",
    "email": "jane@example.com",
}

resp, err := httpx.Put("https://api.example.com/users/1", updateData)

// PUT with partial data
resp, err := httpx.Put("https://api.example.com/users/1", map[string]interface{}{
    "email": "newemail@example.com",
})
```

### DELETE Requests

```go
// Simple DELETE
resp, err := httpx.Delete("https://api.example.com/users/1")

// DELETE with headers
resp, err := httpx.Delete("https://api.example.com/users/1", &httpx.Request{
    Headers: map[string]string{
        "Authorization": "Bearer token",
    },
})
```

### PATCH Requests

```go
// PATCH with partial data
patchData := map[string]interface{}{
    "email": "newemail@example.com",
    "status": "active",
}

resp, err := httpx.Patch("https://api.example.com/users/1", patchData)
```

## Request Configuration

### Request Struct

```go
type Request struct {
    Method  string            // HTTP method (GET, POST, PUT, DELETE, PATCH)
    URL     string            // Request URL
    Headers map[string]string // Request headers
    Data    interface{}       // Request body data
    Params  map[string]string // Query parameters
    Timeout time.Duration     // Request timeout
}
```

### Advanced Request Examples

```go
// Complex request with all options
resp, err := httpx.Request(&httpx.Request{
    Method: "POST",
    URL:    "https://api.example.com/users",
    Headers: map[string]string{
        "Authorization": "Bearer token",
        "Content-Type":  "application/json",
        "Accept":        "application/json",
    },
    Data: map[string]interface{}{
        "name":  "John Doe",
        "email": "john@example.com",
    },
    Params: map[string]string{
        "include": "profile",
    },
    Timeout: 10 * time.Second,
})
```

## Response Handling

### Response Struct

```go
type Response struct {
    Data       interface{}       // Response data (parsed JSON or string)
    Status     int               // HTTP status code
    StatusText string            // HTTP status text
    Headers    map[string]string // Response headers
    Config     *Request          // Original request config
}
```

### Response Examples

```go
resp, err := httpx.Get("https://api.example.com/users")
if err != nil {
    log.Fatal(err)
}

// Access response data
fmt.Printf("Status: %d %s\n", resp.Status, resp.StatusText)
fmt.Printf("Data: %+v\n", resp.Data)

// Access headers
contentType := resp.Headers["Content-Type"]
fmt.Printf("Content-Type: %s\n", contentType)

// Parse JSON response
if userData, ok := resp.Data.(map[string]interface{}); ok {
    name := userData["name"].(string)
    email := userData["email"].(string)
    fmt.Printf("User: %s (%s)\n", name, email)
}

// Handle array response
if users, ok := resp.Data.([]interface{}); ok {
    fmt.Printf("Found %d users\n", len(users))
    for i, user := range users {
        if userMap, ok := user.(map[string]interface{}); ok {
            fmt.Printf("User %d: %s\n", i+1, userMap["name"])
        }
    }
}
```

## Error Handling

### Error Types

```go
type Error struct {
    Message  string        // Error message
    Code     string        // Error code
    Config   *Request      // Request configuration
    Request  *http.Request // Original HTTP request
    Response *Response     // Response (if available)
}
```

### Error Handling Examples

```go
resp, err := httpx.Get("https://api.example.com/users")
if err != nil {
    if httpxErr, ok := err.(*httpx.Error); ok {
        switch httpxErr.Code {
        case "HTTP_ERROR":
            fmt.Printf("HTTP Error: %d - %s\n", 
                httpxErr.Response.Status, 
                httpxErr.Response.StatusText)
            
            // Handle specific HTTP status codes
            switch httpxErr.Response.Status {
            case 401:
                fmt.Println("Unauthorized - check your authentication")
            case 403:
                fmt.Println("Forbidden - check your permissions")
            case 404:
                fmt.Println("Resource not found")
            case 500:
                fmt.Println("Server error")
            }
            
        case "NETWORK_ERROR":
            fmt.Printf("Network Error: %s\n", httpxErr.Message)
            
        case "JSON_MARSHAL_ERROR":
            fmt.Printf("JSON Marshal Error: %s\n", httpxErr.Message)
            
        case "REQUEST_CREATION_ERROR":
            fmt.Printf("Request Creation Error: %s\n", httpxErr.Message)
            
        case "RESPONSE_READ_ERROR":
            fmt.Printf("Response Read Error: %s\n", httpxErr.Message)
            
        default:
            fmt.Printf("Unknown Error: %s\n", httpxErr.Message)
        }
    } else {
        fmt.Printf("Unexpected Error: %v\n", err)
    }
    return
}
```

### Custom Error Handler

```go
func handleHttpError(err error) {
    if httpxErr, ok := err.(*httpx.Error); ok {
        switch httpxErr.Code {
        case "HTTP_ERROR":
            if httpxErr.Response.Status >= 500 {
                // Server error - retry later
                fmt.Println("Server error, will retry later")
            } else if httpxErr.Response.Status == 401 {
                // Authentication error - refresh token
                refreshAuthToken()
            } else if httpxErr.Response.Status == 429 {
                // Rate limit - wait and retry
                time.Sleep(time.Second * 5)
            }
        case "NETWORK_ERROR":
            // Network error - check connection
            fmt.Println("Network error, check your connection")
        }
    }
}
```

## Interceptors

### Request Interceptors

```go
client := httpx.NewHttpX(nil)

// Authentication interceptor
client.interceptors.Request = append(client.interceptors.Request, func(req *httpx.Request) error {
    if req.Headers == nil {
        req.Headers = make(map[string]string)
    }
    req.Headers["Authorization"] = "Bearer " + getAuthToken()
    return nil
})

// Logging interceptor
client.interceptors.Request = append(client.interceptors.Request, func(req *httpx.Request) error {
    fmt.Printf("[REQUEST] %s %s\n", req.Method, req.URL)
    return nil
})

// Rate limiting interceptor
client.interceptors.Request = append(client.interceptors.Request, func(req *httpx.Request) error {
    // Implement rate limiting logic
    time.Sleep(time.Millisecond * 100) // 10 requests per second
    return nil
})
```

### Response Interceptors

```go
// Logging interceptor
client.interceptors.Response = append(client.interceptors.Response, func(resp *httpx.Response) error {
    fmt.Printf("[RESPONSE] %s %s - %d\n", 
        resp.Config.Method, 
        resp.Config.URL, 
        resp.Status)
    return nil
})

// Error handling interceptor
client.interceptors.Response = append(client.interceptors.Response, func(resp *httpx.Response) error {
    if resp.Status >= 400 {
        fmt.Printf("Request failed: %d %s\n", resp.Status, resp.StatusText)
    }
    return nil
})

// Data transformation interceptor
client.interceptors.Response = append(client.interceptors.Response, func(resp *httpx.Response) error {
    // Transform response data if needed
    if userData, ok := resp.Data.(map[string]interface{}); ok {
        // Add computed fields
        userData["fullName"] = userData["firstName"].(string) + " " + userData["lastName"].(string)
        resp.Data = userData
    }
    return nil
})
```

### Multiple Interceptors

```go
client := httpx.NewHttpX(nil)

// Add multiple request interceptors
client.interceptors.Request = append(client.interceptors.Request,
    // Authentication
    func(req *httpx.Request) error {
        if req.Headers == nil {
            req.Headers = make(map[string]string)
        }
        req.Headers["Authorization"] = "Bearer " + getAuthToken()
        return nil
    },
    // Logging
    func(req *httpx.Request) error {
        fmt.Printf("[%s] %s\n", req.Method, req.URL)
        return nil
    },
    // Rate limiting
    func(req *httpx.Request) error {
        time.Sleep(time.Millisecond * 50)
        return nil
    },
)

// Add multiple response interceptors
client.interceptors.Response = append(client.interceptors.Response,
    // Logging
    func(resp *httpx.Response) error {
        fmt.Printf("[%d] %s\n", resp.Status, resp.StatusText)
        return nil
    },
    // Error handling
    func(resp *httpx.Response) error {
        if resp.Status >= 400 {
            fmt.Printf("Error: %d %s\n", resp.Status, resp.StatusText)
        }
        return nil
    },
)
```

## Advanced Features

### Custom Transport

```go
import (
    "crypto/tls"
    "net/http"
    "time"
)

// Create custom transport
transport := &http.Transport{
    TLSClientConfig: &tls.Config{
        InsecureSkipVerify: true, // For testing only
    },
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}

// Create HTTP client with custom transport
httpClient := &http.Client{
    Transport: transport,
    Timeout:   30 * time.Second,
}

// Use with go-httpx (you would need to modify the library to support this)
```

### URL Building

```go
client := httpx.NewHttpX(&httpx.Config{
    BaseURL: "https://api.example.com",
})

// These will be combined with the base URL
resp1, _ := client.Get("/users")           // https://api.example.com/users
resp2, _ := client.Get("/posts")           // https://api.example.com/posts
resp3, _ := client.Get("/users/1/posts")   // https://api.example.com/users/1/posts

// Full URLs override base URL
resp4, _ := client.Get("https://other-api.com/data") // https://other-api.com/data
```

### Query Parameters

```go
// Single request with parameters
resp, err := httpx.Get("https://api.example.com/users", &httpx.Request{
    Params: map[string]string{
        "page":     "1",
        "limit":    "10",
        "sort":     "name",
        "filter":   "active",
        "include":  "profile,settings",
    },
})
// Results in: https://api.example.com/users?page=1&limit=10&sort=name&filter=active&include=profile,settings

// Multiple requests with different parameters
users, _ := httpx.Get("https://api.example.com/users", &httpx.Request{
    Params: map[string]string{"page": "1", "limit": "10"},
})

posts, _ := httpx.Get("https://api.example.com/posts", &httpx.Request{
    Params: map[string]string{"page": "2", "limit": "20"},
})
```

## Performance Optimization

### Connection Pooling

```go
config := &httpx.Config{
    KeepAlive:           true,
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
    KeepAliveTimeout:    30 * time.Second,
}

client := httpx.NewHttpX(config)

// Reuse the same client for multiple requests
for i := 0; i < 100; i++ {
    resp, err := client.Get(fmt.Sprintf("/users/%d", i))
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    }
}
```

### Timeout Configuration

```go
config := &httpx.Config{
    Timeout:              30 * time.Second,  // Overall request timeout
    TLSHandshakeTimeout:  10 * time.Second,  // TLS handshake timeout
    ResponseHeaderTimeout: 30 * time.Second,  // Response header timeout
}

client := httpx.NewHttpX(config)

// Per-request timeout
resp, err := client.Get("/slow-endpoint", &httpx.Request{
    Timeout: 60 * time.Second, // Override default timeout
})
```

### Compression

```go
config := &httpx.Config{
    DisableCompression: false, // Enable gzip compression (default)
}

client := httpx.NewHttpX(config)
```

## Common Patterns

### API Client Pattern

```go
type APIClient struct {
    client *httpx.HttpX
}

func NewAPIClient(baseURL, token string) *APIClient {
    config := &httpx.Config{
        BaseURL: baseURL,
        Headers: map[string]string{
            "Authorization": "Bearer " + token,
            "Content-Type":  "application/json",
        },
        Timeout: 30 * time.Second,
    }
    
    client := httpx.NewHttpX(config)
    
    // Add interceptors
    client.interceptors.Request = append(client.interceptors.Request, func(req *httpx.Request) error {
        fmt.Printf("Making request: %s %s\n", req.Method, req.URL)
        return nil
    })
    
    return &APIClient{client: client}
}

func (api *APIClient) GetUsers(page, limit int) ([]User, error) {
    resp, err := api.client.Get("/users", &httpx.Request{
        Params: map[string]string{
            "page":  strconv.Itoa(page),
            "limit": strconv.Itoa(limit),
        },
    })
    
    if err != nil {
        return nil, err
    }
    
    // Parse response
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

func (api *APIClient) CreateUser(user User) error {
    resp, err := api.client.Post("/users", user)
    if err != nil {
        return err
    }
    
    fmt.Printf("Created user with status: %d\n", resp.Status)
    return nil
}
```

### Retry Pattern

```go
func retryRequest(fn func() (*httpx.Response, error), maxRetries int) (*httpx.Response, error) {
    var lastErr error
    
    for i := 0; i < maxRetries; i++ {
        resp, err := fn()
        if err == nil {
            return resp, nil
        }
        
        lastErr = err
        
        // Check if it's a retryable error
        if httpxErr, ok := err.(*httpx.Error); ok {
            if httpxErr.Code == "NETWORK_ERROR" || 
               (httpxErr.Code == "HTTP_ERROR" && httpxErr.Response.Status >= 500) {
                // Wait before retry
                time.Sleep(time.Second * time.Duration(i+1))
                continue
            }
        }
        
        // Non-retryable error
        break
    }
    
    return nil, lastErr
}

// Usage
resp, err := retryRequest(func() (*httpx.Response, error) {
    return httpx.Get("https://api.example.com/users")
}, 3)
```

### Batch Request Pattern

```go
func batchRequests(urls []string) ([]*httpx.Response, error) {
    var responses []*httpx.Response
    var errors []error
    
    // Use goroutines for concurrent requests
    ch := make(chan struct {
        resp *httpx.Response
        err  error
        idx  int
    }, len(urls))
    
    for i, url := range urls {
        go func(idx int, u string) {
            resp, err := httpx.Get(u)
            ch <- struct {
                resp *httpx.Response
                err  error
                idx  int
            }{resp, err, idx}
        }(i, url)
    }
    
    // Collect results
    results := make([]*httpx.Response, len(urls))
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

// Usage
urls := []string{
    "https://api.example.com/users",
    "https://api.example.com/posts",
    "https://api.example.com/comments",
}

responses, err := batchRequests(urls)
if err != nil {
    log.Printf("Batch request failed: %v", err)
} else {
    for i, resp := range responses {
        fmt.Printf("Response %d: %d\n", i, resp.Status)
    }
}
```

This comprehensive usage guide covers all the major features and patterns for using go-httpx effectively in your Go applications. 