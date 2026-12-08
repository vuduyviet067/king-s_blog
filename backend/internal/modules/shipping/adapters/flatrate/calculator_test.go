package flatrate

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vuduyviet067/king-s_blog/backend/internal/modules/shipping/domain"
	"github.com/vuduyviet067/king-s_blog/backend/internal/platform/money"
)

func TestCalculator_Quote(t *testing.T) {
	c, err := New([]domain.Zone{
		{Code: "inner", Name: "Nội thành", Fee: 20000, Provinces: []string{"HN", "HCM"}},
		{Code: "north", Name: "Miền Bắc", Fee: 30000, Provinces: []string{"HP", "QN"}},
	}, 45000)
	require.NoError(t, err)

	tests := map[string]money.VND{"HN": 20000, " hcm ": 20000, "QN": 30000, "CM": 45000}
	for province, want := range tests {
		got, err := c.Quote(context.Background(), domain.Address{ProvinceCode: province})
		require.NoError(t, err)
		assert.Equal(t, want, got, province)
	}
}

func TestNew_RejectsProvinceInTwoZones(t *testing.T) {
	_, err := New([]domain.Zone{
		{Code: "a", Fee: 1, Provinces: []string{"HN"}},
		{Code: "b", Fee: 2, Provinces: []string{"hn"}},
	}, 0)
	require.ErrorContains(t, err, "more than one zone")
}
