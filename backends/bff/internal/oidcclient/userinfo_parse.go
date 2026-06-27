package oidcclient

import (
	"fmt"
	"strings"
)

func parseUserInfoClaims(raw map[string]any) (UserInfo, error) {
	subject := claimString(raw, "sub")
	if subject == "" {
		return UserInfo{}, fmt.Errorf("userinfo response missing sub")
	}

	return UserInfo{
		Subject:           subject,
		Email:             claimString(raw, "email"),
		Name:              claimString(raw, "name"),
		GivenName:         claimString(raw, "given_name"),
		FamilyName:        claimString(raw, "family_name"),
		Nickname:          claimString(raw, "nickname"),
		Gender:            normalizeGender(raw["gender"]),
		Locale:            normalizeLocale(raw["locale"]),
		PreferredUsername: claimString(raw, "preferred_username"),
		Picture:           claimString(raw, "picture"),
	}, nil
}

func claimString(raw map[string]any, key string) string {
	value, ok := raw[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func normalizeGender(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "male", "gender_male", "2":
			return "male"
		case "female", "gender_female", "1":
			return "female"
		case "diverse", "gender_diverse", "3", "other":
			return "diverse"
		default:
			return strings.TrimSpace(typed)
		}
	case float64:
		switch int(typed) {
		case 1:
			return "female"
		case 2:
			return "male"
		case 3:
			return "diverse"
		}
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func normalizeLocale(value any) string {
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		if tag := claimString(typed, "tag"); tag != "" {
			return tag
		}
		if language := claimString(typed, "language"); language != "" {
			return language
		}
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
