package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	type TestStruct struct {
		Name string `validate:"required"`
	}

	s := TestStruct{Name: ""}
	err := Validate.Struct(s)
	assert.Error(t, err)

	s.Name = "test"
	err = Validate.Struct(s)
	assert.NoError(t, err)
}
