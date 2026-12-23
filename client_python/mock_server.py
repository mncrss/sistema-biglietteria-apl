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
        case "create_event":
            with _lock:
                new_id = len(_events) + 1
                event = {
                    "id": new_id,
                    "name": request["name"],
                    "location": request["location"],
                    "date": request["date"],
                    "price": request["price"],
                    "seats_available": request["seats"],
                    "seats_sold": 0,
                    "revenue": 0.0,
                }
                _events.append(event)
            return {"status": "ok", "event_id": new_id}
        case "list_events":
            query = request.get("query", "").lower()
            filtered = [e for e in _events if query in e["name"].lower()]
            return {"status": "ok", "events": filtered}
        case "sales_report":
            report = [{"name": e["name"], "sold": e["seats_sold"], "revenue": round(e["revenue"], 2)}
                        for e in _events
                    ]
            return {"status": "ok", "report": report}
        case _:
            return {"status": "error", "message": "Azione sconosciuta"}

