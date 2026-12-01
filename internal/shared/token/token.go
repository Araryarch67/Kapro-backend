// Package token menerbitkan dan memverifikasi JWT HS256 (klaim: sub, peran, kode, iat, exp).
package token

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// User adalah identitas dari token; kepemilikan data selalu diambil dari sini, bukan dari parameter klien.
type User struct {
	ID   int64
	Role string // mahasiswa | dosen | mitra | koordinator
	Code string // nrp / kode_dosen / kode_mitra / username koordinator
}

type claims struct {
	Peran string `json:"peran"`
	Kode  string `json:"kode"`
	jwt.RegisteredClaims
}

type Issuer struct{ Secret []byte }

func (i Issuer) Sign(u User, ttl time.Duration) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Peran: u.Role, Kode: u.Code,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(u.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}).SignedString(i.Secret)
}

func (i Issuer) Verify(tok string) (User, error) {
	var c claims
	_, err := jwt.ParseWithClaims(tok, &c, func(*jwt.Token) (any, error) { return i.Secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return User{}, err
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil {
		return User{}, err
	}
	return User{ID: id, Role: c.Peran, Code: c.Kode}, nil
}
