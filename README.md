# Prototipo sistema di Gestione Eventi

Progetto per l'insegnamento di **Advanced Programming Languages**
sviluppato da **Monica Russo** e **Gaetano Pennisi**

## Architettura
Il sistema è composto da tre processi locali che comunicano tramite Socket TCP con messaggi JSON delimitati da newline (`\n`):
- **`client_python/`**: Client CLI (menu Organizzatore e Cliente), simulazione multi-thread e report vendite (sviluppato da Russo).
- **`server_go/`**: Server TCP concorrente, persistenza su SQLite (sviluppato da Pennisi).
- **`pricing_cpp/`**: Microservizio TCP per il calcolo del prezzo e generazione del codice biglietto (sviluppato da entrambi).

## Come eseguire (in aggiornamento)
1. Avviare il servizio C++ (`pricing_cpp/`).
2. Avviare il server Go (`server_go/`).
3. Avviare il client Python (`client_python/`).
