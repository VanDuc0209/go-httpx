package gohttpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/vanduc0209/go-httpx/util"
)

const (
	GET    = "GET"
	POST   = "POST"
	PUT    = "PUT"
	DELETE = "DELETE"
	PATCH  = "PATCH"
)

type HttpX struct {
	baseURL      string
	timeout      time.Duration
	headers      map[string]string
	Interceptors *Interceptors
	client       *http.Client
}

func NewHttpX(config *Config) *HttpX {
	if config == nil {
		config = &Config{}
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	if config.KeepAlive {
		httpClient.Transport = &http.Transport{
			// Keep-Alive settings
			DisableKeepAlives:   false,
			MaxIdleConns:        util.GetIntOrDefault(config.MaxIdleConns, 100),
			MaxIdleConnsPerHost: util.GetIntOrDefault(config.MaxIdleConnsPerHost, 10),
			MaxConnsPerHost:     util.GetIntOrDefault(config.MaxConnsPerHost, 0),
			IdleConnTimeout: util.GetDurationOrDefault(
				config.IdleConnTimeout,
				90*time.Second,
			),

			// Additional transport settings
			DisableCompression: config.DisableCompression,
			TLSHandshakeTimeout: util.GetDurationOrDefault(
				config.TLSHandshakeTimeout,
				10*time.Second,
			),
			ResponseHeaderTimeout: util.GetDurationOrDefault(
				config.ResponseHeaderTimeout,
				30*time.Second,
			),

			// Keep-alive timeout for TCP connections
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: util.GetDurationOrDefault(config.KeepAliveTimeout, 30*time.Second),
			}).DialContext,
		}
	}

	httpX := &HttpX{
		baseURL:      config.BaseURL,
		timeout:      config.Timeout,
		headers:      make(map[string]string),
		Interceptors: &Interceptors{},
		client:       httpClient,
	}

	if config.Headers != nil {
		maps.Copy(httpX.headers, config.Headers)
	}

	if config.Timeout > 0 {
		httpX.timeout = config.Timeout
	} else {
		httpX.timeout = 30 * time.Second // Default timeout
	}

	// Handle redirects
	if config.MaxRedirects > 0 {
		httpX.client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= config.MaxRedirects {
				return fmt.Errorf("stopped after %d redirects", config.MaxRedirects)
			}
			return nil
		}
	}

	return httpX
}

// Default client instance
var defaultClient = NewHttpX(nil)

// Client methods
func (h *HttpX) Get(url string, config ...*Request) (*Response, error) {
	req := &Request{Method: "GET", URL: url}
	if len(config) > 0 && config[0] != nil {
		mergeConfig(req, config[0])
	}
	return h.doRequest(req)
}

// HTTP method functions
func Get(url string, config ...*Request) (*Response, error) {
	return defaultClient.Get(url, config...)
}

func Post(url string, data any, config ...*Request) (*Response, error) {
	return defaultClient.Post(url, data, config...)
}

func Put(url string, data any, config ...*Request) (*Response, error) {
	return defaultClient.Put(url, data, config...)
}

func Delete(url string, config ...*Request) (*Response, error) {
	return defaultClient.Delete(url, config...)
}

func Patch(url string, data any, config ...*Request) (*Response, error) {
	return defaultClient.Patch(url, data, config...)
}

func (h *HttpX) Post(
	url string,
	data any,
	config ...*Request,
) (*Response, error) {
	req := &Request{Method: "POST", URL: url, Data: data}
	if len(config) > 0 && config[0] != nil {
		mergeConfig(req, config[0])
	}
	return h.doRequest(req)
}

func (h *HttpX) Put(
	url string,
	data any,
	config ...*Request,
) (*Response, error) {
	req := &Request{Method: "PUT", URL: url, Data: data}
	if len(config) > 0 && config[0] != nil {
		mergeConfig(req, config[0])
	}
	return h.doRequest(req)
}

func (h *HttpX) Delete(url string, config ...*Request) (*Response, error) {
	req := &Request{Method: "DELETE", URL: url}
	if len(config) > 0 && config[0] != nil {
		mergeConfig(req, config[0])
	}
	return h.doRequest(req)
}

func (h *HttpX) Patch(
	url string,
	data any,
	config ...*Request,
) (*Response, error) {
	req := &Request{Method: "PATCH", URL: url, Data: data}
	if len(config) > 0 && config[0] != nil {
		mergeConfig(req, config[0])
	}
	return h.doRequest(req)
}

// Generic request method
func (h *HttpX) Request(config *Request) (*Response, error) {
	return h.doRequest(config)
}

// func Request(config *Request) (*Response, error) {
// 	return defaultClient.Request(config)
// }

