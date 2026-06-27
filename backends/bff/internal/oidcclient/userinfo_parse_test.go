package oidcclient

import "testing"

func TestParseUserInfoClaims(t *testing.T) {
	info, err := parseUserInfoClaims(map[string]any{
		"sub":                "user-123",
		"email":              "user@example.com",
		"name":               "Akhil Sajan",
		"given_name":         "Akhil",
		"family_name":        "Sajan",
		"nickname":           "akhxl",
		"gender":             "male",
		"locale":             "en",
		"preferred_username": "akhil@example.com",
	})
	if err != nil {
		t.Fatalf("parseUserInfoClaims() error = %v", err)
	}
	if info.GivenName != "Akhil" || info.FamilyName != "Sajan" || info.Gender != "male" || info.Locale != "en" {
		t.Fatalf("unexpected parsed userinfo: %+v", info)
	}
}

func TestNormalizeGenderNumeric(t *testing.T) {
	if got := normalizeGender(float64(2)); got != "male" {
		t.Fatalf("expected male, got %q", got)
	}
}

func TestNormalizeLocaleObject(t *testing.T) {
	if got := normalizeLocale(map[string]any{"tag": "en-US"}); got != "en-US" {
		t.Fatalf("expected en-US, got %q", got)
	}
}
