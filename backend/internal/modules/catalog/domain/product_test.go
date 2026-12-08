package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/apperr"
)

func TestNewVariant(t *testing.T) {
	v, err := NewVariant(uuid.New(), "  MUG-01 ", 120000, 5)
	require.NoError(t, err)
	assert.Equal(t, "MUG-01", v.SKU)

	_, err = NewVariant(uuid.New(), "", -1, -1)
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	assert.Equal(t, map[string]string{
		"sku": "required", "price": "must not be negative", "stock": "must not be negative",
	}, ae.Details)
}

func TestVariant_DeductAndRestore(t *testing.T) {
	v, err := NewVariant(uuid.New(), "MUG-01", 120000, 3)
	require.NoError(t, err)

	require.NoError(t, v.Deduct(2))
	assert.Equal(t, 1, v.Stock)

	err = v.Deduct(2)
	require.ErrorIs(t, err, ErrInsufficientStock)
	require.ErrorIs(t, err, apperr.ErrConflict)
	assert.Equal(t, 1, v.Stock, "failed deduction must not change stock")

	require.NoError(t, v.Restore(2))
	assert.Equal(t, 3, v.Stock)

	require.ErrorIs(t, v.Deduct(0), apperr.ErrValidation)
	require.ErrorIs(t, v.Restore(-1), apperr.ErrValidation)
}