// Internal request handler
func (h *HttpX) doRequest(config *Request) (*Response, error) {
	// Apply request interceptors
	for _, interceptor := range h.Interceptors.Request {
		if err := interceptor(config); err != nil {
			return nil, err
		}
	}

	// Build URL
	fullURL := h.buildURL(config.URL, config.Params)

	// Prepare request body
	var body io.Reader
	var contentType string

	if config.Data != nil {
		switch data := config.Data.(type) {
		case string:
			body = strings.NewReader(data)
			contentType = "text/plain"
		case []byte:
			body = bytes.NewReader(data)
			contentType = "application/octet-stream"
		default:
			jsonData, err := json.Marshal(data)
			if err != nil {
				return nil, &Error{Message: "Failed to marshal request data", Code: "JSON_MARSHAL_ERROR"}
			}
			body = bytes.NewReader(jsonData)
			contentType = "application/json"
		}
	}

	// Create HTTP request
	ctx := context.Background()
	if config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, config.Timeout)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(ctx, config.Method, fullURL, body)
	if err != nil {
		return nil, &Error{Message: err.Error(), Code: "REQUEST_CREATION_ERROR"}
	}

	// Set headers
	h.setHeaders(httpReq, config, contentType)

	// Make request
	httpResp, err := h.client.Do(httpReq)
	if err != nil {
		return nil, &Error{Message: err.Error(), Code: "NETWORK_ERROR", Request: httpReq}
	}
	defer httpResp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, &Error{Message: err.Error(), Code: "RESPONSE_READ_ERROR"}
	}

	// Parse response data
	var responseData any
	if len(respBody) > 0 {
		contentType := httpResp.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/json") {
			if err := json.Unmarshal(respBody, &responseData); err != nil {
				responseData = string(respBody)
			}
		} else {
			responseData = string(respBody)
		}
	}

	// Build response headers map
	responseHeaders := make(map[string]string)
	for key, values := range httpResp.Header {
		if len(values) > 0 {
			responseHeaders[key] = values[0]
		}
	}

	response := &Response{
		Data:       responseData,
		Status:     httpResp.StatusCode,
		StatusText: httpResp.Status,
		Headers:    responseHeaders,
		Config:     config,
	}

	// Check for HTTP errors
	if httpResp.StatusCode >= 400 {
		return response, &Error{
			Message:  fmt.Sprintf("Request failed with status code %d", httpResp.StatusCode),
			Code:     "HTTP_ERROR",
			Config:   config,
			Request:  httpReq,
			Response: response,
		}
	}

	// Apply response interceptors
	for _, interceptor := range h.Interceptors.Response {
		if err := interceptor(response); err != nil {
			return response, err
		}
	}

	return response, nil
}

// Helper methods
func (h *HttpX) buildURL(path string, params map[string]string) string {
	fullURL := path
	if h.baseURL != "" && !strings.HasPrefix(path, "http") {
		fullURL = strings.TrimSuffix(h.baseURL, "/") + "/" + strings.TrimPrefix(path, "/")
	}

	if len(params) > 0 {
		u, err := url.Parse(fullURL)
		if err == nil {
			q := u.Query()
			for key, value := range params {
				q.Set(key, value)
			}
			u.RawQuery = q.Encode()
			fullURL = u.String()
		}
	}

	return fullURL
}

func (h *HttpX) setHeaders(req *http.Request, config *Request, contentType string) {
	// Set default headers
	for key, value := range h.headers {
		req.Header.Set(key, value)
	}

	// Set content type if not already set
	if contentType != "" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", contentType)
	}

	// Set config headers
	if config.Headers != nil {
		for key, value := range config.Headers {
			req.Header.Set(key, value)
		}
	}
}

func mergeConfig(target, source *Request) {
	if source.Headers != nil {
		if target.Headers == nil {
			target.Headers = make(map[string]string)
		}
		for k, v := range source.Headers {
			target.Headers[k] = v
		}
	}
	if source.Params != nil {
		if target.Params == nil {
			target.Params = make(map[string]string)
		}
		for k, v := range source.Params {
			target.Params[k] = v
		}
	}
	if source.Timeout > 0 {
		target.Timeout = source.Timeout
	}
}

// Utility functions for common use cases
func (h *HttpX) SetBaseURL(baseURL string) {
	h.baseURL = baseURL
}

func (h *HttpX) SetTimeout(timeout time.Duration) {
	h.timeout = timeout
	h.client.Timeout = timeout
}

func (h *HttpX) SetDefaultHeader(key, value string) {
	h.headers[key] = value
}

func (h *HttpX) SetDefaultHeaders(headers map[string]string) {
	for k, v := range headers {
		h.headers[k] = v
	}
}
