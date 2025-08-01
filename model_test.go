package gohttpx

import (
	"net/http"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	config := &Config{
		BaseURL:      "https://api.example.com",
		Timeout:      30 * time.Second,
		MaxRedirects: 5,
		Headers: map[string]string{
			"Authorization": "Bearer token",
			"Content-Type":  "application/json",
		},
		KeepAlive:             true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		KeepAliveTimeout:      30 * time.Second,
		DisableCompression:    false,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}

	if config.BaseURL != "https://api.example.com" {
		t.Errorf("Expected BaseURL to be 'https://api.example.com', got %s", config.BaseURL)
	}

	if config.Timeout != 30*time.Second {
		t.Errorf("Expected Timeout to be 30s, got %v", config.Timeout)
	}

	if config.MaxRedirects != 5 {
		t.Errorf("Expected MaxRedirects to be 5, got %d", config.MaxRedirects)
	}

	if len(config.Headers) != 2 {
		t.Errorf("Expected 2 headers, got %d", len(config.Headers))
	}

	if !config.KeepAlive {
		t.Error("Expected KeepAlive to be true")
	}

	if config.MaxIdleConns != 100 {
		t.Errorf("Expected MaxIdleConns to be 100, got %d", config.MaxIdleConns)
	}
}

func TestRequest(t *testing.T) {
	request := &Request{
		Method:  "POST",
		URL:     "https://api.example.com/users",
		Headers: map[string]string{"Authorization": "Bearer token"},
		Data:    map[string]interface{}{"name": "John Doe"},
		Params:  map[string]string{"page": "1"},
		Timeout: 10 * time.Second,
	}

	if request.Method != "POST" {
		t.Errorf("Expected Method to be 'POST', got %s", request.Method)
	}

	if request.URL != "https://api.example.com/users" {
		t.Errorf("Expected URL to be 'https://api.example.com/users', got %s", request.URL)
	}

	if len(request.Headers) != 1 {
		t.Errorf("Expected 1 header, got %d", len(request.Headers))
	}

	if request.Timeout != 10*time.Second {
		t.Errorf("Expected Timeout to be 10s, got %v", request.Timeout)
	}
}

func TestResponse(t *testing.T) {
	request := &Request{Method: "GET", URL: "https://api.example.com/users"}

	response := &Response{
		Data:       map[string]interface{}{"id": 1, "name": "John Doe"},
		Status:     200,
		StatusText: "200 OK",
		Headers:    map[string]string{"Content-Type": "application/json"},
		Config:     request,
	}

	if response.Status != 200 {
		t.Errorf("Expected Status to be 200, got %d", response.Status)
	}

	if response.StatusText != "200 OK" {
		t.Errorf("Expected StatusText to be '200 OK', got %s", response.StatusText)
	}

	if len(response.Headers) != 1 {
		t.Errorf("Expected 1 header, got %d", len(response.Headers))
	}

	if response.Config != request {
		t.Error("Expected Config to match the original request")
	}
}

func TestError(t *testing.T) {
	request := &Request{Method: "GET", URL: "https://api.example.com/users"}
	response := &Response{Status: 404, StatusText: "404 Not Found"}

	httpReq, _ := http.NewRequest("GET", "https://api.example.com/users", nil)

	err := &Error{
		Message:  "Request failed with status code 404",
		Code:     "HTTP_ERROR",
		Config:   request,
		Request:  httpReq,
		Response: response,
	}

	if err.Message != "Request failed with status code 404" {
		t.Errorf(
			"Expected Message to be 'Request failed with status code 404', got %s",
			err.Message,
		)
	}

	if err.Code != "HTTP_ERROR" {
		t.Errorf("Expected Code to be 'HTTP_ERROR', got %s", err.Code)
	}

	if err.Config != request {
		t.Error("Expected Config to match the original request")
	}

	if err.Response != response {
		t.Error("Expected Response to match the error response")
	}
}

