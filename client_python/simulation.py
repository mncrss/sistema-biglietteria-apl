from concurrent.futures import ThreadPoolExecutor
from network import send_request
from collections import Counter
import time

MAX_THREADS = 50

def simulate_purchases(event_id, n_threads):
    categories = ("Standard", "Studente", "Senior")

    def buy_one(i):
        return send_request({
            "action": "buy_ticket",
            "event_id": event_id,
            "category": categories[i % len(categories)],
        })

    start = time.perf_counter()
    with ThreadPoolExecutor(max_workers=min(n_threads, MAX_THREADS)) as executor:
        results = list(executor.map(buy_one, range(n_threads)))
    tempo_tot = time.perf_counter() - start

    ok = sum(r.get("status") == "ok" for r in results)
    print(f"Acquisti riusciti: {ok}, falliti: {n_threads - ok}")
    print(f"Tempo totale: {tempo_tot * 1000:.2f} ms (media: {(tempo_tot * 1000) / n_threads:.2f} ms/richiesta)")
    errors = Counter(r.get("message", "Errore sconosciuto") for r in results if r.get("status") != "ok")
    for message, count in errors.items():
        print(f" {message}: {count}")