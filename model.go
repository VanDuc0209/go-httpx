package gohttpx

import (
	"fmt"
	"net/http"
	"time"
)

// Config represents client configuration
type Config struct {
	BaseURL      string            `json:"baseURL"`
	Timeout      time.Duration     `json:"timeout"`
	Headers      map[string]string `json:"headers"`
	MaxRedirects int               `json:"maxRedirects"`

	// Keep-Alive configuration
	KeepAlive           bool          `json:"keepAlive"`           // Enable/disable keep-alive
	MaxIdleConns        int           `json:"maxIdleConns"`        // Maximum idle connections
	MaxIdleConnsPerHost int           `json:"maxIdleConnsPerHost"` // Maximum idle connections per host
	MaxConnsPerHost     int           `json:"maxConnsPerHost"`     // Maximum connections per host
	IdleConnTimeout     time.Duration `json:"idleConnTimeout"`     // Idle connection timeout
	KeepAliveTimeout    time.Duration `json:"keepAliveTimeout"`    // Keep-alive timeout

	// Additional transport settings
	DisableCompression    bool          `json:"disableCompression"`    // Disable gzip compression
	TLSHandshakeTimeout   time.Duration `json:"tlsHandshakeTimeout"`   // TLS handshake timeout
	ResponseHeaderTimeout time.Duration `json:"responseHeaderTimeout"` // Response header timeout
}

// Error represents HTTP error
type Error struct {
	Message  string        `json:"message"`
	Code     string        `json:"code"`
	Config   *Request      `json:"config"`
	Request  *http.Request `json:"request"`
	Response *Response     `json:"response"`
}

func (e *Error) Error() string {
	if e.Response != nil {
		return fmt.Sprintf("Request failed with status code %d", e.Response.Status)
	}
	return e.Message
}

// Request represents HTTP request configuration
type Request struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Data    interface{}       `json:"data"`
	Params  map[string]string `json:"params"`
	Timeout time.Duration     `json:"timeout"`
}

// Response represents HTTP response
type Response struct {
	Data       interface{}       `json:"data"`
	Status     int               `json:"status"`
	StatusText string            `json:"statusText"`
	Headers    map[string]string `json:"headers"`
	Config     *Request          `json:"config"`
}

// Interceptors for request and response
type Interceptors struct {
	Request  []RequestInterceptor
	Response []ResponseInterceptor
}

type RequestInterceptor func(*Request) error
type ResponseInterceptor func(*Response) error
