package events

import "uuid"

type OrderCreated struct {
	OrderID   uuid.UUID
	ProductID uuid.UUID
	Quantity  int
}

func (e OrderCreated) Kind() string {
	// using <type>.<event> allows eazy filtering wile providing a key for type listteners.
	// This can also be used to compose for NATS subjects by replacing the "." by ".<AggregateID>."
	return "orders.created"
}

func (e OrderCreated) AggregateID() uuid.UUID {
	return e.OrderID
}
