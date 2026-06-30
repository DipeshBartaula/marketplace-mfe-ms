package zitadelassets

import "strings"

// MaxAvatarBytes is ZITADEL's hard-coded limit for user avatar uploads (500 KiB).
// See: https://github.com/zitadel/zitadel/blob/main/internal/api/assets/user_avatar.go
const MaxAvatarBytes int64 = 500 * 1024

func AvatarTooLargeMessage() string {
	return "Profile photo must be 500 KB or smaller."
}

func IsFileTooLargeError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "file too big") || strings.Contains(msg, "max file size")
}
