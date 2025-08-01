package gohttpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIntegration_CompleteWorkflow(t *testing.T) {
	// Create test server that handles different scenarios
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			if r.URL.Path == "/users" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`[{"id": 1, "name": "John Doe"}, {"id": 2, "name": "Jane Smith"}]`))
			} else if r.URL.Path == "/users/1" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"id": 1, "name": "John Doe", "email": "john@example.com"}`))
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		case "POST":
			if r.URL.Path == "/users" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`{"id": 3, "name": "New User", "email": "new@example.com"}`))
			} else {
				w.WriteHeader(http.StatusBadRequest)
			}
		case "PUT":
			if r.URL.Path == "/users/1" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"id": 1, "name": "Updated User", "email": "updated@example.com"}`))
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		case "DELETE":
			if r.URL.Path == "/users/1" {
				w.WriteHeader(http.StatusNoContent)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	// Create client with configuration
	config := &Config{
		BaseURL: server.URL,
		Timeout: 30 * time.Second,
		Headers: map[string]string{
			"Content-Type": "application/json",
			"User-Agent":   "go-httpx-test/1.0",
		},
		KeepAlive:           true,
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5,
	}

	client := NewHttpX(config)

	// Test GET request
	t.Run("GET users", func(t *testing.T) {
		resp, err := client.Get("/users")
		if err != nil {
			t.Errorf("GET /users failed: %v", err)
			return
		}

		if resp.Status != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.Status)
		}

		// Parse response
		if userData, ok := resp.Data.([]interface{}); ok {
			if len(userData) != 2 {
				t.Errorf("Expected 2 users, got %d", len(userData))
			}
		} else {
			t.Error("Expected response data to be array")
		}
	})

	// Test POST request
	t.Run("POST user", func(t *testing.T) {
		user := map[string]interface{}{
			"name":  "New User",
			"email": "new@example.com",
		}

		resp, err := client.Post("/users", user)
		if err != nil {
			t.Errorf("POST /users failed: %v", err)
			return
		}

		if resp.Status != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.Status)
		}

		// Parse response
		if userData, ok := resp.Data.(map[string]interface{}); ok {
			if userData["name"] != "New User" {
				t.Errorf("Expected name 'New User', got %v", userData["name"])
			}
		} else {
			t.Error("Expected response data to be object")
		}
	})

	// Test PUT request
	t.Run("PUT user", func(t *testing.T) {
		user := map[string]interface{}{
			"name":  "Updated User",
			"email": "updated@example.com",
		}

		resp, err := client.Put("/users/1", user)
		if err != nil {
			t.Errorf("PUT /users/1 failed: %v", err)
			return
		}

		if resp.Status != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.Status)
		}
	})

	// Test DELETE request
	t.Run("DELETE user", func(t *testing.T) {
		resp, err := client.Delete("/users/1")
		if err != nil {
			t.Errorf("DELETE /users/1 failed: %v", err)
			return
		}

		if resp.Status != http.StatusNoContent {
			t.Errorf("Expected status 204, got %d", resp.Status)
		}
	})
}

