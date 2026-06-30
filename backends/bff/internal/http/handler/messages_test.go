package handler

import (
	"testing"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/listing"
)

func strPtr(value string) *string {
	return &value
}

func TestResolveBuyerDisplayName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims auth.Claims
		want   string
	}{
		{
			name:   "prefers display name",
			claims: auth.Claims{DisplayName: "Akhil Sajan", Subject: "123456789"},
			want:   "Akhil Sajan",
		},
		{
			name:   "uses first and last name",
			claims: auth.Claims{FirstName: "Akhil", LastName: "Sajan", Subject: "123456789"},
			want:   "Akhil Sajan",
		},
		{
			name:   "uses nickname before username",
			claims: auth.Claims{Nickname: "akhxl", Username: "user@example.com", Subject: "123456789"},
			want:   "akhxl",
		},
		{
			name:   "uses username before email",
			claims: auth.Claims{Username: "john_buyer", Email: "john@example.com", Subject: "123456789"},
			want:   "john_buyer",
		},
		{
			name:   "falls back to subject",
			claims: auth.Claims{Subject: "123456789"},
			want:   "123456789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveBuyerDisplayName(tt.claims); got != tt.want {
				t.Fatalf("resolveBuyerDisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveSellerDisplayName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		listing listing.Listing
		want    string
	}{
		{
			name: "uses first and last name",
			listing: listing.Listing{
				Seller: "123456789",
				SellerDetails: &listing.SellerDetails{
					FirstName: strPtr("Akhil"),
					LastName:  strPtr("Sajan"),
				},
			},
			want: "Akhil Sajan",
		},
		{
			name: "uses email before generic seller label",
			listing: listing.Listing{
				Seller: "123456789",
				SellerDetails: &listing.SellerDetails{
					Email: strPtr("seller@example.com"),
				},
			},
			want: "seller@example.com",
		},
		{
			name: "does not use seller id as display name",
			listing: listing.Listing{
				Seller: "123456789",
			},
			want: "Seller",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveSellerDisplayName(tt.listing); got != tt.want {
				t.Fatalf("resolveSellerDisplayName() = %q, want %q", got, tt.want)
			}
		})
	}
}
