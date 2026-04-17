package auth

import (
	"github.com/ghosttechconsulting/gosiem/internal/config"
	"github.com/ghosttechconsulting/gosiem/internal/crypto"
)

type PasswordService struct {
	params crypto.Argon2Params
}

func NewPasswordService(cfg config.AuthConfig) *PasswordService {
	return &PasswordService{
		params: crypto.Argon2Params{
			Memory:      cfg.Argon2Memory,
			Iterations:  cfg.Argon2Iterations,
			Parallelism: cfg.Argon2Parallelism,
			SaltLen:     cfg.Argon2SaltLen,
			KeyLen:      cfg.Argon2KeyLen,
		},
	}
}

func (s *PasswordService) Hash(password string) (string, error) {
	return crypto.HashPassword(password, s.params)
}

func (s *PasswordService) Verify(password, hash string) (bool, error) {
	return crypto.VerifyPassword(password, hash)
}
