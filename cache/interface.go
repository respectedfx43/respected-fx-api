package cache

import (
	"rfx/models"
	"time"
)

type Interface interface {
	SetTx(string, *models.Transaction, time.Duration) bool
	GetTx(string) (interface{}, bool)
	// Delete(string)

	SetResetPin(string, string, time.Duration) bool
	GetPasswordResetPin(string) (interface{}, bool)
	DeletePasswordResetPin(string)

	// KeyExist(string) bool

	// GetChatSession(string) (interface{}, bool)
}
