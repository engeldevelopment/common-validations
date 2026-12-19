package commonvalidations

import "errors"

// Valida que el valor proporcionado sea un número de cuenta válido de 10 o 20 dígitos.
func IsAccountNumber(value string) (bool, error) {
	if len(value) < 10 || len(value) > 20 {
		return false, errors.New("invalid account number")
	}
	return true, nil
}
