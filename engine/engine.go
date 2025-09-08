package engine

import (
	"bufio"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Request represents a parsed HTTP request.
type Request struct {
	Method  string
	URI     string
	Version string
	Headers map[string]string
	Params  map[string]string // To store URL parameters
	Body    []byte            // Request body for POST/PUT requests
}

// Response represents an HTTP response.
type Response struct {
	StatusCode  int
	StatusText  string
	Headers     map[string]string
	Body        []byte
	Conn        net.Conn // For streaming responses
	IsStreaming bool     // Flag to indicate streaming mode
}

// NewResponse creates a new Response
func NewResponse() *Response {
	return &Response{
		StatusCode:  http.StatusOK,
		Headers:     make(map[string]string),
		IsStreaming: false,
	}
}

// WriteStream writes data immediately to the connection for streaming
func (r *Response) WriteStream(data []byte) error {
	if r.Conn == nil {
		return fmt.Errorf("connection not available for streaming")
	}
	_, err := r.Conn.Write(data)
	return err
}

// StartStream initializes streaming mode and writes headers
func (r *Response) StartStream() error {
	if r.Conn == nil {
		return fmt.Errorf("connection not available for streaming")
	}

	r.IsStreaming = true

	// Write status line
	statusText := http.StatusText(r.StatusCode)
	if statusText == "" {
		statusText = "Unknown"
	}
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", r.StatusCode, statusText)
	_, err := r.Conn.Write([]byte(statusLine))
	if err != nil {
		return err
	}

	// Write headers
	for key, value := range r.Headers {
		headerLine := fmt.Sprintf("%s: %s\r\n", key, value)
		_, err := r.Conn.Write([]byte(headerLine))
		if err != nil {
			return err
		}
	}

	// End headers
	_, err = r.Conn.Write([]byte("\r\n"))
	return err
}

// SetHeader sets a header in the response
func (r *Response) SetHeader(key, value string) {
	r.Headers[key] = value
}

// Write writes the response to the connection
func (r *Response) Write(conn net.Conn) error {
	// Write status line
	statusText := http.StatusText(r.StatusCode)
	if statusText == "" {
		statusText = "Unknown"
	}
	statusLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", r.StatusCode, statusText)
	if _, err := conn.Write([]byte(statusLine)); err != nil {
		return err
	}

	// Write headers
	for key, value := range r.Headers {
		headerLine := fmt.Sprintf("%s: %s\r\n", key, value)
		if _, err := conn.Write([]byte(headerLine)); err != nil {
			return err
		}
	}

	// Write empty line to separate headers from body
	if _, err := conn.Write([]byte("\r\n")); err != nil {
		return err
	}

	// Write body if it exists
	if len(r.Body) > 0 {
		if _, err := conn.Write(r.Body); err != nil {
			return err
		}
	}

	return nil
}

// Static serves static files from a directory
func (s *Server) Static(relativePath string, root string) {
	// Ensure relativePath starts with a / and ends with /*filepath
	if !strings.HasPrefix(relativePath, "/") {
		relativePath = "/" + relativePath
	}
	pattern := path.Join(relativePath, "/*filepath")

	// The handler function
	handler := func(req *Request, resp *Response) {
		// Get the filepath from params
		filePath := req.Params["filepath"]

		// Strip query parameters from filepath
		if queryIndex := strings.Index(filePath, "?"); queryIndex != -1 {
			filePath = filePath[:queryIndex]
		}

		// Construct the full path
		fsRoot := http.Dir(root)
		file, err := fsRoot.Open(filePath)
		if err != nil {
			// File not found
			resp.StatusCode = http.StatusNotFound
			return
		}
		defer file.Close()

		// Read the file content
		content, err := io.ReadAll(file)
		if err != nil {
			resp.StatusCode = http.StatusInternalServerError
			return
		}

		// Get content type
		contentType := mime.TypeByExtension(filepath.Ext(filePath))
		if contentType == "" {
			// default to octet-stream
			contentType = "application/octet-stream"
		}

		resp.SetHeader("Content-Type", contentType)
		resp.StatusCode = http.StatusOK
		resp.Body = content
	}

	// Register the handler with GET method
	s.GET(pattern, handler)
}

// HandlerFunc defines the function signature for request handlers
type HandlerFunc func(*Request, *Response)

// Middleware defines the function signature for a middleware.
type Middleware func(HandlerFunc) HandlerFunc

// Router handles the registration and matching of routes
type Router struct {
	routes      map[string]map[string]HandlerFunc // method -> path -> handler
	middlewares []Middleware
}

// NewRouter creates a new Router instance
func NewRouter() *Router {
	return &Router{
		routes:      make(map[string]map[string]HandlerFunc),
		middlewares: []Middleware{},
	}
}

// Use registers a new middleware.
func (r *Router) Use(mw Middleware) {
	r.middlewares = append(r.middlewares, mw)
}

// Handle registers a new route with its handler function
func (r *Router) Handle(method, path string, handler HandlerFunc) {
	if r.routes[method] == nil {
		r.routes[method] = make(map[string]HandlerFunc)
	}
	r.routes[method][path] = handler
}

// GET is a convenience method for registering GET handlers
func (r *Router) GET(path string, handler HandlerFunc) {
	r.Handle("GET", path, handler)
}

// POST is a convenience method for registering POST handlers
func (r *Router) POST(path string, handler HandlerFunc) {
	r.Handle("POST", path, handler)
}

// PUT is a convenience method for registering PUT handlers
func (r *Router) PUT(path string, handler HandlerFunc) {
	r.Handle("PUT", path, handler)
}

// DELETE is a convenience method for registering DELETE handlers
func (r *Router) DELETE(path string, handler HandlerFunc) {
	r.Handle("DELETE", path, handler)
}

// match finds the appropriate handler for a given method and path and wraps it with middleware.
func (r *Router) match(method, path string) (HandlerFunc, map[string]string) {
	var handler HandlerFunc
	params := make(map[string]string)

	if routes, ok := r.routes[method]; ok {
		for registeredPath, h := range routes {
			// Check for wildcard routes first
			if strings.HasSuffix(registeredPath, "/*filepath") {
				prefix := strings.TrimSuffix(registeredPath, "/*filepath")
				if strings.HasPrefix(path, prefix) {
					handler = h
					filePath := strings.TrimPrefix(path, prefix)
					if strings.HasPrefix(filePath, "/") {
						filePath = filePath[1:]
					}
					params["filepath"] = filePath
					break
				}
				continue
			}

			// Check for parameter routes
			pathSegments := strings.Split(strings.Trim(path, "/"), "/")
			registeredPathSegments := strings.Split(strings.Trim(registeredPath, "/"), "/")

			if len(pathSegments) != len(registeredPathSegments) {
				continue
			}

			match := true
			tempParams := make(map[string]string)
			for i, segment := range registeredPathSegments {
				if strings.HasPrefix(segment, ":") {
					paramName := strings.TrimPrefix(segment, ":")
					tempParams[paramName] = pathSegments[i]
				} else if segment != pathSegments[i] {
					match = false
					break
				}
			}

			if match {
				handler = h
				params = tempParams
				break
			}
		}
	}

	if handler == nil {
		handler = func(req *Request, resp *Response) {
			resp.StatusCode = http.StatusNotFound
			resp.Body = []byte("404 Not Found")
		}
	}

	// Apply middleware in reverse order to get the correct execution order (LIFO).
	for i := len(r.middlewares) - 1; i >= 0; i-- {
		handler = r.middlewares[i](handler)
	}

	return handler, params
}

// Server represents an HTTP server
type Server struct {
	Addr   string
	router *Router
}

// NewServer creates a new Server instance
func NewServer(addr string) *Server {
	return &Server{
		Addr:   addr,
		router: NewRouter(),
	}
}

// Use registers a new middleware.
func (s *Server) Use(mw Middleware) {
	s.router.Use(mw)
}

// GET is a convenience method for registering GET handlers
func (s *Server) GET(path string, handler HandlerFunc) {
	s.router.GET(path, handler)
}

// POST is a convenience method for registering POST handlers
func (s *Server) POST(path string, handler HandlerFunc) {
	s.router.POST(path, handler)
}

// PUT is a convenience method for registering PUT handlers
func (s *Server) PUT(path string, handler HandlerFunc) {
	s.router.PUT(path, handler)
}

// DELETE is a convenience method for registering DELETE handlers
func (s *Server) DELETE(path string, handler HandlerFunc) {
	s.router.DELETE(path, handler)
}

// ListenAndServe starts the server
func (s *Server) ListenAndServe() error {
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("failed to bind to %s: %w", s.Addr, err)
	}
	defer listener.Close()

	fmt.Printf("Server listening on %s\n", s.Addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Failed to accept connection: %v\n", err)
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	req, err := NewRequest(reader)
	if err != nil {
		fmt.Printf("Failed to parse request: %v\n", err)
		// Create a response for bad request
		resp := NewResponse()
		resp.StatusCode = http.StatusBadRequest
		resp.Body = []byte("Bad Request")
		resp.Write(conn)
		return
	}

	handler, params := s.router.match(req.Method, req.URI)
	req.Params = params // Add extracted params to the request

	// Create a new response object for this request
	resp := NewResponse()
	resp.Conn = conn // Set connection for streaming support

	// Execute the handler chain
	handler(req, resp)

	// Write the final response to the connection (only if not streaming)
	if !resp.IsStreaming {
		resp.Write(conn)
	}
}

// NewRequest creates a new Request object from a connection
func NewRequest(reader *bufio.Reader) (*Request, error) {
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read request line: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(requestLine), " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid request line: %s", requestLine)
	}

	req := &Request{
		Method:  parts[0],
		URI:     parts[1],
		Version: parts[2],
		Headers: make(map[string]string),
		Params:  make(map[string]string), // Initialize Params
	}

	// Read headers
	for {
		line, err := reader.ReadString('\n')
		if err != nil || strings.TrimSpace(line) == "" {
			break
		}
		headerParts := strings.SplitN(line, ":", 2)
		if len(headerParts) == 2 {
			req.Headers[strings.TrimSpace(headerParts[0])] = strings.TrimSpace(headerParts[1])
		}
	}

	// Read body for POST/PUT requests
	if req.Method == "POST" || req.Method == "PUT" {
		if contentLengthStr, ok := req.Headers["Content-Length"]; ok {
			contentLength, err := strconv.Atoi(contentLengthStr)
			if err == nil && contentLength > 0 {
				body := make([]byte, contentLength)
				_, err := io.ReadFull(reader, body)
				if err == nil {
					req.Body = body
				}
			}
		}
	}

	return req, nil
}

// LoggingMiddleware logs incoming requests and their processing time.
func LoggingMiddleware(next HandlerFunc) HandlerFunc {
	return func(req *Request, resp *Response) {
		startTime := time.Now()
		fmt.Printf("--> %s %s\n", req.Method, req.URI)

		// Call the next handler in the chain
		next(req, resp)

		duration := time.Since(startTime)
		statusText := http.StatusText(resp.StatusCode)
		if statusText == "" {
			statusText = "Unknown"
		}
		fmt.Printf("<-- %s %s %d %s (%s)\n", req.Method, req.URI, resp.StatusCode, statusText, duration)
	}
}

// RecoveryMiddleware recovers from panics, logs the panic, and returns a 500 error.
func RecoveryMiddleware(next HandlerFunc) HandlerFunc {
	return func(req *Request, resp *Response) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from panic: %v\n", r)
				// Potentially log stack trace here
				resp.StatusCode = http.StatusInternalServerError
				resp.Body = []byte("Internal Server Error")
				// We can optionally set headers here if needed
			}
		}()

		// Call the next handler in the chain
		next(req, resp)
	}
}
