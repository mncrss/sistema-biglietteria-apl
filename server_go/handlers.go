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
		s.handleListEvents(conn,req)
	case "buy_ticket":
		s.handleBuyTicket(conn, req)
	case "sales_report":
		s.handleSalesReport(conn)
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

func (s *Server) handleListEvents(conn net.Conn, req Request) {
	rows, err := s.db.Query(
		"SELECT id, name, location, date, price, seats_available, seats_sold FROM events WHERE name LIKE ? ORDER BY id",
		"%"+req.Query+"%",
	)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore lettura eventi"})
		return
	}
	defer rows.Close()

	events := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.EventID, &e.Name, &e.Location, &e.Date, &e.Price, &e.SeatsAvailable, &e.SeatsSold); err != nil {
			s.sendResponse(conn, Response{Status: "error", Message: "Errore lettura dati evento"})
			return
		}
		events = append(events, e)
	}

	s.sendResponse(conn, Response{Status: "ok", Events: events})
}

func (s *Server) handleBuyTicket(conn net.Conn, req Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var price float64
	var seatsAvailable int
	err := s.db.QueryRow("SELECT price, seats_available FROM events WHERE id = ?", req.EventID).Scan(&price, &seatsAvailable)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Evento non trovato"})
		return
	}
	if seatsAvailable <= 0 {
		s.sendResponse(conn, Response{Status: "error", Message: "Posti esauriti"})
		return
	}

	var discount float64
	switch req.Category {
	case "Standard":
		discount = 1.0
	case "Studente":
		discount = 0.8
	case "Senior":
		discount = 0.7
	default:
		s.sendResponse(conn, Response{Status: "error", Message: "Categoria non valida"})
		return
	}
	finalPrice := price * discount

	_, err = s.db.Exec(
		"UPDATE events SET seats_available = seats_available - 1, seats_sold = seats_sold + 1, revenue = revenue + ? WHERE id = ?",
		finalPrice, req.EventID,
	)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore aggiornamento evento"})
		return
	}

	var count int
	s.db.QueryRow("SELECT COUNT(*) FROM tickets").Scan(&count)
	code := fmt.Sprintf("TKT-%d-%d", req.EventID, count+1)

	_, err = s.db.Exec(
		"INSERT INTO tickets (code, event_id, category, final_price) VALUES (?, ?, ?, ?)",
		code, req.EventID, req.Category, finalPrice,
	)
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore salvataggio biglietto"})
		return
	}

	s.sendResponse(conn, Response{
		Status:     "ok",
		Message:    "Biglietto acquistato",
		TicketCode: code,
		FinalPrice: finalPrice,
	})
}

func (s *Server) handleSalesReport(conn net.Conn) {
	rows, err := s.db.Query("SELECT name, seats_sold, revenue FROM events ORDER BY id")
	if err != nil {
		s.sendResponse(conn, Response{Status: "error", Message: "Errore generazione report"})
		return
	}
	defer rows.Close()

	report := []ReportItem{}
	for rows.Next() {
		var r ReportItem
		if err := rows.Scan(&r.Name, &r.Sold, &r.Revenue); err != nil {
			s.sendResponse(conn, Response{Status: "error", Message: "Errore lettura dati report"})
			return
		}
		report = append(report, r)
	}

	s.sendResponse(conn, Response{Status: "ok", Report: report})
}

func (s *Server) sendResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Println("Errore marshal:", err)
		return
	}
	conn.Write(append(data, '\n'))
}