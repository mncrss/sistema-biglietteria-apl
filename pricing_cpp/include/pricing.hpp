#pragma once
#include <string>
#include <memory>

class DiscountStrategy{
    public:
        virtual ~DiscountStrategy() = default;
        virtual double apply(double prezzoBase) const = 0;
};

class StandardDiscount : public DiscountStrategy{
    public:
        double apply(double prezzoBase) const override;
};

class StudentDiscount : public DiscountStrategy{
    public:
        double apply(double prezzoBase) const override;
};

class SeniorDiscount : public DiscountStrategy{
    public:
        double apply(double prezzoBase) const override;
};

std::unique_ptr<DiscountStrategy> makeStrategy(const std::string& categoria);
double calcolaPrezzo(const std::string& categoria, double prezzoBase, int postiVenduti, int postiTotali);