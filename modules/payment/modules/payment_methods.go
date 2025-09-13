package paymentmodules

import "time"

type MethodData struct {
	Id          int       `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Image       string    `json:"image,omitempty" db:"image"`
	Type        string    `json:"type" db:"type"`
	MinAmount   int       `json:"minAmount" db:"min_amount"`
	MaxAmount   int       `json:"maxAmount" db:"max_amount"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

type MethodDataByGrub struct {
	Id              int       `json:"id" db:"id"`
	Code            string    `json:"code" db:"code"`
	Name            string    `json:"name" db:"name"`
	Description     string    `json:"description" db:"description"`
	Image           string    `json:"image,omitempty" db:"image"`
	Type            string    `json:"type" db:"type"`
	MinAmount       int       `json:"minAmount" db:"min_amount"`
	MaxAmount       int       `json:"maxAmount" db:"max_amount"`
	Status          string    `json:"status" db:"status"`
	FeeAmount       float64   `json:"fee_amount" db:"fee_amount"`
	FeePercentage   float64   `json:"fee_percentage" db:"fee_percentage"`
	CalculationType string    `json:"calculation_type"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

type CreateMethodData struct {
	Code        string             `json:"code"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Type        string             `json:"type"`
	MinAmount   *int64             `json:"min_amount"`
	MaxAmount   *int64             `json:"max_amount"`
	Status      string             `json:"status"`
	Image       string             `json:"image"`
	Fees        []PaymentMethodFee `json:"fees"`
}

type PaymentMethodFee struct {
	RoleId          int     `json:"role_id"`
	RoleName        *string `json:"roleName"`
	FeeAmount       float64 `json:"fee_amount"`
	FeePercentage   float64 `json:"fee_percentage"`
	CalculationType string  `json:"calculation_type"`
}

type UpdateMethodData struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Type        *string `json:"type,omitempty"`
	MinAmount   *int    `json:"minAmount,omitempty"`
	Image       *string `json:"image,omitempty" db:"image"`
	MaxAmount   *int    `json:"maxAmount,omitempty"`
	Status      *string `json:"status,omitempty"`
}

const (
	TypeEWallet        = "EWALLET"
	TypeQRIS           = "QRIS"
	TypeVirtualAccount = "VIRTUAL_ACCOUNT"
	TypeRetail         = "CS_STORE"
)

const (
	FeeTypeFixed      = "fixed"
	FeeTypePercentage = "percentage"
	FeeTypeHybrid     = "hybrid"
)
