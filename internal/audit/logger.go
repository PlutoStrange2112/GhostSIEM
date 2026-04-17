// Package audit provides fire-and-forget audit trail writes.
package audit

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Log writes one row to audit_logs asynchronously so it never blocks a request.
func Log(db *pgxpool.Pool, log *zap.Logger,
	tenantID, userID uuid.UUID,
	action, resource, resourceID, ip string,
	details map[string]any,
) {
	go func() {
		detailsJSON, _ := json.Marshal(details)
		_, err := db.Exec(context.Background(),
			`INSERT INTO audit_logs(tenant_id, user_id, action, resource, resource_id, ip_address, details)
			 VALUES($1,$2,$3,$4,$5,$6,$7)`,
			tenantID, userID, action, resource, resourceID, ip, detailsJSON,
		)
		if err != nil && log != nil {
			log.Warn("audit log write failed", zap.Error(err))
		}
	}()
}
