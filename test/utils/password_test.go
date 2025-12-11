package utils

import (
	"go_blog/utils/conv"
	"testing"

	"github.com/stretchr/testify/assert"
)

var password = "password"

func TestPasswordGenerateSuccess(t *testing.T) {

	hash, err := conv.GenerateHash(password, conv.DefaultParams)

	assert.NoError(t, err)

	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	hash2, _ := conv.GenerateHash(password, conv.DefaultParams)

	assert.NotEqual(t, hash2, hash)

}

func TestPasswordGenerateFailed(t *testing.T) {
	assert.Panics(t, func() {
		_, _ = conv.GenerateHash(password, nil)

	})
}

func TestPasswordVerifySuccess(t *testing.T) {

	hash, err := conv.GenerateHash(password, conv.DefaultParams)
	assert.NoError(t, err)

	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	result := conv.VerifyPassword("password", hash)

	assert.True(t, result)
}

func TestPasswordVerifyFailed(t *testing.T) {
	hash, err := conv.GenerateHash(password, conv.DefaultParams)
	assert.NoError(t, err)

	assert.Contains(t, hash, "$argon2id")
	assert.NotEmpty(t, hash)

	result := conv.VerifyPassword("passwordsss", hash)

	assert.False(t, result)
}
