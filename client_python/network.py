import json
import socket

from mock_server import handle_request

HOST = "127.0.0.1"
PORT = 8080
USE_MOCK = False

def send_request(request):
    if USE_MOCK:
        return handle_request(request)

    try:
        with socket.create_connection((HOST, PORT), timeout=5) as sock:
            sock.sendall((json.dumps(request) + "\n").encode("utf-8"))
            with sock.makefile("r", encoding="utf-8") as stream:
                return json.loads(stream.readline())
    except OSError as error:
        return {"status": "error", "message": f"Errore di connessione: {error}"}
    except ValueError:
        return {"status": "error", "message": "Risposta del server non valida"}
