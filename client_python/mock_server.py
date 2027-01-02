import threading
import uuid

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
                    "event_id": new_id,
                    "name": request["name"],
                    "location": request["location"],
                    "date": request["date"],
                    "price": float(request["price"]),
                    "seats_available": int(request["seats"]),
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
        case "buy_ticket":
            event_id = request["event_id"]
            category = request["category"]
            with _lock:    
                for e in _events:
                    if e["event_id"] != event_id:
                        continue
                    if e["seats_available"] <= 0:
                        return {"status": "error", "message": "Posti esauriti"}
                    if category not in _discount: 
                        return {"status": "error", "message": "Categoria non valida"}
                    price = e["price"] * _discount[category]
                    total = e["seats_available"] + e["seats_sold"]
                    if e["seats_sold"] * 100 >= total * 80:
                        price *= 1.2
                    final_price = round(price, 2)
                    e["seats_available"] -= 1
                    e["seats_sold"] += 1
                    e["revenue"] += final_price
                    code = uuid.uuid4().hex[:8].upper()
                    return {"status": "ok", "ticket_code": code, "final_price": final_price}
            return {"status": "error", "message": "Evento non trovato"}
        case _:
            return {"status": "error", "message": "Azione sconosciuta"}

