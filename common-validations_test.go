package commonvalidations_test

import (
	"testing"

	common "github.com/engeldevelopment/common-validations"
)

func TestValidateThatValueIsAccountNumber(t *testing.T) {

	err := common.IsAccountNumber("12345678910")

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestAccountNumberIsLessThanTenDigits(t *testing.T) {
	err := common.IsAccountNumber("123456789")

	if err == nil {
		t.Errorf("Expected error for account number with less than 10 digits, got nil")
	}

	if err != common.ErrInvalidAccountNumber {
		t.Errorf("Expected ErrInvalidAccountNumber, got %v", err)
	}
}
