package money

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVND(t *testing.T) {
	v, err := NewVND(150000)
	require.NoError(t, err)
	assert.Equal(t, int64(150000), v.Int64())

	_, err = NewVND(-1)
	require.ErrorIs(t, err, ErrNegative)
}

func TestVND_Arithmetic(t *testing.T) {
	price := VND(125000)
	assert.Equal(t, VND(375000), price.Mul(3))
	assert.Equal(t, VND(155000), price.Add(VND(30000)))
}

func TestVND_String(t *testing.T) {
	tests := map[VND]string{
		0:          "0 ₫",
		999:        "999 ₫",
		1000:       "1.000 ₫",
		1250000:    "1.250.000 ₫",
		1000000000: "1.000.000.000 ₫",
		-25000:     "-25.000 ₫",
	}
	for in, want := range tests {
		assert.Equal(t, want, in.String())
	}
}
