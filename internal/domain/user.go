package domain

import "time"

type User struct{
	ID string `json:"id" db:"id"`
	CognitoSub string `json:"cognito_sub" db:"cognito_sub"`
	Email string `json:"email" db:"email"`
	Phone string `json:"phone" db:"phone"`
	TenantID string `json:"tenant_id" db:"tenant_id"`
	IsActive bool `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
