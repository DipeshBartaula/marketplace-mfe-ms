package zitadelassets

import (
	"fmt"
	"testing"
)

func TestIsFileTooLargeError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "zitadel message", err: fmt.Errorf("avatar upload failed: status 400: file too big, max file size is 500KB"), want: true},
		{name: "other", err: fmt.Errorf("avatar upload failed: status 500: internal error"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsFileTooLargeError(tt.err); got != tt.want {
				t.Fatalf("IsFileTooLargeError() = %v, want %v", got, tt.want)
			}
		})
	}
}
