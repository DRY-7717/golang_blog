package conv

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringToInt64(t *testing.T) {
	t.Run("valid positive integer", func(t *testing.T) {
		val, err := StringToInt64("42")
		assert.NoError(t, err)
		assert.Equal(t, int64(42), val)
	})

	t.Run("valid negative integer", func(t *testing.T) {
		val, err := StringToInt64("-100")
		assert.NoError(t, err)
		assert.Equal(t, int64(-100), val)
	})

	t.Run("invalid non-numeric string", func(t *testing.T) {
		val, err := StringToInt64("abc")
		assert.Error(t, err)
		assert.Equal(t, int64(0), val)
	})

	t.Run("overflow int64", func(t *testing.T) {
		val, err := StringToInt64("99999999999999999999999")
		assert.Error(t, err)
		assert.Equal(t, int64(0), val)
	})
}

