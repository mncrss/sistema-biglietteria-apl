package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func callPricingService(eventID int, basePrice float64, category string) (string, float64, error) {
	conn, err := net.Dial("tcp", "127.0.0.1:9090")
	if err != nil {
		return "", 0, errors.New("microservizio C++ non raggiungibile")
	}
	defer conn.Close()

	request := fmt.Sprintf("%d %.2f %s\n", eventID, basePrice, category)
	if _, err := conn.Write([]byte(request)); err != nil {
		return "", 0, err
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", 0, err
	}
	reply = strings.TrimSpace(reply)

	if strings.HasPrefix(reply, "Error") {
		return "", 0, errors.New(reply)
	}

	parts := strings.Fields(reply)
	if len(parts) != 3 || parts[0] != "OK" {
		return "", 0, errors.New("risposta non valida dal microservizio C++")
	}

	finalPrice, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return "", 0, err
	}

	return parts[1], finalPrice, nil
}