package engine

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// Test Request parsing
func TestNewRequest(t *testing.T) {
	tests := []struct {
		name           string
		requestData    string
		expectedMethod string
		expectedURI    string
	}{
		{
			name:           "Simple GET request",
			requestData:    "GET /hello HTTP/1.1\r\nHost: localhost\r\n\r\n",
			expectedMethod: "GET",
			expectedURI:    "/hello",
		},
		{
			name:           "GET request with path",
			requestData:    "GET /users/123 HTTP/1.1\r\nHost: localhost\r\n\r\n",
			expectedMethod: "GET",
			expectedURI:    "/users/123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.requestData))
			req, err := NewRequest(reader)
			if err != nil {
				t.Fatalf("NewRequest failed: %v", err)
			}

			if req.Method != tt.expectedMethod {
				t.Errorf("Expected method %s, got %s", tt.expectedMethod, req.Method)
			}

			if req.URI != tt.expectedURI {
				t.Errorf("Expected URI %s, got %s", tt.expectedURI, req.URI)
			}
		})
	}
}

// Test Router functionality
func TestRouter(t *testing.T) {
	router := NewRouter()

	// Test adding routes
	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("test response")
	}

	router.Handle("GET", "/test", handler)
	router.Handle("GET", "/users/:id", handler)
	router.Handle("GET", "/static/*filepath", handler)

	// Test exact match
	matchedHandler, params := router.match("GET", "/test")
	if matchedHandler == nil {
		t.Error("Expected handler for /test, got nil")
	}
	if len(params) != 0 {
		t.Errorf("Expected no params for exact match, got %v", params)
	}

	// Test parameter match
	matchedHandler, params = router.match("GET", "/users/123")
	if matchedHandler == nil {
		t.Error("Expected handler for /users/123, got nil")
	}
	if params["id"] != "123" {
		t.Errorf("Expected param id=123, got %s", params["id"])
	}

	// Test wildcard match
	matchedHandler, params = router.match("GET", "/static/css/style.css")
	if matchedHandler == nil {
		t.Error("Expected handler for /static/css/style.css, got nil")
	}
	if params["filepath"] != "css/style.css" {
		t.Errorf("Expected filepath=css/style.css, got %s", params["filepath"])
	}

	// Test 404
	matchedHandler, _ = router.match("GET", "/nonexistent")
	if matchedHandler == nil {
		t.Error("Expected 404 handler, got nil")
	}
}

// Test Response functionality
func TestResponse(t *testing.T) {
	resp := NewResponse()

	// Test default values
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected default status code %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// Test setting headers
	resp.SetHeader("Content-Type", "application/json")
	if resp.Headers["Content-Type"] != "application/json" {
		t.Errorf("Expected Content-Type header to be application/json, got %s", resp.Headers["Content-Type"])
	}

	// Test setting body
	resp.Body = []byte("test body")
	if !bytes.Equal(resp.Body, []byte("test body")) {
		t.Errorf("Expected body to be 'test body', got %s", string(resp.Body))
	}
}

// Test middleware functionality
func TestMiddleware(t *testing.T) {
	router := NewRouter()

	// Create a test middleware that adds a header
	testMiddleware := func(next HandlerFunc) HandlerFunc {
		return func(req *Request, resp *Response) {
			resp.SetHeader("X-Test-Middleware", "applied")
			next(req, resp)
		}
	}

	router.Use(testMiddleware)

	// Add a simple handler
	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("handler response")
	}
	router.Handle("GET", "/test", handler)

	// Test that middleware is applied
	matchedHandler, _ := router.match("GET", "/test")
	resp := NewResponse()
	req := &Request{Method: "GET", URI: "/test"}

	matchedHandler(req, resp)

	if resp.Headers["X-Test-Middleware"] != "applied" {
		t.Error("Expected middleware to set X-Test-Middleware header")
	}
	if !bytes.Equal(resp.Body, []byte("handler response")) {
		t.Error("Expected handler to set response body")
	}
}

