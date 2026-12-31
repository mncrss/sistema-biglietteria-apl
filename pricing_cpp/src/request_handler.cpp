#include "request_handler.hpp"
#include "pricing.hpp"
#include "ticket.hpp"

#include <stdexcept>
#include "nlohmann/json.hpp"

using json = nlohmann::json;

std::string handleRequest(const std::string& jsonLine) {
    try {
        json request = json::parse(jsonLine);

        if (request["action"] == "quote") {
            int eventId = request.at("event_id");
            std::string category = request.at("category");
            double basePrice = request.at("prezzoBase");

            double price = calcolaPrezzo(category, basePrice);

            json response;
            response["status"] = "ok";
            response["final_price"] = price;
            response["ticket_code"] = generateTicketCode(eventId);
            return response.dump();
        }

        json response;
        response["status"] = "error";
        response["message"] = "Azione sconosciuta";
        return response.dump();

    } catch (const std::exception& e) {
        json response;
        response["status"] = "error";
        response["message"] = e.what();
        return response.dump();
    }
}