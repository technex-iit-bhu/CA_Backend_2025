package utils

import "testing"

func TestIsSafe(t *testing.T) {
	if IsSafe("weak") {
		t.Fatal("expected short password to fail")
	}
	if IsSafe("alllowercase1!") {
		t.Fatal("expected missing uppercase to fail")
	}
	if IsSafe("ALLUPPERCASE1!") {
		t.Fatal("expected missing lowercase to fail")
	}
	if IsSafe("NoNumbersHere!") {
		t.Fatal("expected missing digit to fail")
	}
	if IsSafe("NoSpecial123") {
		t.Fatal("expected missing special char to fail")
	}
	if !IsSafe("StrongPass1!") {
		t.Fatal("expected strong password to pass")
	}
}

func TestIsValidDriveLink(t *testing.T) {
	if !IsValidDriveLink("https://drive.google.com/file/d/123/view") {
		t.Fatal("expected drive link to pass")
	}
	if !IsValidDriveLink("https://docs.google.com/document/d/abc/edit") {
		t.Fatal("expected docs link to pass")
	}
	if IsValidDriveLink("https://evil.example.com/https://drive.google.com") {
		t.Fatal("expected spoofed link to fail")
	}
	if IsValidDriveLink("https://drive.google.com.evil.com/abc") {
		t.Fatal("expected subdomain attack link to fail")
	}
}

func TestUserTokenRoundTrip(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-jwt-secret-key-123")
	token, err := SerialiseUser("arjunm")
	if err != nil {
		t.Fatalf("SerialiseUser failed: %v", err)
	}
	username, err := DeserialiseUser(token)
	if err != nil {
		t.Fatalf("DeserialiseUser failed: %v", err)
	}
	if username != "arjunm" {
		t.Fatalf("expected arjunm, got %s", username)
	}
}
