package gohttpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewHttpX(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		want   *HttpX
	}{
		{
			name:   "nil config",
			config: nil,
			want: &HttpX{
				timeout:      30 * time.Second,
				headers:      make(map[string]string),
				Interceptors: &Interceptors{},
			},
		},
		{
			name: "with config",
			config: &Config{
				BaseURL: "https://api.example.com",
				Timeout: 60 * time.Second,
				Headers: map[string]string{
					"Authorization": "Bearer token",
				},
				KeepAlive: true,
			},
			want: &HttpX{
				baseURL:      "https://api.example.com",
				timeout:      60 * time.Second,
				headers:      map[string]string{"Authorization": "Bearer token"},
				Interceptors: &Interceptors{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewHttpX(tt.config)

			if got.baseURL != tt.want.baseURL {
				t.Errorf("NewHttpX() baseURL = %v, want %v", got.baseURL, tt.want.baseURL)
			}
			if got.timeout != tt.want.timeout {
				t.Errorf("NewHttpX() timeout = %v, want %v", got.timeout, tt.want.timeout)
			}
			if len(got.headers) != len(tt.want.headers) {
				t.Errorf(
					"NewHttpX() headers length = %v, want %v",
					len(got.headers),
					len(tt.want.headers),
				)
			}
			if got.Interceptors == nil {
				t.Error("NewHttpX() interceptors should not be nil")
			}
		})
	}
}

