from getpass import getpass
from network import send_request
from menus import menu_organizzatore, menu_cliente

def main():
    while True:
        print("\n=== SISTEMA BIGLIETTERIA ===")
        print("1. Login")
        print("0. Esci")
        scelta = input("Scelta: ").strip()

        match scelta:
            case "1":
                username = input("Username: ").strip()
                password = getpass("Password: ")
                resp = send_request({
                    "action":"login",
                    "username":username,
                    "password":password,
                })
                if resp.get("status") == "ok":
                    role = resp.get("role")
                    print(f"Benvenuto {username} (ruolo: {role})!")
                    if role == "organizzatore":
                        menu_organizzatore()
                    else:
                        menu_cliente()
                else:
                    print("Errore:", resp.get("message", "Login fallito"))
            case "0":
                print("Arrivederci!")
                break
            case _:
                print("Scelta non valida, riprova.")

if __name__ == "__main__":
    main()