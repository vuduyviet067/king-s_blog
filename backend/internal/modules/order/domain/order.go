// Package domain holds the Order aggregate and its state machine (Phase 4 skeleton).
//
// Allowed transitions:
//
//	pending   -> confirmed -> shipping -> delivered -> returned
//	pending   -> cancelled
//	confirmed -> cancelled
//
// Stock is deducted when an order is confirmed and restored when a confirmed order is
// cancelled or a delivered order is returned. The aggregate does not touch stock itself;
// it records domain events that the catalog module reacts to.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/events"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

// Status is an order lifecycle state.
type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusShipping  Status = "shipping"
	StatusDelivered Status = "delivered"
	StatusCancelled Status = "cancelled"
	StatusReturned  Status = "returned"
)

var transitions = map[Status][]Status{
	StatusPending:   {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusShipping, StatusCancelled},
	StatusShipping:  {StatusDelivered},
	StatusDelivered: {StatusReturned},
}

// CanTransitionTo reports whether s -> next is allowed.
func (s Status) CanTransitionTo(next Status) bool {
	for _, allowed := range transitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// ErrInvalidTransition is wrapped when a status change is not allowed.
var ErrInvalidTransition = apperr.New(apperr.ErrConflict, "order_invalid_transition", "Order status change not allowed.")

// Item is a snapshot of a product variant at purchase time; later catalog changes
// (rename, price change) never alter existing orders.
type Item struct {
	VariantID   uuid.UUID
	SKU         string
	ProductName string
	UnitPrice   money.VND
	Quantity    int
}

// Subtotal returns UnitPrice * Quantity.
func (i Item) Subtotal() money.VND { return i.UnitPrice.Mul(i.Quantity) }

// StatusChange is one entry of the order's audit trail (order_status_history).
type StatusChange struct {
	From   Status
	To     Status
	At     time.Time
	Reason string
}

// Order is the aggregate root. Change its status only through its methods.
type Order struct {
	ID            uuid.UUID
	Code          string
	Status        Status
	Items         []Item
	ShippingFee   money.VND
	PaymentMethod string
	CreatedAt     time.Time
	History       []StatusChange

	pending []events.Event
}

// NewOrder creates a pending order after validating its items.
func NewOrder(id uuid.UUID, code string, items []Item, shippingFee money.VND, paymentMethod string, at time.Time) (*Order, error) {
	details := map[string]string{}
	if strings.TrimSpace(code) == "" {
		details["code"] = "required"
	}
	if len(items) == 0 {
		details["items"] = "at least one item required"
	}
	for i, it := range items {
		if it.Quantity <= 0 {
			details[fmt.Sprintf("items[%d].quantity", i)] = "must be positive"
		}
		if it.UnitPrice < 0 {
			details[fmt.Sprintf("items[%d].unitPrice", i)] = "must not be negative"
		}
	}
	if shippingFee < 0 {
		details["shippingFee"] = "must not be negative"
	}
	if strings.TrimSpace(paymentMethod) == "" {
		details["paymentMethod"] = "required"
	}
	if len(details) > 0 {
		return nil, apperr.Validation("invalid order", details)
	}

	return &Order{
		ID:            id,
		Code:          code,
		Status:        StatusPending,
		Items:         append([]Item(nil), items...),
		ShippingFee:   shippingFee,
		PaymentMethod: paymentMethod,
		CreatedAt:     at,
		History:       []StatusChange{{From: "", To: StatusPending, At: at}},
	}, nil
}

// Subtotal is the sum of item subtotals.
func (o *Order) Subtotal() money.VND {
	var sum money.VND
	for _, it := range o.Items {
		sum = sum.Add(it.Subtotal())
	}
	return sum
}

// Total is Subtotal + ShippingFee.
func (o *Order) Total() money.VND { return o.Subtotal().Add(o.ShippingFee) }

// Confirm moves pending -> confirmed and requests stock deduction.
func (o *Order) Confirm(at time.Time) error {
	if err := o.transition(StatusConfirmed, at, ""); err != nil {
		return err
	}
	o.record(OrderConfirmed{OrderID: o.ID, Items: o.Items})
	return nil
}

// Ship moves confirmed -> shipping.
func (o *Order) Ship(at time.Time) error { return o.transition(StatusShipping, at, "") }

// Deliver moves shipping -> delivered.
func (o *Order) Deliver(at time.Time) error { return o.transition(StatusDelivered, at, "") }

// Cancel moves pending|confirmed -> cancelled. Stock is restored only if it was deducted.
func (o *Order) Cancel(at time.Time, reason string) error {
	wasConfirmed := o.Status == StatusConfirmed
	if err := o.transition(StatusCancelled, at, reason); err != nil {
		return err
	}
	o.record(OrderCancelled{OrderID: o.ID, Items: o.Items, Restock: wasConfirmed})
	return nil
}

// Return moves delivered -> returned and restores stock.
func (o *Order) Return(at time.Time, reason string) error {
	if err := o.transition(StatusReturned, at, reason); err != nil {
		return err
	}
	o.record(OrderReturned{OrderID: o.ID, Items: o.Items})
	return nil
}

// PullEvents returns and clears the events recorded since the last call.
func (o *Order) PullEvents() []events.Event {
	evs := o.pending
	o.pending = nil
	return evs
}

func (o *Order) transition(to Status, at time.Time, reason string) error {
	if !o.Status.CanTransitionTo(to) {
		return fmt.Errorf("%s -> %s: %w", o.Status, to, ErrInvalidTransition)
	}
	o.History = append(o.History, StatusChange{From: o.Status, To: to, At: at, Reason: reason})
	o.Status = to
	return nil
}

func (o *Order) record(e events.Event) { o.pending = append(o.pending, e) }

// IsInvalidTransition reports whether err is a rejected status change.
func IsInvalidTransition(err error) bool { return errors.Is(err, ErrInvalidTransition) }
