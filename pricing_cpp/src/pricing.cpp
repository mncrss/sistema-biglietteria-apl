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

double calcolaPrezzo(const std::string& categoria, double prezzoBase) {
    auto strategy = makeStrategy(categoria);
    return std::round(strategy->apply(prezzoBase) * 100.0) / 100.0;
}