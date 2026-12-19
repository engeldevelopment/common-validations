package commonvalidations

import "errors"

var ErrInvalidAccountNumber = errors.New("invalid account number")

// Valida que el valor proporcionado sea un número de cuenta válido de 10 o 20 dígitos.
func IsAccountNumber(value string) error {
	if len(value) < 10 || len(value) > 20 {
		return ErrInvalidAccountNumber
	}
	return nil
}
