package domain

import "github.com/google/uuid"

// OrderConfirmed asks the catalog to deduct stock for Items.
type OrderConfirmed struct {
	OrderID uuid.UUID
	Items   []Item
}

// EventName implements events.Event.
func (OrderConfirmed) EventName() string { return "order.confirmed" }

// OrderCancelled is raised on cancellation. Restock is true when stock had been deducted.
type OrderCancelled struct {
	OrderID uuid.UUID
	Items   []Item
	Restock bool
}

// EventName implements events.Event.
func (OrderCancelled) EventName() string { return "order.cancelled" }

// OrderReturned asks the catalog to restore stock for Items.
type OrderReturned struct {
	OrderID uuid.UUID
	Items   []Item
}

// EventName implements events.Event.
func (OrderReturned) EventName() string { return "order.returned" }