// Test Server creation
func TestNewServer(t *testing.T) {
	server := NewServer(":8080")

	if server.Addr != ":8080" {
		t.Errorf("Expected server address :8080, got %s", server.Addr)
	}

	if server.router == nil {
		t.Error("Expected server to have a router")
	}
}

// Test PUT and DELETE methods
func TestPUTAndDELETEMethods(t *testing.T) {
	router := NewRouter()

	// Test PUT method
	putHandler := func(req *Request, resp *Response) {
		resp.Body = []byte("PUT response")
	}
	router.PUT("/users/:id", putHandler)

	matchedHandler, params := router.match("PUT", "/users/123")
	if matchedHandler == nil {
		t.Error("Expected handler for PUT /users/123, got nil")
	}
	if params["id"] != "123" {
		t.Errorf("Expected param id=123, got %s", params["id"])
	}

	// Test DELETE method
	deleteHandler := func(req *Request, resp *Response) {
		resp.Body = []byte("DELETE response")
	}
	router.DELETE("/users/:id", deleteHandler)

	matchedHandler, params = router.match("DELETE", "/users/456")
	if matchedHandler == nil {
		t.Error("Expected handler for DELETE /users/456, got nil")
	}
	if params["id"] != "456" {
		t.Errorf("Expected param id=456, got %s", params["id"])
	}
}

// Test Server convenience methods
func TestServerConvenienceMethods(t *testing.T) {
	server := NewServer(":8080")

	// Test GET method
	server.GET("/test", func(req *Request, resp *Response) {
		resp.Body = []byte("GET test")
	})

	// Test POST method
	server.POST("/test", func(req *Request, resp *Response) {
		resp.Body = []byte("POST test")
	})

	// Test PUT method
	server.PUT("/test", func(req *Request, resp *Response) {
		resp.Body = []byte("PUT test")
	})

	// Test DELETE method
	server.DELETE("/test", func(req *Request, resp *Response) {
		resp.Body = []byte("DELETE test")
	})

	// Verify routes are registered
	getHandler, _ := server.router.match("GET", "/test")
	postHandler, _ := server.router.match("POST", "/test")
	putHandler, _ := server.router.match("PUT", "/test")
	deleteHandler, _ := server.router.match("DELETE", "/test")

	if getHandler == nil {
		t.Error("Expected GET handler to be registered")
	}
	if postHandler == nil {
		t.Error("Expected POST handler to be registered")
	}
	if putHandler == nil {
		t.Error("Expected PUT handler to be registered")
	}
	if deleteHandler == nil {
		t.Error("Expected DELETE handler to be registered")
	}
}

// Test request parsing with headers and body
func TestRequestParsingWithHeadersAndBody(t *testing.T) {
	body := "{\"name\": \"test\", \"age\": 25}"
	contentLength := len(body)
	requestData := fmt.Sprintf("POST /users HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", contentLength, body)
	reader := bufio.NewReader(strings.NewReader(requestData))
	req, err := NewRequest(reader)
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}

	if req.Method != "POST" {
		t.Errorf("Expected method POST, got %s", req.Method)
	}

	if req.URI != "/users" {
		t.Errorf("Expected URI /users, got %s", req.URI)
	}

	if req.Headers["Content-Type"] != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", req.Headers["Content-Type"])
	}

	if !bytes.Equal(req.Body, []byte(body)) {
		t.Errorf("Expected body %s, got %s", body, string(req.Body))
	}
}

// Test response status codes
func TestResponseStatusCodes(t *testing.T) {
	resp := NewResponse()

	// Test setting different status codes
	resp.StatusCode = http.StatusCreated
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	resp.StatusCode = http.StatusNotFound
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, resp.StatusCode)
	}

	resp.StatusCode = http.StatusInternalServerError
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, resp.StatusCode)
	}
}

