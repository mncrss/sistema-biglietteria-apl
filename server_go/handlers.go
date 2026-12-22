package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type Server struct {
	mu    sync.Mutex
	users map[string]User
}

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Errore lettura:", err)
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