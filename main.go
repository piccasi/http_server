package main

import (
	"fmt"
	"http_server/engine"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	// Create a new server instance from our engine
	server := engine.NewServer(":8080")

	// Register middleware. Recovery should be first (outermost).
	server.Use(engine.RecoveryMiddleware)
	server.Use(engine.LoggingMiddleware)

	// Register static file serving
	server.Static("/static", "static")

	// Register routes
	server.GET("/", func(req *engine.Request, resp *engine.Response) {
		resp.Body = []byte("Welcome to the home page!")
	})

	server.GET("/hello", func(req *engine.Request, resp *engine.Response) {
		time.Sleep(50 * time.Millisecond) // Simulate some work
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "text/plain")
		resp.Body = []byte("Hello, there!")
	})

	server.GET("/users/:id", func(req *engine.Request, resp *engine.Response) {
		userID := req.Params["id"]
		body := fmt.Sprintf("Fetching user information for ID: %s", userID)
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "text/plain")
		resp.Body = []byte(body)
	})

	server.GET("/panic", func(req *engine.Request, resp *engine.Response) {
		panic("This is a deliberate panic!")
	})

	// POST request examples
	server.POST("/users", func(req *engine.Request, resp *engine.Response) {
		// Handle JSON or form data
		contentType := req.Headers["Content-Type"]
		body := string(req.Body)
		
		resp.StatusCode = 201
		resp.SetHeader("Content-Type", "application/json")
		
		if strings.Contains(contentType, "application/json") {
			// Handle JSON data
			response := fmt.Sprintf(`{"message": "User created successfully", "received_data": %s}`, body)
			resp.Body = []byte(response)
		} else {
			// Handle form data or plain text
			response := fmt.Sprintf(`{"message": "User created successfully", "received_data": "%s"}`, body)
			resp.Body = []byte(response)
		}
	})

	server.POST("/login", func(req *engine.Request, resp *engine.Response) {
		body := string(req.Body)
		
		// Simple login simulation
		if strings.Contains(body, "admin") && strings.Contains(body, "password") {
			resp.StatusCode = 200
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "success", "token": "abc123", "message": "Login successful"}`)
		} else {
			resp.StatusCode = 401
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "Invalid credentials"}`)
		}
	})

	// File upload endpoint
	server.POST("/upload", func(req *engine.Request, resp *engine.Response) {
		contentType := req.Headers["Content-Type"]
		
		if !strings.Contains(contentType, "multipart/form-data") {
			// Simple file upload (raw binary data)
			filename := req.Headers["X-Filename"]
			if filename == "" {
				filename = "uploaded_file"
			}
			
			// Save file to uploads directory
			filePath := filepath.Join("uploads", filename)
			err := os.WriteFile(filePath, req.Body, 0644)
			if err != nil {
				resp.StatusCode = 500
				resp.SetHeader("Content-Type", "application/json")
				resp.Body = []byte(`{"status": "error", "message": "Failed to save file"}`)
				return
			}
			
			resp.StatusCode = 200
			resp.SetHeader("Content-Type", "application/json")
			response := fmt.Sprintf(`{"status": "success", "message": "File uploaded successfully", "filename": "%s", "size": %d}`, filename, len(req.Body))
			resp.Body = []byte(response)
		} else {
			// Handle multipart form data (simplified)
			resp.StatusCode = 400
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "Multipart form data not fully supported yet. Use raw binary upload with X-Filename header."}`)
		}
	})

	// File download endpoint
	server.GET("/download/:filename", func(req *engine.Request, resp *engine.Response) {
		filename := req.Params["filename"]
		filePath := filepath.Join("uploads", filename)
		
		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			resp.StatusCode = 404
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "File not found"}`)
			return
		}
		
		// Read file content
		fileContent, err := os.ReadFile(filePath)
		if err != nil {
			resp.StatusCode = 500
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "Failed to read file"}`)
			return
		}
		
		// Set appropriate headers for file download
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/octet-stream")
		resp.SetHeader("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		resp.Body = fileContent
	})

	// List uploaded files endpoint
	server.GET("/files", func(req *engine.Request, resp *engine.Response) {
		files, err := os.ReadDir("uploads")
		if err != nil {
			resp.StatusCode = 500
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "Failed to read uploads directory"}`)
			return
		}
		
		var fileList []string
		for _, file := range files {
			if !file.IsDir() {
				fileList = append(fileList, file.Name())
			}
		}
		
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		response := fmt.Sprintf(`{"status": "success", "files": ["%s"]}`, strings.Join(fileList, "\", \""))
		resp.Body = []byte(response)
	})

	// Server-Sent Events (SSE) endpoint
	server.GET("/events", func(req *engine.Request, resp *engine.Response) {
		resp.SetHeader("Content-Type", "text/event-stream")
		resp.SetHeader("Cache-Control", "no-cache")
		resp.SetHeader("Connection", "keep-alive")
		resp.SetHeader("Access-Control-Allow-Origin", "*")

		// Start streaming
		err := resp.StartStream()
		if err != nil {
			fmt.Printf("Error starting stream: %v\n", err)
			return
		}

		// Send events every 2 seconds for 10 times
		for i := 1; i <= 10; i++ {
			// Check if connection is still alive by trying to write a small test
			if resp.Conn != nil {
				// Set a short write deadline to detect disconnected clients
				resp.Conn.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
			}
			
			eventData := fmt.Sprintf("data: Event %d at %s\n\n", i, time.Now().Format("15:04:05"))
			err := resp.WriteStream([]byte(eventData))
			if err != nil {
				fmt.Printf("Client disconnected or error writing stream: %v\n", err)
				break
			}
			
			// Reset write deadline
			if resp.Conn != nil {
				resp.Conn.SetWriteDeadline(time.Time{})
			}
			
			time.Sleep(2 * time.Second)
		}
		fmt.Printf("SSE connection ended\n")
	})

	// Chunked transfer encoding endpoint
	server.GET("/chunked", func(req *engine.Request, resp *engine.Response) {
		resp.SetHeader("Content-Type", "text/plain")
		resp.SetHeader("Transfer-Encoding", "chunked")

		// Start streaming
		err := resp.StartStream()
		if err != nil {
			fmt.Printf("Error starting stream: %v\n", err)
			return
		}

		// Send chunked data
		for i := 1; i <= 5; i++ {
			chunkData := fmt.Sprintf("Chunk %d: This is chunk number %d\n", i, i)
			chunkSize := fmt.Sprintf("%x\r\n", len(chunkData))
			
			// Write chunk size
			err := resp.WriteStream([]byte(chunkSize))
			if err != nil {
				fmt.Printf("Error writing chunk size: %v\n", err)
				break
			}
			
			// Write chunk data
			err = resp.WriteStream([]byte(chunkData))
			if err != nil {
				fmt.Printf("Error writing chunk data: %v\n", err)
				break
			}
			
			// Write chunk ending
			err = resp.WriteStream([]byte("\r\n"))
			if err != nil {
				fmt.Printf("Error writing chunk ending: %v\n", err)
				break
			}
			
			time.Sleep(1 * time.Second)
		}
		
		// Write final chunk (0 size)
		resp.WriteStream([]byte("0\r\n\r\n"))
	})

	// Long polling endpoint
	server.GET("/poll", func(req *engine.Request, resp *engine.Response) {
		resp.SetHeader("Content-Type", "application/json")
		resp.SetHeader("Cache-Control", "no-cache")

		// Start streaming
		err := resp.StartStream()
		if err != nil {
			fmt.Printf("Error starting stream: %v\n", err)
			return
		}

		// Simulate waiting for data (5 seconds)
		time.Sleep(5 * time.Second)

		// Send response
		responseData := fmt.Sprintf(`{"message": "Data received at %s", "timestamp": "%s"}`, 
			time.Now().Format("15:04:05"), time.Now().Format(time.RFC3339))
		resp.WriteStream([]byte(responseData))
	})

	// PUT request examples
	server.PUT("/users/:id", func(req *engine.Request, resp *engine.Response) {
		userID := req.Params["id"]
		body := string(req.Body)
		
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		
		contentType := req.Headers["Content-Type"]
		if strings.Contains(contentType, "application/json") {
			// Handle JSON data
			response := fmt.Sprintf(`{"message": "User %s updated successfully", "id": "%s", "updated_data": %s}`, userID, userID, body)
			resp.Body = []byte(response)
		} else {
			// Handle form data or plain text
			response := fmt.Sprintf(`{"message": "User %s updated successfully", "id": "%s", "updated_data": "%s"}`, userID, userID, body)
			resp.Body = []byte(response)
		}
	})

	server.PUT("/settings", func(req *engine.Request, resp *engine.Response) {
		body := string(req.Body)
		
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		
		// Simulate settings update
		response := fmt.Sprintf(`{"message": "Settings updated successfully", "timestamp": "%s", "settings": %s}`, 
			time.Now().Format(time.RFC3339), body)
		resp.Body = []byte(response)
	})

	// DELETE request examples
	server.DELETE("/users/:id", func(req *engine.Request, resp *engine.Response) {
		userID := req.Params["id"]
		
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		
		response := fmt.Sprintf(`{"message": "User %s deleted successfully", "id": "%s", "timestamp": "%s"}`, 
			userID, userID, time.Now().Format(time.RFC3339))
		resp.Body = []byte(response)
	})

	server.DELETE("/files/:filename", func(req *engine.Request, resp *engine.Response) {
		filename := req.Params["filename"]
		filePath := filepath.Join("uploads", filename)
		
		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			resp.StatusCode = 404
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "File not found"}`)
			return
		}
		
		// Delete the file
		err := os.Remove(filePath)
		if err != nil {
			resp.StatusCode = 500
			resp.SetHeader("Content-Type", "application/json")
			resp.Body = []byte(`{"status": "error", "message": "Failed to delete file"}`)
			return
		}
		
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		response := fmt.Sprintf(`{"status": "success", "message": "File %s deleted successfully", "filename": "%s"}`, 
			filename, filename)
		resp.Body = []byte(response)
	})

	server.DELETE("/cache", func(req *engine.Request, resp *engine.Response) {
		// Simulate cache clearing
		resp.StatusCode = 200
		resp.SetHeader("Content-Type", "application/json")
		
		response := fmt.Sprintf(`{"message": "Cache cleared successfully", "timestamp": "%s"}`, 
			time.Now().Format(time.RFC3339))
		resp.Body = []byte(response)
	})

	// Start the server
	if err := server.ListenAndServe(); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
