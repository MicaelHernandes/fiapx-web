package videos

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"app/models"
)

type Owner struct {
	ID    int64
	Email string
}

type Tokens struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

func NewTokens(secret, issuer string, ttl time.Duration) Tokens {
	return Tokens{secret: []byte(secret), issuer: issuer, ttl: ttl}
}

func (t Tokens) Issue(owner Owner, now time.Time) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   strconv.FormatInt(owner.ID, 10),
		"email": owner.Email,
		"iss":   t.issuer,
		"iat":   now.Unix(),
		"exp":   now.Add(t.ttl).Unix(),
	}).SignedString(t.secret)
}

func OwnerOf(user *models.User) Owner {
	return Owner{ID: user.ID, Email: user.Email}
}
