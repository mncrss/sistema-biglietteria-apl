#include "request_handler.hpp"
#include "pricing.hpp"
#include "ticket.hpp"

#include <stdexcept>
#include "nlohmann/json.hpp"

using json = nlohmann::json;

static std::string errorResponse(const std::string& message) {
    json response;
    response["status"] = "error";
    response["message"] = message;
    return response.dump();
}

std::string handleRequest(const std::string& jsonLine) {
    try {
        const json request = json::parse(jsonLine);
        if (request.at("action") != "quote") {
            return errorResponse("Azione sconosciuta");
        }

        const int eventId = request.at("event_id").get<int>();
        const double price = calcolaPrezzo(request.at("category").get<std::string>(), request.at("prezzoBase").get<double>(), request.at("seats_sold").get<int>(), request.at("seats_total").get<int>());

        json response;
        response["status"] = "ok";
        response["final_price"] = price;
        response["ticket_code"] = generateTicketCode(eventId);
        return response.dump();
    } catch (const json::exception&) {
        return errorResponse("Richiesta non valida");
    } catch (const std::invalid_argument& error) {
        return errorResponse(error.what());
    }
}