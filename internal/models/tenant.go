package models

import (
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID        uuid.UUID  `db:"id"         json:"id"`
	Name      string     `db:"name"        json:"name"`
	Slug      string     `db:"slug"        json:"slug"`
	Plan      TenantPlan `db:"plan"        json:"plan"`
	Active    bool       `db:"active"      json:"active"`
	CreatedAt time.Time  `db:"created_at"  json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"  json:"updated_at"`
}

type TenantPlan string

const (
	PlanFree       TenantPlan = "free"
	PlanProfessional TenantPlan = "professional"
	PlanEnterprise TenantPlan = "enterprise"
)
