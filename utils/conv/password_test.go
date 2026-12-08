package conv

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var password = "password"

func TestPasswordGenerateSuccess(t *testing.T) {
	hash, err := GenerateHash(password, DefaultParams)

	assert.NoError(t, err)
	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	hash2, _ := GenerateHash(password, DefaultParams)

	assert.NotEqual(t, hash2, hash)
}

func TestPasswordGenerateFailed(t *testing.T) {
	assert.Panics(t, func() {
		_, _ = GenerateHash(password, nil)
	})
}

func TestPasswordVerifySuccess(t *testing.T) {
	hash, err := GenerateHash(password, DefaultParams)
	assert.NoError(t, err)

	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	result := VerifyPassword("password", hash)

	assert.True(t, result)
}

func TestPasswordVerifyFailed(t *testing.T) {
	hash, err := GenerateHash(password, DefaultParams)
	assert.NoError(t, err)

	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	result := VerifyPassword("passwordsss", hash)

	assert.False(t, result)
}

func TestPasswordVerifyInvalidHashes(t *testing.T) {
	tests := []struct {
		name string
		hash string
	}{
		{
			name: "invalid format - wrong number of parts",
			hash: "$argon2id$v=19$m=65536",
		},
		{
			name: "invalid version format",
			hash: "$argon2id$v=abc$m=65536,t=3,p=2$c2FsdA$aGFzaA",
		},
		{
			name: "incompatible argon2 version",
			hash: "$argon2id$v=18$m=65536,t=3,p=2$c2FsdA$aGFzaA",
		},
		{
			name: "invalid params format",
			hash: "$argon2id$v=19$invalid_params$c2FsdA$aGFzaA",
		},
		{
			name: "invalid base64 salt",
			hash: "$argon2id$v=19$m=65536,t=3,p=2$!!!$aGFzaA",
		},
		{
			name: "invalid base64 hash",
			hash: "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$!!!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.False(t, VerifyPassword(password, tt.hash))
		})
	}
}