func TestHttpX_Get(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	client := NewHttpX(nil)

	tests := []struct {
		name    string
		url     string
		config  *Request
		wantErr bool
	}{
		{
			name:    "simple get",
			url:     server.URL,
			config:  nil,
			wantErr: false,
		},
		{
			name: "get with params",
			url:  server.URL,
			config: &Request{
				Params: map[string]string{
					"page":  "1",
					"limit": "10",
				},
			},
			wantErr: false,
		},
		{
			name: "get with headers",
			url:  server.URL,
			config: &Request{
				Headers: map[string]string{
					"Authorization": "Bearer token",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Get(tt.url, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("HttpX.Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && resp == nil {
				t.Error("HttpX.Get() response should not be nil")
			}
			if !tt.wantErr && resp.Status != http.StatusOK {
				t.Errorf("HttpX.Get() status = %v, want %v", resp.Status, http.StatusOK)
			}
		})
	}
}

func TestHttpX_Post(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1, "name": "test"}`))
	}))
	defer server.Close()

	client := NewHttpX(nil)

	tests := []struct {
		name    string
		url     string
		data    interface{}
		config  *Request
		wantErr bool
	}{
		{
			name:    "post with json",
			url:     server.URL,
			data:    map[string]interface{}{"name": "test"},
			config:  nil,
			wantErr: false,
		},
		{
			name: "post with string",
			url:  server.URL,
			data: "test data",
			config: &Request{
				Headers: map[string]string{
					"Content-Type": "text/plain",
				},
			},
			wantErr: false,
		},
		{
			name:    "post with bytes",
			url:     server.URL,
			data:    []byte("test bytes"),
			config:  nil,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := client.Post(tt.url, tt.data, tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("HttpX.Post() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && resp == nil {
				t.Error("HttpX.Post() response should not be nil")
			}
			if !tt.wantErr && resp.Status != http.StatusCreated {
				t.Errorf("HttpX.Post() status = %v, want %v", resp.Status, http.StatusCreated)
			}
		})
	}
}

func TestHttpX_buildURL(t *testing.T) {
	client := NewHttpX(&Config{
		BaseURL: "https://api.example.com",
	})

	tests := []struct {
		name   string
		path   string
		params map[string]string
		want   string
	}{
		{
			name:   "simple path",
			path:   "/users",
			params: nil,
			want:   "https://api.example.com/users",
		},
		{
			name: "path with params",
			path: "/users",
			params: map[string]string{
				"page":  "1",
				"limit": "10",
			},
			want: "https://api.example.com/users?limit=10&page=1",
		},
		{
			name:   "full url",
			path:   "https://other-api.com/data",
			params: nil,
			want:   "https://other-api.com/data",
		},
		{
			name: "full url with params",
			path: "https://other-api.com/data",
			params: map[string]string{
				"key": "value",
			},
			want: "https://other-api.com/data?key=value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.buildURL(tt.path, tt.params)
			if got != tt.want {
				t.Errorf("HttpX.buildURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHttpX_SetBaseURL(t *testing.T) {
	client := NewHttpX(nil)

	baseURL := "https://api.example.com"
	client.SetBaseURL(baseURL)

	if client.baseURL != baseURL {
		t.Errorf("SetBaseURL() = %v, want %v", client.baseURL, baseURL)
	}
}

func TestHttpX_SetTimeout(t *testing.T) {
	client := NewHttpX(nil)

	timeout := 60 * time.Second
	client.SetTimeout(timeout)

	if client.timeout != timeout {
		t.Errorf("SetTimeout() = %v, want %v", client.timeout, timeout)
	}
	if client.client.Timeout != timeout {
		t.Errorf("SetTimeout() client timeout = %v, want %v", client.client.Timeout, timeout)
	}
}

func TestHttpX_SetDefaultHeader(t *testing.T) {
	client := NewHttpX(nil)

	key := "Authorization"
	value := "Bearer token"
	client.SetDefaultHeader(key, value)

	if client.headers[key] != value {
		t.Errorf("SetDefaultHeader() = %v, want %v", client.headers[key], value)
	}
}

func TestHttpX_SetDefaultHeaders(t *testing.T) {
	client := NewHttpX(nil)

	headers := map[string]string{
		"Authorization": "Bearer token",
		"Content-Type":  "application/json",
	}
	client.SetDefaultHeaders(headers)

	for key, value := range headers {
		if client.headers[key] != value {
			t.Errorf("SetDefaultHeaders() [%s] = %v, want %v", key, client.headers[key], value)
		}
	}
}

func TestPackageLevelFunctions(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	t.Run("Get", func(t *testing.T) {
		resp, err := Get(server.URL)
		if err != nil {
			t.Errorf("Get() error = %v", err)
		}
		if resp.Status != http.StatusOK {
			t.Errorf("Get() status = %v, want %v", resp.Status, http.StatusOK)
		}
	})

	t.Run("Post", func(t *testing.T) {
		data := map[string]interface{}{"name": "test"}
		resp, err := Post(server.URL, data)
		if err != nil {
			t.Errorf("Post() error = %v", err)
		}
		if resp.Status != http.StatusOK {
			t.Errorf("Post() status = %v, want %v", resp.Status, http.StatusOK)
		}
	})

	t.Run("Put", func(t *testing.T) {
		data := map[string]interface{}{"name": "test"}
		resp, err := Put(server.URL, data)
		if err != nil {
			t.Errorf("Put() error = %v", err)
		}
		if resp.Status != http.StatusOK {
			t.Errorf("Put() status = %v, want %v", resp.Status, http.StatusOK)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		resp, err := Delete(server.URL)
		if err != nil {
			t.Errorf("Delete() error = %v", err)
		}
		if resp.Status != http.StatusOK {
			t.Errorf("Delete() status = %v, want %v", resp.Status, http.StatusOK)
		}
	})

	t.Run("Patch", func(t *testing.T) {
		data := map[string]interface{}{"name": "test"}
		resp, err := Patch(server.URL, data)
		if err != nil {
			t.Errorf("Patch() error = %v", err)
		}
		if resp.Status != http.StatusOK {
			t.Errorf("Patch() status = %v, want %v", resp.Status, http.StatusOK)
		}
	})
}

func TestErrorHandling(t *testing.T) {
	t.Run("network error", func(t *testing.T) {
		// Use a URL that will definitely cause a network error
		resp, err := Get("http://localhost:99999")
		if err == nil {
			t.Error("Expected error for invalid URL")
		}
		if resp != nil {
			t.Error("Expected nil response for error")
		}
	})

	t.Run("http error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		resp, err := Get(server.URL)
		if err == nil {
			t.Error("Expected error for 404 status")
		}
		if resp == nil {
			t.Error("Expected response even for HTTP error")
		}
		if resp.Status != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", resp.Status)
		}
	})
}

func TestInterceptors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	}))
	defer server.Close()

	client := NewHttpX(nil)

	requestCalled := false
	responseCalled := false

	// Add request interceptor
	client.Interceptors.Request = append(client.Interceptors.Request, func(req *Request) error {
		requestCalled = true
		return nil
	})

	// Add response interceptor
	client.Interceptors.Response = append(client.Interceptors.Response, func(resp *Response) error {
		responseCalled = true
		return nil
	})

	resp, err := client.Get(server.URL)
	if err != nil {
		t.Errorf("Get() error = %v", err)
	}

	if !requestCalled {
		t.Error("Request interceptor was not called")
	}
	if !responseCalled {
		t.Error("Response interceptor was not called")
	}
	if resp.Status != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Status)
	}
}

func TestMergeConfig(t *testing.T) {
	target := &Request{
		Method: "GET",
		URL:    "https://api.example.com/users",
	}

	source := &Request{
		Headers: map[string]string{
			"Authorization": "Bearer token",
		},
		Params: map[string]string{
			"page": "1",
		},
		Timeout: 10 * time.Second,
	}

	mergeConfig(target, source)

	if target.Headers["Authorization"] != "Bearer token" {
		t.Error("Headers not merged correctly")
	}
	if target.Params["page"] != "1" {
		t.Error("Params not merged correctly")
	}
	if target.Timeout != 10*time.Second {
		t.Error("Timeout not merged correctly")
	}
}
