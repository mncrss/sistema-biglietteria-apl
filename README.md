# Prototipo sistema di Gestione Eventi

Progetto per l'insegnamento di **Advanced Programming Languages**
sviluppato da **Monica Russo** e **Gaetano Pennisi**

## Architettura
Il sistema permette di gestire eventi e acquistare biglietti (anche in modo concorrente) ed è composto da tre processi che comunicano tramite Socket TCP con messaggi JSON delimitati da newline (`\n`):
- **`client_python/`**: Client CLI (menu Organizzatore e Cliente), simulazione multi-thread e report vendite (sviluppato da Russo).
- **`server_go/`**: Server TCP concorrente, persistenza su SQLite (sviluppato da Pennisi).
- **`pricing_cpp/`**: Microservizio TCP per il calcolo del prezzo e generazione del codice biglietto (sviluppato da entrambi).

## Requisiti
- Windows (il servizio C++ usa Winsock, `winsock2.h`)
- Python 3.10 o successivo
- Go 1.27.3
- MinGW-w64 con `g++`
- `nlohmann/json`: file `json.hpp` in `cpp_service/include/nlohmann/`
  (https://github.com/nlohmann/json/releases)

## Installazione

    cd python_client
    pip install -r requirements.txt

Le dipendenze Go vengono scaricate al primo avvio.

## Come eseguire
Aprire tre terminali e avviare nell'ordine:

**1. Servizio C++** (dalla cartella `cpp_service`):

    g++ -std=c++17 -Iinclude src/server.cpp src/request_handler.cpp src/pricing.cpp src/ticket.cpp -o pricing_server.exe -lws2_32
    .\pricing_server.exe

**2. Server Go** (dalla cartella `server_go`):

    go run .

**3. Client Python** (dalla cartella `python_client`):

    python main.py

## Esempio di utilizzo

Utenti di prova:

| Username | Password | Ruolo |
|---|---|---|
| `admin` | `1234` | organizzatore |
| `monica` | `1234` | cliente |

1. Accedere come `admin`, inserire un evento, poi fare logout.
2. Accedere come `monica`, cercare l'evento e acquistare un biglietto.
3. Dal menu cliente, l'opzione 3 simula acquisti concorrenti.
4. Di nuovo come `admin`, aprire il report vendite (esportabile in CSV).

