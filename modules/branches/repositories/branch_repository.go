package branchrepository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	branchmodels "github.com/wafi04/backendotomaxv2/modules/branches/models"
)

type BranchRepository struct {
	db *sql.DB
}

func NewBranchRepository(db *sql.DB) *BranchRepository {
	return &BranchRepository{db: db}
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (repo *BranchRepository) ExecContext(ctx context.Context, tx *sql.Tx) sqlExecutor {
	if tx != nil {
		return tx
	}
	return repo.db
}
func (repo *BranchRepository) RowContext(ctx context.Context, tx *sql.Tx) sqlExecutor {
	if tx != nil {
		return tx
	}
	return repo.db
}

func (repo *BranchRepository) Create(ctx context.Context, req *branchmodels.CreateBranch) (*branchmodels.Branch, error) {

	Code := uuid.New().String()
	query := `
		INSERT INTO branches (name, code, domain,pic, is_main_branch, parent_branch_id, is_active)
		VALUES ($1, $2, $3, $4, false,1,true)
		RETURNING id, name, code, domain,pic, is_main_branch, parent_branch_id, is_active, created_at, updated_at
	`

	row := repo.db.QueryRowContext(ctx, query,
		req.Name,
		Code,
		req.Domain,
		req.Pic,
	)

	var b branchmodels.Branch
	err := row.Scan(
		&b.ID,
		&b.Name,
		&b.Code,
		&b.Domain,
		&b.Pic,
		&b.IsMainBranch,
		&b.ParentBranchID,
		&b.IsActive,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &b, nil
}
func (repo *BranchRepository) AllowedOrigins(ctx context.Context) ([]string, error) {
	query := `
        SELECT domain 
        FROM branches 
        WHERE domain IS NOT NULL 
          AND domain != '' 
          AND is_active = true  -- assuming you have this field
    `

	rows, err := repo.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query allowed origins: %v", err)
	}
	defer rows.Close()

	var domains []string
	for rows.Next() {
		var domain string
		if err := rows.Scan(&domain); err != nil {
			return nil, fmt.Errorf("failed to scan domain: %v", err)
		}
		if isValidDomain(domain) {
			domains = append(domains, domain)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %v", err)
	}

	return domains, nil
}

func isValidDomain(domain string) bool {
	return domain != "" && (strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://"))
}

func (repo *BranchRepository) Validation(ctx context.Context, name, code, domain string) (int, error) {
	var id int
	queryRows := repo.db
	query := `
		SELECT id
		FROM branches 
		WHERE name = $1 AND code  = $2 AND domain = $3
	`
	err := queryRows.QueryRowContext(ctx, query, name, code, domain).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("not match or branch not found")
	}

	return id, nil
}

func (repo *BranchRepository) GetByID(ctx context.Context, id int) (*branchmodels.Branch, error) {
	query := `
		SELECT id, name, code, domain, is_main_branch, parent_branch_id, is_active, created_at, updated_at
		FROM branches
		WHERE id = $1
	`

	row := repo.db.QueryRowContext(ctx, query, id)

	var b branchmodels.Branch
	err := row.Scan(
		&b.ID,
		&b.Name,
		&b.Code,
		&b.Domain,
		&b.IsMainBranch,
		&b.ParentBranchID,
		&b.IsActive,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (repo *BranchRepository) GetAll(ctx context.Context, limit, offset int, search *string) ([]branchmodels.BranchData, int, error) {
	searchValue := ""
	if search != nil {
		searchValue = *search
	}

	countQuery := `
		SELECT COUNT(*) 
		FROM branches 
		WHERE ($1 = '' OR name ILIKE '%' || $1 || '%')
	`

	var totalCount int
	if err := repo.db.QueryRowContext(ctx, countQuery, searchValue).Scan(&totalCount); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT 
			b.id, 
    		b.name AS branch_name, 
			b.code, 
			b.domain, 
			b.is_main_branch, 
			b.parent_branch_id, 
			b.is_active, 
			b.pic,
			u.username,
			u.email,
    		r.name AS role_name,
			b.created_at, 
			b.updated_at
		FROM branches b
		LEFT JOIN users u ON b.pic = u.id
		LEFT JOIN roles r ON r.id = u.role_id
		WHERE ($1 = '' OR b.name ILIKE '%' || $1 || '%')
		ORDER BY id
		LIMIT $2 OFFSET $3
	`

	rows, err := repo.db.QueryContext(ctx, query, searchValue, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var branches []branchmodels.BranchData
	for rows.Next() {
		var b branchmodels.BranchData
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.Code,
			&b.Domain,
			&b.IsMainBranch,
			&b.ParentBranchID,
			&b.IsActive,
			&b.Pic,
			&b.PicName,
			&b.PicEmail,
			&b.PicRole,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			continue
		}
		branches = append(branches, b)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return branches, totalCount, nil
}

func (repo *BranchRepository) Update(ctx context.Context, domain string, id int) error {

	query := `
		UPDATE branches
		SET domain = $2
		WHERE id = $1
	`

	_, err := repo.db.ExecContext(ctx, query,
		id, domain,
	)
	return err
}

func (repo *BranchRepository) Delete(ctx context.Context, id int) error {

	query := `DELETE FROM branches WHERE id = $1`
	_, err := repo.db.ExecContext(ctx, query, id)
	return err
}
