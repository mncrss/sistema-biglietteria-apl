from network import send_request

def menu_organizzatore() -> None:
    while True:
        print("\n--- MENU ORGANIZZATORE ---")
        print("1. Inserisci nuovo evento")
        print("2. Visualizza catalogo eventi")
        print("3. Report vendite")
        print("0. Logout")
        scelta = input("Scelta: ").strip()

        match scelta:
            case "1":
                name = input("Nome evento: ").strip()
                date = input("Data (AAAA-MM-GG): ").strip()
                price = input("Prezzo base: ").strip()
                seats = input("Numero posti: ").strip()
                resp = send_request({
                    "action": "create_event",
                    "name": name,
                    "date": date,
                    "price": price,
                    "seats": seats,
                })
                print("Risposta:", resp)

            case "2":
                resp = send_request({"action": "list_events", "query": ""})

            case "3":
                resp = send_request({"action": "sales_report"})

            case "0":
                break

            case _:
                print("Scelta non valida, riprova.")

def menu_cliente():
    while True:
        print("\n--- MENU CLIENTE ---")
        print("1. Cerca eventi")
        print("2. Acquista biglietto")
        print("3. Simula acquisti concorrenti (multi-thread)")
        print("0. Logout")
        scelta = input("Scelta: ").strip()

        match scelta:
            case "1":
                query = input("Cerca per nome: ").strip()
                resp = send_request({"action": "list_events", "query": query})

            case "2":
                event_id = input("ID evento: ").strip()
                category = input("Categoria (Standard / Studente / Senior): ").strip()
                resp = send_request({
                    "action": "buy_ticket",
                    "event_id": event_id,
                    "category": category,
                })

            case "3":
                event_id = input("ID evento su cui testare: ").strip()
                n_threads = input("Quanti acquisti simultanei? ").strip()

            case "0":
                break

            case _:
                print("Scelta non valida, riprova.")