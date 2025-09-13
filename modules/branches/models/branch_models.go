package branchmodels

import "time"

type Branch struct {
	ID             int       `db:"id" json:"id"`
	Name           string    `db:"name" json:"name"`
	Code           string    `db:"code" json:"code"`
	Pic            int       `json:"pic"`
	Domain         *string   `db:"domain" json:"domain,omitempty"`
	IsMainBranch   bool      `db:"is_main_branch" json:"is_main_branch"`
	ParentBranchID *int      `db:"parent_branch_id" json:"parent_branch_id,omitempty"`
	IsActive       bool      `db:"is_active" json:"is_active"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type BranchData struct {
	ID             int       `db:"id" json:"id"`
	Name           string    `db:"name" json:"name"`
	Code           string    `db:"code" json:"code"`
	Domain         *string   `db:"domain" json:"domain,omitempty"`
	IsMainBranch   bool      `db:"is_main_branch" json:"isMainBranch"`
	ParentBranchID *int      `db:"parent_branch_id" json:"parentBranchId,omitempty"`
	PicName        string    `json:"picName"`
	Pic            int       `json:"pic"`
	PicEmail       string    `json:"picEmail"`
	PicRole        string    `json:"PicRole"`
	IsActive       bool      `db:"is_active" json:"isActive"`
	CreatedAt      time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt      time.Time `db:"updated_at" json:"updatedAt"`
}

type CreateBranch struct {
	Name   string  `db:"name" json:"name"`
	Domain *string `db:"domain" json:"domain,omitempty"`
	Pic    int     `json:"pic"`
}

type BranchDomain struct {
	Domain string `json:"domain"`
}
