#include "ticket.hpp"
#include <random>

std::string generateTicketCode(int eventId) {
    static const std::string alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789";

    thread_local std::mt19937 generator{std::random_device{}()};
    std::uniform_int_distribution<std::size_t> distribution(0, alphabet.size() - 1);

    std::string code = "TKT-" + std::to_string(eventId) + "-";
    for (int i = 0; i < 8; i++) {
        code += alphabet[distribution(generator)];
    }
    return code;
}
