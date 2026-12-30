#include "pricing.hpp"
#include "ticket.hpp"

#include <winsock2.h>

#include <iomanip>
#include <iostream>
#include <sstream>
#include <stdexcept>
#include <string>

constexpr int PORT = 9090;
constexpr int BUFFER_SIZE = 1024;

std::string handleRequest(const std::string& line) {
    std::istringstream input(line);
    int eventId = 0;
    double prezzoBase = 0.0;
    std::string categoria;

    if (!(input >> eventId >> prezzoBase >> categoria)) {
        return "Error: Formato richiesta non valido\n";
    }

    try {
        double prezzoFinale = calcolaPrezzo(categoria, prezzoBase);
        std::string codice = generateTicketCode(eventId);

        std::ostringstream output;
        output << "OK " << codice << " " << std::fixed << std::setprecision(2) << prezzoFinale << '\n';
        return output.str();
    } catch (const std::exception& e) {
        return std::string("Error ") + e.what() + '\n';
    }
}

int main() {
    WSADATA wsaData{};
    if (WSAStartup(MAKEWORD(2, 2), &wsaData) != 0) {
        std::cerr << "Errore inizializzazione Winsock\n";
        return 1;
    }

    SOCKET serverSocket = socket(AF_INET, SOCK_STREAM, 0);
    if (serverSocket == INVALID_SOCKET) {
        std::cerr << "Errore creazione socket\n";
        WSACleanup();
        return 1;
    }

    sockaddr_in serverAddr{};
    serverAddr.sin_family = AF_INET;
    serverAddr.sin_addr.s_addr = INADDR_ANY;
    serverAddr.sin_port = htons(PORT);

    if (bind(serverSocket, reinterpret_cast<sockaddr*>(&serverAddr), sizeof(serverAddr)) == SOCKET_ERROR) {
        std::cerr << "Errore bind sulla porta " << PORT << '\n';
        closesocket(serverSocket);
        WSACleanup();
        return 1;
    }

    if (listen(serverSocket, SOMAXCONN) == SOCKET_ERROR) {
        std::cerr << "Errore listen\n";
        closesocket(serverSocket);
        WSACleanup();
        return 1;
    }

    std::cout << "Microservizio pricing C++ in ascolto sulla porta " << PORT << "...\n";

    while (true) {
        SOCKET clientSocket = accept(serverSocket, nullptr, nullptr);
        if (clientSocket == INVALID_SOCKET) {
            std::cerr << "Errore accept\n";
            continue;
        }

        char buffer[BUFFER_SIZE]{};
        int bytesReceived = recv(clientSocket, buffer, BUFFER_SIZE - 1, 0);
        if (bytesReceived > 0) {
            std::string request(buffer, static_cast<std::size_t>(bytesReceived));
            std::string response = handleRequest(request);
            send(clientSocket, response.c_str(), static_cast<int>(response.size()), 0);
        }

        closesocket(clientSocket);
    }

    closesocket(serverSocket);
    WSACleanup();
    return 0;
}