import threading

_users = {
    "admin": {"password": "1234", "role": "organizzatore"},
    "monica": {"password": "1234", "role": "cliente"},
}
_discount = {"Standard": 1.0, "Studente": 0.8, "Senior": 0.7}
_events = []
_lock = threading.Lock() 

def handle_request(request):
    action = request["action"]

    match action:
        case "login":
            user = _users.get(request["username"])
            if user is None or user["password"] != request["password"]:
                return {"status": "error", "message": "Credenziali errate"}
            return {"status": "ok", "role": user["role"]}
        
        case _:
            return {"status": "error", "message": "Azione sconosciuta"}
