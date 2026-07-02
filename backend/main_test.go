package main

import "testing"

// getEnv should return the environment value when set to a non-empty string,
// and the fallback when the variable is unset or empty.
func TestGetEnv(t *testing.T) {
	const key = "CALC_TEST_ONLY_ENV_VAR"

	// Unset -> fallback (the var is uniquely named and never set in the env).
	if got := getEnv(key, "fallback"); got != "fallback" {
		t.Errorf("getEnv(unset) = %q, want %q", got, "fallback")
	}

	// Set to a value -> that value.
	t.Setenv(key, "custom")
	if got := getEnv(key, "fallback"); got != "custom" {
		t.Errorf("getEnv(set) = %q, want %q", got, "custom")
	}

	// Set but empty -> fallback (we treat empty the same as unset).
	t.Setenv(key, "")
	if got := getEnv(key, "fallback"); got != "fallback" {
		t.Errorf("getEnv(empty) = %q, want %q", got, "fallback")
	}
}
