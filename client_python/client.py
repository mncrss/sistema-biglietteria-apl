def send_request(payload: dict):

def menu_organizzatore():
    while True:
        print("\n--- MENU ORGANIZZATORE ---")
        print("1. Inserisci nuovo evento")
        print("2. Visualizza catalogo eventi")
        print("3. Report vendite")
        print("0. Esci")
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
            case _:
                print("Scelta non valida, riprova.")