package commonvalidations

import (
	"errors"
	"strconv"
)

var ErrInvalidAccountNumber = errors.New("invalid account number")
var ErrInvalidAccountNumberLength = errors.New("invalid account number length")

// Valida que el valor proporcionado sea un número de cuenta válido de 10 o 20 dígitos.
func IsAccountNumber(value string) error {

	if _, err := strconv.Atoi(value); err != nil {
		return ErrInvalidAccountNumber
	}

	if len(value) < 10 || len(value) > 20 {
		return ErrInvalidAccountNumberLength
	}

	return nil
}
