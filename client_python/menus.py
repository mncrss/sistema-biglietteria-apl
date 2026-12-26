from network import send_request
from datetime import datetime
from simulation import simulate_purchases
import pandas as pd
import matplotlib.pyplot as plt

CATEGORIES = {"1": "Standard", "2": "Studente", "3": "Senior"}
CSV_FILE = "report_vendite.csv"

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
    print("\nINSERIMENTO NUOVO EVENTO")
    event = {
        "name": ask_text("Nome: "),
        "location": ask_text("Luogo: "),
        "date": ask_date("Data (GG/MM/AAAA): "),
        "seats": ask_positive("Posti disponibili: ", int),
        "price": ask_positive("Prezzo base: ", float),
    }
    resp = send_request({"action":"create_event", **event})
    if resp.get("status") == "ok":
        print(f"Evento {resp['event_id']} inserito con successo")
    else:
        print("Errore: ", resp.get("message", "Inserimento fallito."))

def show_events(query=""):
    resp = send_request({"action": "list_events", "query": query})
    if resp.get("status") != "ok":
        print("Errore: ", resp.get("message"))
        return False
    events = resp.get("events", [])
    if not events:
        print("Nessun evento presente.")
        return False
    for e in events:
        print(f"[{e['event_id']}] {e['name']} ({e['date']}) - €{e['price']:.2f} | Disponibili: {e['seats_available']} | Venduti: {e['seats_sold']}")
    return True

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

    if table["Venduti"].sum() > 0:
        top = table.loc[table["Venduti"].idxmax()]
        print(f"Evento più venduto: {top['Evento']} ({top['Venduti']} biglietti)")

    if input("\nEsportare il report in CSV? (s/n): ").strip().lower() == "s":
        try:
            table.to_csv(CSV_FILE, index=False, sep=";", decimal=",", float_format="%.2f", encoding="utf-8-sig")
            print("Report salvato in", CSV_FILE)
        except OSError as error:
            print("Impossibile salvare il file:", error)

    scelta = input("\nVuoi visualizzare il grafico dell'incasso? (s/n): ").strip().lower()
    if scelta == "s":
        plt.figure(figsize=(8, 5))
        colori = ["deeppink", "aquamarine", "darkcyan", "palegreen", "lightsalmon", "mediumorchid"]
        plt.bar(table["Evento"], table["Incasso"], color = colori[:len(table)])
        plt.title("Incasso per evento")
        plt.xlabel("Evento")
        plt.ylabel("Incasso")
        plt.tight_layout()
        plt.show()

def ask_category():
    while True:
        choice = input("Categoria (1 Standard, 2 Studente, 3 Senior): ").strip()
        if choice in CATEGORIES:
            return CATEGORIES[choice]
        print("Scelta non valida.")
        
def buy_ticket():
    print("\nACQUISTO BIGLIETTO")
    if not show_events():
        return
    resp = send_request({
        "action":"buy_ticket",
        "event_id": ask_positive("ID evento: ", int), 
        "category": ask_category(), 
    })
    if resp.get("status") == "ok":
         print(f"Biglietto {resp['ticket_code']} - prezzo {resp['final_price']:.2f} euro")
    else:
        print("Errore:", resp.get("message", "Acquisto non riusctio"))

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
                show_events(input("Cerca per nome: ").strip())
            case "2":
                buy_ticket()
            case "3":
                event_id = ask_positive("ID evento su cui testare: ", int)
                n_threads = ask_positive("Quanti acquisti simultanei? (es. 10): ", int)
                simulate_purchases(event_id, n_threads)
            case "0":
                break
            case _:
                print("Scelta non valida, riprova.")