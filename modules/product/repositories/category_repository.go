package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/wafi04/backendotomaxv2/modules/product/models"
)

type CategoryRepository struct {
	DB *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{
		DB: db,
	}
}

// Create
func (r *CategoryRepository) Create(ctx context.Context, category *models.UpsertCategory) (int, error) {
	var id int
	query := `
		INSERT INTO categories (
			name, sub_name, brand, thumbnail, banner_url,
			is_active, information, is_check_nickname, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id`

	err := r.DB.QueryRowContext(
		ctx,
		query,
		category.Name,
		category.SubName,
		category.Brand,
		category.Thumbnail,
		category.BannerUrl,
		category.IsActive,
		category.Information,
		category.IsCheckNickname,
		time.Now(),
		time.Now(),
	).Scan(&id)

	return id, err
}

// Get by Brand
func (r *CategoryRepository) GetByBrand(ctx context.Context, brand string) (*models.Category, error) {
	query := `SELECT 
		id, name, category_type, brand, sub_name, is_check_nickname,
		thumbnail, information, banner_url,
		is_active, is_deleted, created_at, updated_at
		FROM categories WHERE brand=$1 AND is_deleted=false`

	row := r.DB.QueryRowContext(ctx, query, brand)

	var c models.Category
	err := row.Scan(
		&c.ID,
		&c.Name,
		&c.CategoryType,
		&c.Brand,
		&c.SubName,
		&c.IsCheckNickname,
		&c.Thumbnail,
		&c.Information,
		&c.BannerURL,
		&c.IsActive,
		&c.IsDeleted,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Get All
func (r *CategoryRepository) GetAll(
	ctx context.Context,
	limit, offset int,
	search string,
	isActive bool,
) ([]models.Category, error) {

	// base query
	query := `
		SELECT 
			id, name, category_type, brand, sub_name, is_check_nickname,
			thumbnail, information, banner_url, sort_order,
			is_active, is_deleted, created_at, updated_at
		FROM categories
		WHERE is_deleted=false
	`

	args := []interface{}{}
	argIndex := 1

	if search != "" {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR brand ILIKE $%d)", argIndex, argIndex+1)
		args = append(args, "%"+search+"%", "%"+search+"%")
		argIndex += 2
	}

	if isActive {
		query += fmt.Sprintf(" AND is_active=$%d", argIndex)
		args = append(args, isActive)
		argIndex++
	}

	query += fmt.Sprintf(" ORDER BY sort_order ASC, id DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, limit, offset)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.CategoryType,
			&c.Brand,
			&c.SubName,
			&c.IsCheckNickname,
			&c.Thumbnail,
			&c.Information,
			&c.BannerURL,
			&c.SortOrder,
			&c.IsActive,
			&c.IsDeleted,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

// Update
func (r *CategoryRepository) Update(ctx context.Context, id int, category *models.UpsertCategory) error {
	query := `
		UPDATE categories SET
			name=$1,
			sub_name=$2,
			brand=$3,
			thumbnail=$4,
			banner_url=$5,
			is_active=$6,
			information=$7,
			is_check_nickname=$8,
			updated_at=$9
		WHERE id=$10 AND is_deleted=false`

	_, err := r.DB.ExecContext(
		ctx,
		query,
		category.Name,
		category.SubName,
		category.Brand,
		category.Thumbnail,
		category.BannerUrl,
		category.IsActive,
		category.Information,
		category.IsCheckNickname,
		time.Now(),
		id,
	)
	return err
}

// Soft Delete
func (r *CategoryRepository) Delete(ctx context.Context, id int) error {
	query := `UPDATE categories SET is_deleted=true, updated_at=$2 WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, query, id, time.Now())
	return err
}
