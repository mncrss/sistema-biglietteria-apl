#include "pricing.hpp"
#include <cmath>
#include <stdexcept>

double StandardDiscount::apply(double prezzoBase) const{
    return prezzoBase;
}

double StudentDiscount::apply(double prezzoBase) const{
    return prezzoBase * 0.8;
}

double SeniorDiscount::apply(double prezzoBase) const{
    return prezzoBase * 0.7;
}

std::unique_ptr<DiscountStrategy> makeStrategy(const std::string& categoria) {
    if (categoria == "Standard") {
        return std::make_unique<StandardDiscount>();
    }
    if (categoria == "Studente") {
        return std::make_unique<StudentDiscount>();
    }
    if (categoria == "Senior") {
        return std::make_unique<SeniorDiscount>();
    }
    return nullptr;
}

double calcolaPrezzo(const std::string& categoria, double prezzoBase, int postiVenduti, int postiTotali) {
    if (prezzoBase <= 0) {
        throw std::invalid_argument("Prezzo non valido");
    }
    if (postiTotali <= 0 || postiVenduti < 0 || postiVenduti > postiTotali) {
    throw std::invalid_argument("Numero di posti non valido");
    }
    auto strategy = makeStrategy(categoria);
    if (!strategy) {
        throw std::invalid_argument("Categoria non valida");
    }
    double prezzo = strategy->apply(prezzoBase);
    if (postiVenduti * 100LL >= postiTotali * 80LL) {
        prezzo *= 1.2;
    }
    return std::round(prezzo * 100.0) / 100.0;
    }