from concurrent.futures import ThreadPoolExecutor
from network import send_request
from collections import Counter

MAX_THREADS = 50

def simulate_purchases(event_id, n_threads):
    def buy_one(i):
        return send_request({
            "action": "buy_ticket",
            "event_id": event_id,
            "category": "Studente" if i % 2 == 0 else "Standard",
        })

    with ThreadPoolExecutor(max_workers=min(n_threads, MAX_THREADS)) as executor:
        results = list(executor.map(buy_one, range(n_threads)))

    ok = sum(r.get("status") == "ok" for r in results)
    print(f"Acquisti riusciti: {ok}, falliti: {n_threads - ok}")
    errors = Counter(r.get("message", "Errore sconosciuto") for r in results if r.get("status") != "ok")
    for message, count in errors.items():
        print(f" {message}: {count}")