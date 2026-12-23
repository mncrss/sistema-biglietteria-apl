package main

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type Server struct {
	mu    sync.Mutex
	db *sql.DB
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
		var password, role string
		err := s.db.QueryRow(
			"SELECT password, role FROM users WHERE username = ?",
			req.Username,
		).Scan(&password, &role)

		if err == sql.ErrNoRows || (err == nil && password != req.Password) {
			s.sendResponse(conn, Response{Status: "error", Message: "Credenziali errate"})
			return
		}
		if err != nil {
			s.sendResponse(conn, Response{Status: "error", Message: "Errore database"})
			return
		}
		s.sendResponse(conn, Response{Status: "ok", Role: role})
	case "create_event":
		s.handleCreateEvent(conn, req)
	case "list_events":
		s.handleListEvents(conn)
	default:
		s.sendResponse(conn, Response{Status: "error", Message: "Azione non ancora implementata"})
	}
}

func (s *Server) handleCreateEvent(conn net.Conn, req Request) {
	if req.Name == "" || req.Location == "" || req.Date == "" || req.Price <= 0 || req.Seats <= 0 {
		s.sendResponse(conn, Response{Status: "error", Message: "Dati evento non validi"})
		return
	}

	res, err := s.db.Exec(
		"INSERT INTO events (name, location, date, price, seats_available) VALUES (?, ?, ?, ?, ?)",
		req.Name, req.Location, req.Date, req.Price, req.Seats,
	)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore salvataggio evento"})
		return
	}

	id, _ := res.LastInsertId()
	s.sendResponse(conn, Response{
		Status:  "ok",
		Message: "Evento creato",
		EventID: id,
	})
}

func (s *Server) handleListEvents(conn net.Conn) {
	rows, err := s.db.Query(
		"SELECT id, name, location, date, price, seats_available, seats_sold FROM events ORDER BY id",
	)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore lettura eventi"})
		return
	}
	defer rows.Close()

	events := []Event{}
	for rows.Next() {
		var e Event
		err = rows.Scan(&e.EventID, &e.Name, &e.Location, &e.Date, &e.Price, &e.SeatsAvailable, &e.SeatsSold)
		if err != nil {
			s.sendResponse(conn, Response{Status: "error", Message: "Errore lettura dati evento"})
			return
		}
		events = append(events, e)
	}

	s.sendResponse(conn, Response{
		Status: "ok",
		Events: events,
	})
}

func (s *Server) sendResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Println("Errore marshal:", err)
		return
	}
	conn.Write(append(data, '\n'))
}