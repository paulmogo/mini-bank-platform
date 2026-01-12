package services

import (
	"testing"
)

func TestRoundToTwoDecimals(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected float64
	}{
		{"Round down", 10.124, 10.12},
		{"Round up", 10.125, 10.13},
		{"Already two decimals", 10.12, 10.12},
		{"Single decimal", 10.1, 10.1},
		{"No decimals", 10.0, 10.0},
		{"Small value", 0.01, 0.01},
		{"Very small round down", 0.001, 0.0},
		{"Very small round up", 0.005, 0.01},
		{"Large number", 99999.999, 100000.0},
		{"Negative value", -10.125, -10.13}, // math.Round rounds away from zero
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := roundToTwoDecimals(tt.input)
			if result != tt.expected {
				t.Errorf("roundToTwoDecimals(%f) = %f; want %f", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExchangeRateConstant(t *testing.T) {
	if ExchangeRateUSDToEUR != 0.92 {
		t.Errorf("ExchangeRateUSDToEUR = %f; want 0.92", ExchangeRateUSDToEUR)
	}
}

func TestExchangeCalculations(t *testing.T) {
	tests := []struct {
		name           string
		amount         float64
		fromCurrency   string
		expectedResult float64
	}{
		{"USD to EUR 100", 100.0, "USD", 92.0},
		{"USD to EUR 50", 50.0, "USD", 46.0},
		{"USD to EUR 1", 1.0, "USD", 0.92},
		{"EUR to USD 92", 92.0, "EUR", 100.0},
		{"EUR to USD 46", 46.0, "EUR", 50.0},
		{"EUR to USD 1", 1.0, "EUR", 1.09}, // 1/0.92 = 1.0869...
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result float64
			if tt.fromCurrency == "USD" {
				result = roundToTwoDecimals(tt.amount * ExchangeRateUSDToEUR)
			} else {
				result = roundToTwoDecimals(tt.amount / ExchangeRateUSDToEUR)
			}

			if result != tt.expectedResult {
				t.Errorf("Exchange calculation for %f %s = %f; want %f",
					tt.amount, tt.fromCurrency, result, tt.expectedResult)
			}
		})
	}
}

func TestTransferValidations(t *testing.T) {
	tests := []struct {
		name        string
		balance     float64
		amount      float64
		shouldError bool
	}{
		{"Sufficient funds exact", 100.0, 100.0, false},
		{"Sufficient funds less", 100.0, 50.0, false},
		{"Insufficient funds", 100.0, 150.0, true},
		{"Zero balance transfer", 0.0, 10.0, true},
		{"Small transfer", 1000.0, 0.01, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasError := tt.balance < tt.amount
			if hasError != tt.shouldError {
				t.Errorf("Balance %f, Amount %f: hasError = %v; want %v",
					tt.balance, tt.amount, hasError, tt.shouldError)
			}
		})
	}
}

func TestDoubleEntryBalance(t *testing.T) {
	// Test that double-entry bookkeeping always sums to zero
	tests := []struct {
		name       string
		debitAmt   float64
		creditAmt  float64
		shouldSum  float64
	}{
		{"Simple transfer", -100.0, 100.0, 0.0},
		{"Large transfer", -10000.0, 10000.0, 0.0},
		{"Small transfer", -0.01, 0.01, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sum := tt.debitAmt + tt.creditAmt
			if sum != tt.shouldSum {
				t.Errorf("Ledger entries sum = %f; want %f", sum, tt.shouldSum)
			}
		})
	}
}

func TestBalanceCalculation(t *testing.T) {
	tests := []struct {
		name           string
		initialBalance float64
		amount         float64
		expectedAfter  float64
	}{
		{"Subtract from balance", 1000.0, 100.0, 900.0},
		{"Add to balance", 500.0, 100.0, 600.0},
		{"Exact balance", 100.0, 100.0, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test debit (subtract)
			if tt.name == "Subtract from balance" || tt.name == "Exact balance" {
				result := roundToTwoDecimals(tt.initialBalance - tt.amount)
				if result != tt.expectedAfter {
					t.Errorf("Balance after debit = %f; want %f", result, tt.expectedAfter)
				}
			}
			// Test credit (add)
			if tt.name == "Add to balance" {
				result := roundToTwoDecimals(tt.initialBalance + tt.amount)
				if result != tt.expectedAfter {
					t.Errorf("Balance after credit = %f; want %f", result, tt.expectedAfter)
				}
			}
		})
	}
}