// Test multiple middleware
func TestMultipleMiddleware(t *testing.T) {
	router := NewRouter()

	// First middleware
	firstMiddleware := func(next HandlerFunc) HandlerFunc {
		return func(req *Request, resp *Response) {
			resp.SetHeader("X-First", "first")
			next(req, resp)
		}
	}

	// Second middleware
	secondMiddleware := func(next HandlerFunc) HandlerFunc {
		return func(req *Request, resp *Response) {
			resp.SetHeader("X-Second", "second")
			next(req, resp)
		}
	}

	router.Use(firstMiddleware)
	router.Use(secondMiddleware)

	// Add handler
	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("handler")
	}
	router.Handle("GET", "/test", handler)

	// Test middleware chain
	matchedHandler, _ := router.match("GET", "/test")
	resp := NewResponse()
	req := &Request{Method: "GET", URI: "/test"}

	matchedHandler(req, resp)

	if resp.Headers["X-First"] != "first" {
		t.Error("Expected first middleware to set X-First header")
	}
	if resp.Headers["X-Second"] != "second" {
		t.Error("Expected second middleware to set X-Second header")
	}
	if !bytes.Equal(resp.Body, []byte("handler")) {
		t.Error("Expected handler to set response body")
	}
}

// Test wildcard route edge cases
func TestWildcardRouteEdgeCases(t *testing.T) {
	router := NewRouter()

	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("wildcard")
	}
	router.Handle("GET", "/static/*filepath", handler)

	// Test nested path
	matchedHandler, params := router.match("GET", "/static/css/main.css")
	if matchedHandler == nil {
		t.Error("Expected handler for nested wildcard path")
	}
	if params["filepath"] != "css/main.css" {
		t.Errorf("Expected filepath=css/main.css, got %s", params["filepath"])
	}

	// Test single file
	matchedHandler, params = router.match("GET", "/static/index.html")
	if matchedHandler == nil {
		t.Error("Expected handler for single file wildcard")
	}
	if params["filepath"] != "index.html" {
		t.Errorf("Expected filepath=index.html, got %s", params["filepath"])
	}

	// Test empty filepath
	matchedHandler, params = router.match("GET", "/static/")
	if matchedHandler == nil {
		t.Error("Expected handler for empty filepath")
	}
	if params["filepath"] != "" {
		t.Errorf("Expected empty filepath, got %s", params["filepath"])
	}
}

// Test parameter extraction edge cases
func TestParameterExtractionEdgeCases(t *testing.T) {
	router := NewRouter()

	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("param test")
	}

	// Multiple parameters
	router.Handle("GET", "/users/:userId/posts/:postId", handler)

	matchedHandler, params := router.match("GET", "/users/123/posts/456")
	if matchedHandler == nil {
		t.Error("Expected handler for multiple parameters")
	}
	if params["userId"] != "123" {
		t.Errorf("Expected userId=123, got %s", params["userId"])
	}
	if params["postId"] != "456" {
		t.Errorf("Expected postId=456, got %s", params["postId"])
	}

	// Parameter with special characters
	matchedHandler, params = router.match("GET", "/users/user-123/posts/post_456")
	if matchedHandler == nil {
		t.Error("Expected handler for parameters with special characters")
	}
	if params["userId"] != "user-123" {
		t.Errorf("Expected userId=user-123, got %s", params["userId"])
	}
	if params["postId"] != "post_456" {
		t.Errorf("Expected postId=post_456, got %s", params["postId"])
	}
}

// Test method not allowed
func TestMethodNotAllowed(t *testing.T) {
	router := NewRouter()

	handler := func(req *Request, resp *Response) {
		resp.Body = []byte("GET only")
	}
	router.Handle("GET", "/test", handler)

	// Test POST on GET-only route
	matchedHandler, _ := router.match("POST", "/test")
	if matchedHandler == nil {
		t.Error("Expected 404 handler for method not allowed")
	}

	// Verify it's the 404 handler by checking response
	resp := NewResponse()
	req := &Request{Method: "POST", URI: "/test"}
	matchedHandler(req, resp)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code %d for method not allowed, got %d", http.StatusNotFound, resp.StatusCode)
	}
}