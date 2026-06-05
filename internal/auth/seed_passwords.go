package auth

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureSeedPasswords creates demo roles/users and updates passwords to Go-compatible bcrypt hashes.
func EnsureSeedPasswords(ctx context.Context, pool *pgxpool.Pool) {
	users := map[string]struct {
		password string
		role     string
	}{
		"admin@example.com":    {password: "admin123", role: "admin"},
		"analyst@example.com":  {password: "analyst123", role: "analyst"},
		"operator@example.com": {password: "operator123", role: "operator"},
	}
	for email, demo := range users {
		if _, err := pool.Exec(ctx, `INSERT INTO roles (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`, demo.role); err != nil {
			log.Printf("ensure role %s: %v", demo.role, err)
			continue
		}
		hash, err := HashPassword(demo.password)
		if err != nil {
			log.Printf("hash password for %s: %v", email, err)
			continue
		}
		_, err = pool.Exec(ctx, `
			INSERT INTO users (email, password_hash, role_id)
			VALUES ($1, $2, (SELECT id FROM roles WHERE name = $3))
			ON CONFLICT (email) DO UPDATE
			SET password_hash = EXCLUDED.password_hash,
			    role_id = EXCLUDED.role_id
		`, email, hash, demo.role)
		if err != nil {
			log.Printf("upsert demo user %s: %v", email, err)
		}
	}
}