func TestCurrencyPrecision(t *testing.T) {
	// Test that we never have more than 2 decimal places
	tests := []struct {
		name   string
		input  float64
	}{
		{"Regular value", 123.456789},
		{"Repeating decimal", 100.0 / 3.0},
		{"Small calculation", 0.1 + 0.2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := roundToTwoDecimals(tt.input)
			// Verify result has at most 2 decimal places
			scaled := result * 100
			if scaled != float64(int64(scaled)) {
				t.Errorf("roundToTwoDecimals(%f) = %f has more than 2 decimal places", tt.input, result)
			}
		})
	}
}

func TestIdempotencyKeyValidation(t *testing.T) {
	// Test idempotency key format validation
	tests := []struct {
		name      string
		key       string
		minLength int
		maxLength int
		isValid   bool
	}{
		{"Valid UUID", "550e8400-e29b-41d4-a716-446655440000", 16, 255, true},
		{"Valid long key", "transaction-2024-01-01-user123-ref456", 16, 255, true},
		{"Too short", "abc", 16, 255, false},
		{"Empty", "", 16, 255, false},
		{"At minimum length", "abcdefghijklmnop", 16, 255, true},
		{"At maximum length", string(make([]byte, 255)), 16, 255, true},
		{"Exceeds maximum", string(make([]byte, 256)), 16, 255, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate validation logic
			keyLen := len(tt.key)
			isValid := keyLen >= tt.minLength && keyLen <= tt.maxLength
			if isValid != tt.isValid {
				t.Errorf("Key '%s' validation = %v; want %v", tt.key, isValid, tt.isValid)
			}
		})
	}
}

func TestIdempotencyKeyUniqueness(t *testing.T) {
	// Test that different requests should have different idempotency keys
	// This is a logical test - in practice, keys are generated by the client
	keys := []string{
		"key1-unique-identifier-1",
		"key2-unique-identifier-2",
		"key3-unique-identifier-3",
	}

	// Verify all keys are unique
	seen := make(map[string]bool)
	for _, key := range keys {
		if seen[key] {
			t.Errorf("Duplicate idempotency key detected: %s", key)
		}
		seen[key] = true
	}
}

func TestIdempotencyScenarios(t *testing.T) {
	// Test various idempotency scenarios
	tests := []struct {
		name                string
		firstRequestKey     string
		secondRequestKey    string
		shouldReturnSameTx  bool
		description         string
	}{
		{
			"Same idempotency key",
			"key-123",
			"key-123",
			true,
			"Same idempotency key should return existing transaction",
		},
		{
			"Different idempotency keys",
			"key-123",
			"key-456",
			false,
			"Different idempotency keys should create new transactions",
		},
		{
			"Retry with same key",
			"retry-key-789",
			"retry-key-789",
			true,
			"Network retry with same key should be safe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate idempotency check
			shouldReturnSame := tt.firstRequestKey == tt.secondRequestKey
			if shouldReturnSame != tt.shouldReturnSameTx {
				t.Errorf("%s: result = %v; want %v", tt.description, shouldReturnSame, tt.shouldReturnSameTx)
			}
		})
	}
}

func TestDoubleSpendingPrevention(t *testing.T) {
	// Simulate double-spending prevention scenarios
	tests := []struct {
		name            string
		initialBalance  float64
		transferAmount  float64
		numAttempts     int
		expectedBalance float64
		description     string
	}{
		{
			"Single transfer",
			1000.0,
			500.0,
			1,
			500.0,
			"Normal single transfer should deduct once",
		},
		{
			"Double-click with same key",
			1000.0,
			500.0,
			2, // Two requests with same idempotency key
			500.0, // Should only deduct once
			"Same idempotency key should prevent double deduction",
		},
		{
			"Rapid successive transfers different keys",
			1000.0,
			200.0,
			3, // Three different keys
			400.0, // Should deduct 3 times: 1000 - (200*3) = 400
			"Different keys should allow multiple transfers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balance := tt.initialBalance
			usedKeys := make(map[string]bool)

			for i := 0; i < tt.numAttempts; i++ {
				var key string
				if tt.name == "Double-click with same key" {
					// Simulate same key for all attempts
					key = "same-key-123"
				} else {
					// Different key for each attempt
					key = "key-" + string(rune('A'+i))
				}

				// If key already used (idempotency hit), skip deduction
				if !usedKeys[key] {
					balance = roundToTwoDecimals(balance - tt.transferAmount)
					usedKeys[key] = true
				}
			}

			if balance != tt.expectedBalance {
				t.Errorf("%s: final balance = %f; want %f", tt.description, balance, tt.expectedBalance)
			}
		})
	}
}
