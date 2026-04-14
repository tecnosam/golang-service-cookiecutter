package base

import "github.com/google/uuid"

type AbstractTokenManager interface {
	GenerateToken(ttl int64, uniqueID uuid.UUID, email string) string
}
