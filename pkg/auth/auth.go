package auth

import (
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
	ErrSignToken    = errors.New("failed to sign token")
)

type JWTManager struct {
	Secret string
	TTL    time.Duration
}
type JWTManagerInterface interface {
	GenerateToken(userID uuid.UUID, email string) (string, error)
	VerifyToken(tokenStr string) (string, error)
}

// constructor
func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{Secret: secret, TTL: ttl}
}

func (j *JWTManager) GenerateToken(userID uuid.UUID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(j.TTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.Secret))
}

func (j *JWTManager) VerifyToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.Secret), nil
	})
	if err != nil || !token.Valid {
		return "", err
	}

	claims := token.Claims.(jwt.MapClaims)
	userID := claims["user_id"].(string)
	return userID, nil
}
func JWTMiddleware(j *JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
			return
		}
		userID, err := j.VerifyToken(authHeader)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}
		c.Set("userID", userID) // simpan userID ke context
		c.Next()
	}
}
