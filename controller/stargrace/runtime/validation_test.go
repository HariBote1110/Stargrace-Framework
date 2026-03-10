package runtime

import "testing"

func TestValidateRequired(t *testing.T) {
	failed := ValidateRequired("   ", "名前")
	if failed.State != "error" {
		t.Fatalf("expected error state, got: %s", failed.State)
	}

	success := ValidateRequired("Alice", "名前")
	if success.State != "success" {
		t.Fatalf("expected success state, got: %s", success.State)
	}
}

func TestValidateEmail(t *testing.T) {
	invalid := ValidateEmail("no-at-mark")
	if invalid.State != "error" {
		t.Fatalf("expected invalid email to fail, got: %s", invalid.State)
	}

	valid := ValidateEmail("user@example.com")
	if valid.State != "success" {
		t.Fatalf("expected valid email to succeed, got: %s", valid.State)
	}
}
