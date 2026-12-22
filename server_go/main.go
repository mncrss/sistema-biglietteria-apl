package main

import (
	"fmt"
	"net"
)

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