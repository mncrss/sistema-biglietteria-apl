#include "request_handler.hpp"

#include <winsock2.h>
#include <iostream>
#include <string>

constexpr int PORT = 9090;
constexpr int BUFFER_SIZE = 1024;

static std::string readLine(SOCKET clientSocket) {
    std::string line;
    char buffer[BUFFER_SIZE];
    while (line.find('\n') == std::string::npos && line.size() < 8192) {
        int received = recv(clientSocket, buffer, BUFFER_SIZE, 0);
        if (received <= 0) {
            break;
        }
        line.append(buffer, static_cast<std::size_t>(received));
    }
    return line;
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
    serverAddr.sin_addr.s_addr = inet_addr("127.0.0.1");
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
        std::string request = readLine(clientSocket);
        if (!request.empty()) {
            std::string response = handleRequest(request) + "\n";
            send(clientSocket, response.c_str(), static_cast<int>(response.size()), 0);
        }
        closesocket(clientSocket);
    }
    closesocket(serverSocket);
    WSACleanup();
    return 0;
}