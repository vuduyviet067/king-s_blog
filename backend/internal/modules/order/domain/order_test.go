package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

var t0 = time.Date(2026, 12, 7, 3, 0, 0, 0, time.UTC)

func newTestOrder(t *testing.T) *Order {
	t.Helper()
	o, err := NewOrder(uuid.New(), "KB-0001", []Item{
		{VariantID: uuid.New(), SKU: "MUG-01", ProductName: "Mug", UnitPrice: 120000, Quantity: 2},
		{VariantID: uuid.New(), SKU: "TEE-M", ProductName: "T-shirt", UnitPrice: 250000, Quantity: 1},
	}, 30000, "cod", t0)
	require.NoError(t, err)
	return o
}

func TestNewOrder_ComputesTotalsAndStartsPending(t *testing.T) {
	o := newTestOrder(t)

	assert.Equal(t, StatusPending, o.Status)
	assert.Equal(t, money.VND(490000), o.Subtotal())
	assert.Equal(t, money.VND(520000), o.Total())
	require.Len(t, o.History, 1)
	assert.Equal(t, StatusPending, o.History[0].To)
	assert.Empty(t, o.PullEvents())
}

func TestNewOrder_Validation(t *testing.T) {
	_, err := NewOrder(uuid.New(), "", nil, -1, "", t0)
	require.ErrorIs(t, err, apperr.ErrValidation)

	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	assert.Contains(t, ae.Details, "code")
	assert.Contains(t, ae.Details, "items")
	assert.Contains(t, ae.Details, "shippingFee")
	assert.Contains(t, ae.Details, "paymentMethod")

	_, err = NewOrder(uuid.New(), "KB-1", []Item{{SKU: "X", UnitPrice: 1, Quantity: 0}}, 0, "cod", t0)
	require.ErrorAs(t, err, &ae)
	assert.Contains(t, ae.Details, "items[0].quantity")
}

func TestOrder_HappyPath(t *testing.T) {
	o := newTestOrder(t)

	require.NoError(t, o.Confirm(t0.Add(time.Hour)))
	evs := o.PullEvents()
	require.Len(t, evs, 1)
	assert.Equal(t, "order.confirmed", evs[0].EventName())

	require.NoError(t, o.Ship(t0.Add(2*time.Hour)))
	require.NoError(t, o.Deliver(t0.Add(48*time.Hour)))
	assert.Equal(t, StatusDelivered, o.Status)
	assert.Len(t, o.History, 4)
	assert.Empty(t, o.PullEvents(), "ship/deliver raise no stock events")
}

func TestOrder_CancelPendingDoesNotRestock(t *testing.T) {
	o := newTestOrder(t)

	require.NoError(t, o.Cancel(t0, "customer changed mind"))
	evs := o.PullEvents()
	require.Len(t, evs, 1)
	cancelled := evs[0].(OrderCancelled)
	assert.False(t, cancelled.Restock)
	assert.Equal(t, "customer changed mind", o.History[len(o.History)-1].Reason)
}

func TestOrder_CancelConfirmedRestocks(t *testing.T) {
	o := newTestOrder(t)
	require.NoError(t, o.Confirm(t0))
	o.PullEvents()

	require.NoError(t, o.Cancel(t0, "out of stock"))
	evs := o.PullEvents()
	require.Len(t, evs, 1)
	assert.True(t, evs[0].(OrderCancelled).Restock)
}

func TestOrder_ReturnDeliveredRestocks(t *testing.T) {
	o := newTestOrder(t)
	require.NoError(t, o.Confirm(t0))
	require.NoError(t, o.Ship(t0))
	require.NoError(t, o.Deliver(t0))
	o.PullEvents()

	require.NoError(t, o.Return(t0, "damaged"))
	evs := o.PullEvents()
	require.Len(t, evs, 1)
	assert.Equal(t, "order.returned", evs[0].EventName())
	assert.Equal(t, StatusReturned, o.Status)
}

func TestOrder_RejectsInvalidTransitions(t *testing.T) {
	tests := []struct {
		name  string
		setup func(o *Order)
		act   func(o *Order) error
	}{
		{"ship pending", func(*Order) {}, func(o *Order) error { return o.Ship(t0) }},
		{"deliver pending", func(*Order) {}, func(o *Order) error { return o.Deliver(t0) }},
		{"return pending", func(*Order) {}, func(o *Order) error { return o.Return(t0, "") }},
		{"confirm twice", func(o *Order) { _ = o.Confirm(t0) }, func(o *Order) error { return o.Confirm(t0) }},
		{"cancel shipping", func(o *Order) { _ = o.Confirm(t0); _ = o.Ship(t0) }, func(o *Order) error { return o.Cancel(t0, "") }},
		{"cancel delivered", func(o *Order) { _ = o.Confirm(t0); _ = o.Ship(t0); _ = o.Deliver(t0) }, func(o *Order) error { return o.Cancel(t0, "") }},
		{"confirm cancelled", func(o *Order) { _ = o.Cancel(t0, "") }, func(o *Order) error { return o.Confirm(t0) }},
		{"ship returned", func(o *Order) {
			_ = o.Confirm(t0)
			_ = o.Ship(t0)
			_ = o.Deliver(t0)
			_ = o.Return(t0, "")
		}, func(o *Order) error { return o.Ship(t0) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newTestOrder(t)
			tt.setup(o)
			o.PullEvents()
			before := o.Status
			historyLen := len(o.History)

			err := tt.act(o)

			require.Error(t, err)
			assert.True(t, IsInvalidTransition(err))
			assert.ErrorIs(t, err, apperr.ErrConflict)
			assert.Equal(t, before, o.Status, "status must not change")
			assert.Len(t, o.History, historyLen, "history must not change")
			assert.Empty(t, o.PullEvents(), "no events on rejected transition")
		})
	}
}
