package main

import (
	"fmt"
	"net"
)

func main() {
	db, err := initDB("biglietteria.db")
	if err != nil {
		fmt.Println("Errore inizializzazione DB:", err)
		return
	}
	defer db.Close()

	srv := &Server{db: db}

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