from network import send_request
from datetime import datetime
import pandas as pd

def ask_text(testo):
    while True:
        value = input(testo).strip()
        if value:
            return value
        print("Il campo non puo' essere vuoto.")

def ask_date(testo):
    while True:
        try:
            date = datetime.strptime(input(testo).strip(), "%d/%m/%Y").date()
            if date >= datetime.today().date():
                return date.isoformat()
            print("La data non puo' essere nel passato.")
        except ValueError:
            print("Formato non valido, usa GG/MM/AAAA.")

def ask_positive(testo, tipo):
    while True:
        try:
            value = tipo(input(testo).strip())
            if value > 0:
                return value
        except ValueError:
            pass
        print("Inserisci un numero positivo.")

def create_event():
    print("\n INSERIMENTO NUOVO EVENTO")
    event = {
        "name": ask_text("Nome: "),
        "location": ask_text("Luogo: "),
        "date": ask_date("Data (GG/MM/AAAA): "),
        "seats": ask_positive("Posti disponibili: ", int),
        "price": ask_positive("Prezzo base: ", float),
    }
    resp = send_request({"action":"create_event", **event})
    if resp.get("status") == "ok":
        print(f"Evento {resp['id']} inserito con successo")
    else:
        print("Errore: ", resp.get("message", "Inserimento fallito."))

def show_events():
    resp = send_request({"action": "list_events", "query": ""})
    if resp.get("status") != "ok":
        print("Errore: ", resp.get("message"))
        return
    events = resp.get("events", [])
    if not events:
        print("Nessun evento presente.")
        return
    for e in events:
        print(f"[{e['id']}] {e['name']} ({e['date']}) - €{e['price']} | Disponibili: {e['seats_available']} | Venduti: {e['seats_sold']}")

def show_report():
    resp = send_request({"action": "sales_report"})
    if resp.get("status") != "ok":
        print("Errore:", resp.get("message"))
        return
    report = resp.get("report", [])
    if not report:
        print("\nNessun dato disponibile.")
        return
    table = pd.DataFrame(resp["report"]).rename(columns={
        "name": "Evento",
        "sold": "Venduti",
        "revenue": "Incasso",
    })
    print("\nREPORT VENDITE")
    print(table.to_string(index=False, float_format="%.2f"))
    print(f"\nTotale biglietti: {table['Venduti'].sum()}")
    print(f"Incasso totale: {table['Incasso'].sum():.2f} euro")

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
                create_event()
            case "2":
                show_events()
            case "3":
                show_report()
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