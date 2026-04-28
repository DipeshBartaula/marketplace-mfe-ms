package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

var (
	ErrInvalidToken  = errors.New("invalid token")
	ErrNoMatchingKey = errors.New("no matching key")
)

type VerifyJWTConfig struct {
	Issuer   string
	Audience string
	JWKS     *JWKS
	Now      time.Time
}

type VerifiedToken struct {
	Header JWTHeader
	Claims JWTClaims
	Raw    string
}

type JWTHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid,omitempty"`
}

type JWTClaims struct {
	Iss   string `json:"iss"`
	Sub   string `json:"sub"`
	Aud   any    `json:"aud,omitempty"`
	Exp   int64  `json:"exp,omitempty"`
	Nbf   int64  `json:"nbf,omitempty"`
	Scope string `json:"scope,omitempty"`
}

func (c JWTClaims) HasScope(scope string) bool {
	for _, s := range strings.Fields(c.Scope) {
		if s == scope {
			return true
		}
	}
	return false
}

func VerifyJWT(raw string, cfg VerifyJWTConfig) (*VerifiedToken, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var header JWTHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, ErrInvalidToken
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if cfg.Issuer != "" && strings.TrimRight(claims.Iss, "/") != strings.TrimRight(cfg.Issuer, "/") {
		return nil, fmt.Errorf("%w: issuer mismatch", ErrInvalidToken)
	}

	now := cfg.Now
	if now.IsZero() {
		now = time.Now()
	}
	if claims.Exp > 0 && now.After(time.Unix(claims.Exp, 0)) {
		return nil, fmt.Errorf("%w: token expired", ErrInvalidToken)
	}
	if claims.Nbf > 0 && now.Before(time.Unix(claims.Nbf, 0)) {
		return nil, fmt.Errorf("%w: token not active", ErrInvalidToken)
	}
	if cfg.Audience != "" && !audContains(claims.Aud, cfg.Audience) {
		return nil, fmt.Errorf("%w: audience mismatch", ErrInvalidToken)
	}

	jwk, err := selectKey(cfg.JWKS, header.Kid)
	if err != nil {
		return nil, err
	}

	signingInput := parts[0] + "." + parts[1]
	if err := verifySignature(header.Alg, jwk, []byte(signingInput), sig); err != nil {
		return nil, err
	}

	return &VerifiedToken{Header: header, Claims: claims, Raw: raw}, nil
}

func selectKey(jwks *JWKS, kid string) (*JWK, error) {
	if jwks == nil || len(jwks.Keys) == 0 {
		return nil, errors.New("jwks is empty")
	}
	if kid == "" {
		if len(jwks.Keys) == 1 {
			return &jwks.Keys[0], nil
		}
		return nil, fmt.Errorf("%w: token missing kid", ErrNoMatchingKey)
	}
	for i := range jwks.Keys {
		if jwks.Keys[i].Kid == kid {
			return &jwks.Keys[i], nil
		}
	}
	return nil, ErrNoMatchingKey
}

func verifySignature(alg string, jwk *JWK, signingInput, sig []byte) error {
	switch alg {
	case "RS256":
		pubAny, err := jwk.PublicKey()
		if err != nil {
			return err
		}
		pub, ok := pubAny.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: expected rsa key", ErrInvalidToken)
		}
		hashed := sha256.Sum256(signingInput)
		if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed[:], sig); err != nil {
			return fmt.Errorf("%w: bad signature", ErrInvalidToken)
		}
		return nil

	case "ES256":
		pubAny, err := jwk.PublicKey()
		if err != nil {
			return err
		}
		pub, ok := pubAny.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: expected ec key", ErrInvalidToken)
		}
		hashed := sha256.Sum256(signingInput)
		r, s, err := splitECDSASignature(sig)
		if err != nil {
			return fmt.Errorf("%w: bad signature", ErrInvalidToken)
		}
		if !ecdsa.Verify(pub, hashed[:], r, s) {
			return fmt.Errorf("%w: bad signature", ErrInvalidToken)
		}
		return nil

	default:
		return fmt.Errorf("%w: unsupported alg %q", ErrInvalidToken, alg)
	}
}

func splitECDSASignature(sig []byte) (*big.Int, *big.Int, error) {
	if len(sig)%2 != 0 || len(sig) == 0 {
		return nil, nil, errors.New("invalid ecdsa signature length")
	}
	half := len(sig) / 2
	r := new(big.Int).SetBytes(sig[:half])
	s := new(big.Int).SetBytes(sig[half:])
	return r, s, nil
}

func audContains(aud any, want string) bool {
	switch v := aud.(type) {
	case string:
		return v == want
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && s == want {
				return true
			}
		}
		return false
	default:
		return false
	}
}
