package server

import (
	"fmt"
	"net"

	httpserver "go-server/internal/http"
)

type Server struct {
	Address string
}

func New(addr string) *Server {
	return &Server{
		Address: addr,
	}
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.Address)
	if err != nil {
		return err
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Allocate a buffer for incoming bytes
	buffer := make([]byte, 4096)

	// Read from the TCP stream
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Convert bytes to string
	rawRequest := string(buffer[:n])

	// Parse HTTP request
	req := httpserver.Parse(rawRequest)

	fmt.Println("========== REQUEST ==========")
	fmt.Println("Method :", req.Method)
	fmt.Println("Path   :", req.Path)
	fmt.Println("Version:", req.Version)

	fmt.Println("\nHeaders:")
	for k, v := range req.Headers {
		fmt.Printf("%s: %s\n", k, v)
	}

	// Build response
	response := httpserver.BuildResponse(
		"Hello from Hardened HTTP Server!",
	)

	// Send response
	_, err = conn.Write([]byte(response))
	if err != nil {
		fmt.Println(err)
	}
}
