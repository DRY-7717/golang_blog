package utils

import (
	"go_blog/utils/validation"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

type RequestTest struct {
	Name     string `validate:"required"`
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=3,max=6"`
}

var validate = validator.New()

func TestValidationTagRequired(t *testing.T) {
	req := RequestTest{
		Name:     "",
		Email:    "",
		Password: "",
	}

	err := validate.Struct(req)

	assert.Error(t, err)

	results := validation.CustomValidator(err)

	assert.NotEmpty(t, results)
	assert.Contains(t, results[0], "Name")
	assert.Contains(t, results[0], "required")

}
func TestValidationTagEmail(t *testing.T) {
	req := RequestTest{
		Name:     "bima",
		Email:    "wicaksanabimaarya@",
		Password: "bimaarya123",
	}

	err := validate.Struct(req)

	assert.Error(t, err)

	results := validation.CustomValidator(err)

	assert.NotEmpty(t, results)
	assert.Contains(t, results[0], "Email")
	assert.Contains(t, results[0], "email")

}

func TestValidationTagMin(t *testing.T) {
	req := RequestTest{
		Name:     "bima",
		Email:    "wicaksanabimaarya@gmail.com",
		Password: "1",
	}

	err := validate.Struct(req)

	assert.Error(t, err)

	results := validation.CustomValidator(err)

	assert.NotEmpty(t, results)
	assert.Contains(t, results[0], "Password")
	assert.Contains(t, results[0], "min")
	assert.Contains(t, results[0], "3")
}

func TestValidationTagMax(t *testing.T) {
	req := RequestTest{
		Name:     "bima",
		Email:    "wicaksanabimaarya@gmail.com",
		Password: "okeokeokeoke",
	}

	err := validate.Struct(req)

	assert.Error(t, err)

	results := validation.CustomValidator(err)

	assert.NotEmpty(t, results)
	assert.Contains(t, results[0], "Password")
	assert.Contains(t, results[0], "max")
	assert.Contains(t, results[0], "6")
}