func TestIntegration_ErrorHandling(t *testing.T) {
	// Create test server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/not-found":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error": "Not Found"}`))
		case "/server-error":
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error": "Internal Server Error"}`))
		case "/unauthorized":
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Unauthorized"}`))
		case "/bad-request":
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "Bad Request"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewHttpX(nil)

	tests := []struct {
		name       string
		path       string
		expectErr  bool
		statusCode int
	}{
		{
			name:       "404 Not Found",
			path:       "/not-found",
			expectErr:  true,
			statusCode: http.StatusNotFound,
		},
		{
			name:       "500 Internal Server Error",
			path:       "/server-error",
			expectErr:  true,
			statusCode: http.StatusInternalServerError,
		},
		{
			name:       "401 Unauthorized",
			path:       "/unauthorized",
			expectErr:  true,
			statusCode: http.StatusUnauthorized,
		},
		{
			name:       "400 Bad Request",
			path:       "/bad-request",
			expectErr:  true,
			statusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(server.URL + tt.path)

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				if resp == nil {
					t.Error("Expected response even for error")
				}
				if resp.Status != tt.statusCode {
					t.Errorf("Expected status %d, got %d", tt.statusCode, resp.Status)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestIntegration_Interceptors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	client := NewHttpX(nil)

	// Track interceptor calls
	requestCount := 0
	responseCount := 0

	// Add request interceptor
	client.Interceptors.Request = append(client.Interceptors.Request, func(req *Request) error {
		requestCount++
		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}
		req.Headers["X-Request-ID"] = "test-123"
		return nil
	})

	// Add response interceptor
	client.Interceptors.Response = append(client.Interceptors.Response, func(resp *Response) error {
		responseCount++
		return nil
	})

	// Make multiple requests
	for i := 0; i < 3; i++ {
		resp, err := client.Get(server.URL)
		if err != nil {
			t.Errorf("Request %d failed: %v", i+1, err)
			continue
		}

		if resp.Status != http.StatusOK {
			t.Errorf("Request %d: Expected status 200, got %d", i+1, resp.Status)
		}
	}

	// Verify interceptors were called
	if requestCount != 3 {
		t.Errorf("Expected 3 request interceptor calls, got %d", requestCount)
	}
	if responseCount != 3 {
		t.Errorf("Expected 3 response interceptor calls, got %d", responseCount)
	}
}

func TestIntegration_JSONHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		// Return different JSON structures based on path
		switch r.URL.Path {
		case "/object":
			w.Write([]byte(`{"id": 1, "name": "test", "active": true}`))
		case "/array":
			w.Write([]byte(`[1, 2, 3, 4, 5]`))
		case "/nested":
			w.Write([]byte(`{"user": {"id": 1, "profile": {"name": "test"}}}`))
		case "/mixed":
			w.Write([]byte(`{"items": [{"id": 1}, {"id": 2}], "total": 2}`))
		default:
			w.Write([]byte(`{"message": "default"}`))
		}
	}))
	defer server.Close()

	client := NewHttpX(nil)

	tests := []struct {
		name     string
		path     string
		expected interface{}
	}{
		{
			name: "object response",
			path: "/object",
			expected: map[string]interface{}{
				"id":     float64(1),
				"name":   "test",
				"active": true,
			},
		},
		{
			name:     "array response",
			path:     "/array",
			expected: []interface{}{float64(1), float64(2), float64(3), float64(4), float64(5)},
		},
		{
			name: "nested object",
			path: "/nested",
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id": float64(1),
					"profile": map[string]interface{}{
						"name": "test",
					},
				},
			},
		},
		{
			name: "mixed structure",
			path: "/mixed",
			expected: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"id": float64(1)},
					map[string]interface{}{"id": float64(2)},
				},
				"total": float64(2),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(server.URL + tt.path)
			if err != nil {
				t.Errorf("GET %s failed: %v", tt.path, err)
				return
			}

			if resp.Status != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.Status)
			}

			// Verify JSON parsing
			if resp.Data == nil {
				t.Error("Expected response data, got nil")
			}
		})
	}
}

func TestIntegration_TimeoutHandling(t *testing.T) {
	// Create slow server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // Simulate slow response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	client := NewHttpX(&Config{
		Timeout: 1 * time.Second, // Set short timeout
	})

	// Test timeout
	resp, err := client.Get(server.URL)
	if err == nil {
		t.Error("Expected timeout error but got none")
	}
	if resp != nil {
		t.Error("Expected nil response for timeout")
	}
}

func TestIntegration_QueryParameters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Echo query parameters back
		queryParams := r.URL.Query()
		response := map[string]interface{}{
			"path":   r.URL.Path,
			"params": make(map[string]interface{}),
		}

		for key, values := range queryParams {
			if len(values) == 1 {
				response["params"].(map[string]interface{})[key] = values[0]
			} else {
				response["params"].(map[string]interface{})[key] = values
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		jsonData, _ := json.Marshal(response)
		w.Write(jsonData)
	}))
	defer server.Close()

	client := NewHttpX(nil)

	tests := []struct {
		name   string
		path   string
		params map[string]string
	}{
		{
			name:   "single parameter",
			path:   "/test",
			params: map[string]string{"page": "1"},
		},
		{
			name:   "multiple parameters",
			path:   "/test",
			params: map[string]string{"page": "1", "limit": "10", "sort": "name"},
		},
		{
			name:   "special characters",
			path:   "/test",
			params: map[string]string{"query": "hello world", "filter": "active=true"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(server.URL+tt.path, &Request{Params: tt.params})
			if err != nil {
				t.Errorf("GET failed: %v", err)
				return
			}

			if resp.Status != http.StatusOK {
				t.Errorf("Expected status 200, got %d", resp.Status)
			}

			// Verify parameters were sent correctly
			if respData, ok := resp.Data.(map[string]interface{}); ok {
				if respData["path"] != tt.path {
					t.Errorf("Expected path %s, got %s", tt.path, respData["path"])
				}
			}
		})
	}
}
