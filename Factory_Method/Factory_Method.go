package FactoryMethod

import (
	"fmt"
)

type Transport interface {
	Deliver() string
}

type Truck struct{}

func (t *Truck) Deliver() string {
	return "Delivering by truck"
}

type Ship struct{}

func (s *Ship) Deliver() string {
	return "Delivering by ship"
}

type TransportFactory interface {
	CreateTransport() Transport
}

type TruckFactory struct{}

func (tf *TruckFactory) CreateTransport() Transport {
	return &Truck{}
}

type ShipFactory struct{}

func (sf *ShipFactory) CreateTransport() Transport {
	return &Ship{}
}

func PlanDelivery(factory TransportFactory) {
	transport := factory.CreateTransport()
	fmt.Println(transport.Deliver())
}

func Run() {

	var choice int

	fmt.Println("Select a delivery method:")
	fmt.Println("1. Truck")
	fmt.Println("2. Ship")
	fmt.Print("Enter your choice: ")
	fmt.Scanln(&choice)

	switch choice {
	case 1:
		PlanDelivery(&TruckFactory{})
	case 2:
		PlanDelivery(&ShipFactory{})
	default:
		fmt.Println("Invalid choice")
		return
	}
}
