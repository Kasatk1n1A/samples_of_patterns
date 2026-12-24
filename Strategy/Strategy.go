package strategy

import (
	"fmt"
)

type PaymentStrategy interface {
	Pay(amount float64) error
}

type CreditCardPayment struct{}

func (c *CreditCardPayment) Pay(amount float64) error {
	fmt.Printf("Processing credit card payment of $%.2f\n", amount)
	return nil
}

type PayPalPayment struct{}

func (p *PayPalPayment) Pay(amount float64) error {
	fmt.Printf("Processing PayPal payment of $%.2f\n", amount)
	return nil
}

type BitcoinPayment struct{}

func (b *BitcoinPayment) Pay(amount float64) error {
	fmt.Printf("Processing Bitcoin payment of $%.2f\n", amount)
	return nil
}

type PaymentService struct {
	strategy PaymentStrategy
}

func NewPaymentService(strategy PaymentStrategy) *PaymentService {
	return &PaymentService{strategy: strategy}
}

func (p *PaymentService) SetStrategy(strategy PaymentStrategy) {
	p.strategy = strategy
}

func (p *PaymentService) Pay(amount float64) error {
	if p.strategy == nil {
		return fmt.Errorf("payment strategy not set")
	}

	if amount <= 0 {
		return fmt.Errorf("invalid payment amount: %.2f", amount)
	}

	return p.strategy.Pay(amount)
}

func StrategyRun() {

	var choice int
	var paymentService *PaymentService

	fmt.Println("Select a payment method:")
	fmt.Println("1. Credit Card")
	fmt.Println("2. PayPal")
	fmt.Println("3. Bitcoin")
	fmt.Print("Enter your choice: ")
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		paymentService = NewPaymentService(&CreditCardPayment{})
	case 2:
		paymentService = NewPaymentService(&PayPalPayment{})
	case 3:
		paymentService = NewPaymentService(&BitcoinPayment{})
	default:
		fmt.Println("Invalid choice")
		return
	}

	var amount float64
	fmt.Print("Enter the amount to pay: ")
	fmt.Scanln(&amount)

	err := paymentService.Pay(amount)
	if err != nil {
		fmt.Println("Payment failed:", err)
	} else {
		fmt.Println("Payment successful!")
	}
}
