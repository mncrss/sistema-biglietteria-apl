package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type Request struct {
	Action   string  `json:"action"`
	Username string  `json:"username"`
	Password string  `json:"password"`
	Name     string  `json:"name"`
	Date     string  `json:"date"`
	Price    float64 `json:"price"`
	Seats    int     `json:"seats"`
	Query    string  `json:"query"`
	EventID  int     `json:"event_id"`
	Category string  `json:"category"`
}

type Response struct {
	Status  string `json:"status"`
	Role    string `json:"role"`
	Message string `json:"message"`
}

type User struct {
	Password string
	Role     string
}

type Server struct {
	mu    sync.Mutex
	users map[string]User
}

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Errore in lettura:", err)
		return
	}

	var req Request
	err = json.Unmarshal([]byte(line), &req)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "JSON non valido"})
		return
	}

	switch req.Action {
	case "login":
		u, ok := s.users[req.Username]
		if !ok || u.Password != req.Password {
			s.sendResponse(conn, Response{Status: "error", Message: "Credenziali errate"})
			return
		}
		s.sendResponse(conn, Response{Status: "ok", Role: u.Role})
	default:
		s.sendResponse(conn, Response{Status: "error", Message: "Azione non ancora implementata"})
	}
}

func (s *Server) sendResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Println("Errore marshal:", err)
		return
	}
	conn.Write(append(data, '\n'))
}

func main() {
	srv := &Server{
		users: map[string]User{
			"admin":  {Password: "1234", Role: "organizzatore"},
			"monica": {Password: "1234", Role: "cliente"},
		},
	}

	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("Errore avvio server:", err)
		return
	}
	defer ln.Close()

	fmt.Println("Server Go in ascolto su 127.0.0.1:8080...")
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Errore accept:", err)
			continue
		}
		go srv.handleClient(conn)
	}
}