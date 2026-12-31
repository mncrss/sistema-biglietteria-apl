package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"time"
)

type quoteRequest struct {
	Action     string  `json:"action"`
	EventID    int     `json:"event_id"`
	Category   string  `json:"category"`
	PrezzoBase float64 `json:"prezzoBase"`
}

type quoteResponse struct {
	Status     string  `json:"status"`
	Message    string  `json:"message"`
	TicketCode string  `json:"ticket_code"`
	FinalPrice float64 `json:"final_price"`
}

func callPricingService(eventID int, basePrice float64, category string) (string, float64, error) {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:9090", 3*time.Second)
	if err != nil {
		return "", 0, errors.New("microservizio C++ non raggiungibile")
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))

	request := quoteRequest{"quote", eventID, category, basePrice}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return "", 0, err
	}

	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return "", 0, err
	}

	var reply quoteResponse
	if err := json.Unmarshal(line, &reply); err != nil {
		return "", 0, errors.New("risposta non valida dal microservizio C++")
	}
	if reply.Status != "ok" {
		return "", 0, errors.New(reply.Message)
	}
	return reply.TicketCode, reply.FinalPrice, nil
}