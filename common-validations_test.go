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

	if err != common.ErrInvalidAccountNumberLength {
		t.Errorf("Expected ErrInvalidAccountNumberLength, got %v", err)
	}
}

func TestAccountNumberIsMoreThanTwentyDigits(t *testing.T) {
	err := common.IsAccountNumber("123456789012345678901")

	if err == nil {
		t.Errorf("Expected error for account number with more than 20 digits, got nil")
	}

	if err != common.ErrInvalidAccountNumber {
		t.Errorf("Expected ErrInvalidAccountNumber, got %v", err)
	}
}

func TestAccountNumberContainsNonDigits(t *testing.T) {
	err := common.IsAccountNumber("123456789a")

	if err == nil {
		t.Errorf("Expected error for account number with non-digit characters, got nil")
	}

	if err != common.ErrInvalidAccountNumber {
		t.Errorf("Expected ErrInvalidAccountNumber, got %v", err)
	}
}