func TestError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *Error
		expected string
	}{
		{
			name: "with response",
			err: &Error{
				Message: "Custom error message",
				Response: &Response{
					Status: 404,
				},
			},
			expected: "Request failed with status code 404",
		},
		{
			name: "without response",
			err: &Error{
				Message: "Custom error message",
			},
			expected: "Custom error message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Error()
			if result != tt.expected {
				t.Errorf("Error() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInterceptorsStruct(t *testing.T) {
	interceptors := &Interceptors{
		Request:  []RequestInterceptor{},
		Response: []ResponseInterceptor{},
	}

	if interceptors.Request == nil {
		t.Error("Expected Request interceptors to be initialized")
	}

	if interceptors.Response == nil {
		t.Error("Expected Response interceptors to be initialized")
	}
}

func TestRequestInterceptor(t *testing.T) {
	request := &Request{
		Method: "GET",
		URL:    "https://api.example.com/users",
	}

	interceptor := func(req *Request) error {
		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}
		req.Headers["Authorization"] = "Bearer token"
		return nil
	}

	err := interceptor(request)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if request.Headers["Authorization"] != "Bearer token" {
		t.Error("Expected Authorization header to be set")
	}
}

func TestResponseInterceptor(t *testing.T) {
	response := &Response{
		Status: 200,
		Data:   map[string]interface{}{"id": 1},
	}

	interceptor := func(resp *Response) error {
		if respData, ok := resp.Data.(map[string]interface{}); ok {
			respData["processed"] = true
			resp.Data = respData
		}
		return nil
	}

	err := interceptor(response)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if respData, ok := response.Data.(map[string]interface{}); ok {
		if respData["processed"] != true {
			t.Error("Expected processed flag to be set")
		}
	} else {
		t.Error("Expected response data to be map[string]interface{}")
	}
}

func TestRequestWithNilData(t *testing.T) {
	request := &Request{
		Method: "GET",
		URL:    "https://api.example.com/users",
		Data:   nil,
	}

	if request.Data != nil {
		t.Error("Expected Data to be nil")
	}
}

func TestResponseWithNilData(t *testing.T) {
	response := &Response{
		Status: 204,
		Data:   nil,
	}

	if response.Data != nil {
		t.Error("Expected Data to be nil")
	}
}

func TestConfigWithNilHeaders(t *testing.T) {
	config := &Config{
		BaseURL: "https://api.example.com",
		Headers: nil,
	}

	if config.Headers != nil {
		t.Error("Expected Headers to be nil")
	}
}

func TestRequestWithNilHeaders(t *testing.T) {
	request := &Request{
		Method:  "GET",
		URL:     "https://api.example.com/users",
		Headers: nil,
	}

	if request.Headers != nil {
		t.Error("Expected Headers to be nil")
	}
}

func TestRequestWithNilParams(t *testing.T) {
	request := &Request{
		Method: "GET",
		URL:    "https://api.example.com/users",
		Params: nil,
	}

	if request.Params != nil {
		t.Error("Expected Params to be nil")
	}
}

func TestResponseWithNilHeaders(t *testing.T) {
	response := &Response{
		Status:  200,
		Headers: nil,
	}

	if response.Headers != nil {
		t.Error("Expected Headers to be nil")
	}
}

func TestConfigWithZeroValues(t *testing.T) {
	config := &Config{
		BaseURL:               "",
		Timeout:               0,
		MaxRedirects:          0,
		Headers:               nil,
		KeepAlive:             false,
		MaxIdleConns:          0,
		MaxIdleConnsPerHost:   0,
		MaxConnsPerHost:       0,
		IdleConnTimeout:       0,
		KeepAliveTimeout:      0,
		DisableCompression:    false,
		TLSHandshakeTimeout:   0,
		ResponseHeaderTimeout: 0,
	}

	if config.BaseURL != "" {
		t.Error("Expected BaseURL to be empty")
	}

	if config.Timeout != 0 {
		t.Error("Expected Timeout to be 0")
	}

	if config.MaxRedirects != 0 {
		t.Error("Expected MaxRedirects to be 0")
	}

	if config.Headers != nil {
		t.Error("Expected Headers to be nil")
	}

	if config.KeepAlive {
		t.Error("Expected KeepAlive to be false")
	}

	if config.MaxIdleConns != 0 {
		t.Error("Expected MaxIdleConns to be 0")
	}

	if config.MaxIdleConnsPerHost != 0 {
		t.Error("Expected MaxIdleConnsPerHost to be 0")
	}

	if config.MaxConnsPerHost != 0 {
		t.Error("Expected MaxConnsPerHost to be 0")
	}

	if config.IdleConnTimeout != 0 {
		t.Error("Expected IdleConnTimeout to be 0")
	}

	if config.KeepAliveTimeout != 0 {
		t.Error("Expected KeepAliveTimeout to be 0")
	}

	if config.DisableCompression {
		t.Error("Expected DisableCompression to be false")
	}

	if config.TLSHandshakeTimeout != 0 {
		t.Error("Expected TLSHandshakeTimeout to be 0")
	}

	if config.ResponseHeaderTimeout != 0 {
		t.Error("Expected ResponseHeaderTimeout to be 0")
	}
}
