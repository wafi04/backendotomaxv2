package paymentrepositories

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"reflect"
	"sort"
	"strings"
	"time"

	paymentmodules "github.com/wafi04/backendotomaxv2/modules/payment/modules"
)

type PaymentRepositories struct {
	DB *sql.DB
}

func NewPaymentRepositories(db *sql.DB) *PaymentRepositories {
	return &PaymentRepositories{
		DB: db,
	}
}

func (repo *PaymentRepositories) Create(ctx context.Context, req *paymentmodules.CreateMethodData) error {
	tx, err := repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
        INSERT INTO payment_methods (
            code, name, description, type, min_amount, max_amount, 
            status, image, created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW()
        ) RETURNING id`

	var methodId int
	err = tx.QueryRowContext(ctx, query,
		req.Code,
		req.Name,
		req.Description,
		req.Type,
		req.MinAmount,
		req.MaxAmount,
		req.Status,
		req.Image,
	).Scan(&methodId)

	if err != nil {
		return fmt.Errorf("failed to create payment method: %w", err)
	}

	feeQuery := `
        INSERT INTO fees (
            reference_id,
            reference_name,
            fee_amount,
            fee_percentage,
            calculation_type,
            is_active
        ) VALUES ($1, $2, $3, $4, $5, $6)`

	for _, fee := range req.Fees {
		referenceName := fmt.Sprintf("method:%s:role:%d", req.Code, fee.RoleId)

		_, err = tx.ExecContext(ctx, feeQuery,
			methodId,
			referenceName,
			fee.FeeAmount,
			fee.FeePercentage,
			fee.CalculationType,
			true,
		)
		if err != nil {
			return fmt.Errorf("failed to create payment method fee for role %d: %w", fee.RoleId, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

type MethodGroupResponse struct {
	Type    string                            `json:"type"`
	Methods []paymentmodules.MethodDataByGrub `json:"methods"`
}

func (repo *PaymentRepositories) GetAllGroupedByType(ctx context.Context, roleId int) ([]MethodGroupResponse, error) {
	fmt.Printf("role : %d", roleId)
	query := `
		SELECT 
			pm.id, pm.code, pm.name, pm.description, pm.type,
			pm.min_amount, pm.max_amount, pm.status, pm.image, 
			pm.created_at, pm.updated_at,
			COALESCE(f.fee_amount, 0) as fee_amount,
			COALESCE(f.fee_percentage, 0) as fee_percentage,
			COALESCE(f.calculation_type, '') as calculation_type
		FROM payment_methods pm
		LEFT JOIN fees f ON pm.id = f.reference_id 
			AND f.is_active = true 
            AND f.reference_name = 'method:' || pm.code || ':role:' || $1
		WHERE pm.status = 'active'
		ORDER BY pm.type, pm.name`

	rows, err := repo.DB.QueryContext(ctx, query, roleId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	methodGroups := make(map[string][]paymentmodules.MethodDataByGrub)

	for rows.Next() {
		var method paymentmodules.MethodDataByGrub

		err := rows.Scan(
			&method.Id,
			&method.Code,
			&method.Name,
			&method.Description,
			&method.Type,
			&method.MinAmount,
			&method.MaxAmount,
			&method.Status,
			&method.Image,
			&method.CreatedAt,
			&method.UpdatedAt,
			&method.FeeAmount,
			&method.FeePercentage,
			&method.CalculationType,
		)
		if err != nil {
			return nil, err
		}

		methodGroups[method.Type] = append(methodGroups[method.Type], method)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	var result []MethodGroupResponse
	for methodType, methods := range methodGroups {
		result = append(result, MethodGroupResponse{
			Type:    methodType,
			Methods: methods,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Type < result[j].Type
	})

	return result, nil
}

func (repo *PaymentRepositories) GetAll(ctx context.Context, skip, limit int, search, filterType, status string) ([]paymentmodules.MethodData, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIndex := 1

	// Filter search
	if search != "" {
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR code ILIKE $%d)", argIndex, argIndex))
		args = append(args, "%"+search+"%")
		argIndex++
	}

	// Filter type
	if filterType != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, filterType)
		argIndex++
	}

	// Filter status
	if status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, status)
		argIndex++
	}

	// Build WHERE clause
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total data
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM payment_methods pm %s`, whereClause)
	var totalCount int
	err := repo.DB.QueryRowContext(ctx, countQuery, args...).Scan(&totalCount)
	if err != nil {
		log.Printf("Count query error: %v", err)
		return nil, 0, err
	}

	// Placeholder index untuk LIMIT dan OFFSET
	limitIndex := argIndex
	offsetIndex := argIndex + 1

	// Query ambil data utama
	dataQuery := fmt.Sprintf(`
		SELECT 
			id, code, name, description, type,
			min_amount, max_amount, status, image,
			created_at, updated_at
		FROM payment_methods 
		%s
		ORDER BY created_at DESC, id
		LIMIT $%d OFFSET $%d
	`, whereClause, limitIndex, offsetIndex)

	dataArgs := append(args, limit, skip)

	rows, err := repo.DB.QueryContext(ctx, dataQuery, dataArgs...)
	if err != nil {
		log.Printf("Data query error: %v", err)
		return nil, 0, err
	}
	defer rows.Close()

	var methods []paymentmodules.MethodData

	for rows.Next() {
		var method paymentmodules.MethodData
		err := rows.Scan(
			&method.Id, &method.Code, &method.Name, &method.Description, &method.Type,
			&method.MinAmount, &method.MaxAmount, &method.Status, &method.Image,
			&method.CreatedAt, &method.UpdatedAt,
		)
		if err != nil {
			log.Printf("Scan error: %v", err)
			continue
		}
		methods = append(methods, method)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Rows iteration error: %v", err)
		return nil, 0, err
	}

	return methods, totalCount, nil
}

func (repo *PaymentRepositories) Update(ctx context.Context, id int, req *paymentmodules.UpdateMethodData) error {
	// Build dynamic SET clause
	setClause, args := repo.buildSetClause(req)

	if len(args) == 1 { // Only updated_at
		return fmt.Errorf("no fields to update")
	}

	// Build query
	query := fmt.Sprintf(`
		UPDATE payment_methods  
		SET %s
		WHERE id = $%d`,
		setClause,
		len(args)+1)

	// Add id to args
	args = append(args, id)

	// Execute update
	result, err := repo.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update payment method: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment method with id %d not found", id)
	}

	// Get updated record
	return nil
}

func (repo *PaymentRepositories) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM payment_methods WHERE id = $1`
	_, err := repo.DB.ExecContext(ctx, query, id)
	return err
}

func (repo *PaymentRepositories) GetActiveOnly(ctx context.Context, limit, offset int) ([]paymentmodules.MethodData, error) {
	query := `
		SELECT 
			pm.id, pm.code, pm.name, pm.description, pm.type, 
			pm.min_amount, pm.max_amount, pm.status, pm.image, 
			pm.created_at, pm.updated_at,
			COALESCE(f.role_id, 0) as role_id,
			COALESCE(f.fee_amount, 0) as fee_amount,
			COALESCE(f.fee_percentage, 0) as fee_percentage,
			COALESCE(f.calculation_type, '') as calculation_type
		FROM payment_methods pm
		LEFT JOIN (
			SELECT 
				reference_name,
				COALESCE(CAST(SUBSTRING(reference_name FROM 'role:(\\d+)') AS INTEGER), 0) as role_id,
				fee_amount,
				fee_percentage,
				calculation_type
			FROM fees 
			WHERE is_active = true
		) f ON pm.id = f.reference_name
		WHERE pm.status = 'active'
		ORDER BY pm.created_at DESC, pm.id, f.role_id
		LIMIT $1 OFFSET $2`

	rows, err := repo.DB.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	methodsMap := make(map[int]*paymentmodules.MethodData)
	var methodIds []int

	for rows.Next() {
		var methodId int
		var code, name, description, methodType, status, image string
		var minAmount, maxAmount int
		var createdAt, updatedAt time.Time
		var roleId int
		var feeAmount, feePercentage float64
		var calculationType string

		err := rows.Scan(
			&methodId, &code, &name, &description, &methodType,
			&minAmount, &maxAmount, &status, &image,
			&createdAt, &updatedAt,
			&roleId, &feeAmount, &feePercentage, &calculationType,
		)
		if err != nil {
			return nil, err
		}

		// Create method if not exists
		if _, exists := methodsMap[methodId]; !exists {
			methodsMap[methodId] = &paymentmodules.MethodData{
				Id:          methodId,
				Code:        code,
				Name:        name,
				Description: description,
				Type:        methodType,
				MinAmount:   minAmount,
				MaxAmount:   maxAmount,
				Status:      status,
				Image:       image,
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			}
			methodIds = append(methodIds, methodId)
		}

	}

	// Convert map to slice maintaining order
	var methods []paymentmodules.MethodData
	for _, id := range methodIds {
		methods = append(methods, *methodsMap[id])
	}

	return methods, nil
}

func (repo *PaymentRepositories) GetByType(ctx context.Context, methodType string) ([]paymentmodules.MethodData, error) {
	query := `
		SELECT 
			pm.id, pm.code, pm.name, pm.description, pm.type, 
			pm.min_amount, pm.max_amount, pm.status, pm.image, 
			pm.created_at, pm.updated_at,
			COALESCE(f.role_id, 0) as role_id,
			COALESCE(f.fee_amount, 0) as fee_amount,
			COALESCE(f.fee_percentage, 0) as fee_percentage,
			COALESCE(f.calculation_type, '') as calculation_type
		FROM payment_methods pm
		LEFT JOIN (
			SELECT 
				reference_name,
				COALESCE(CAST(SUBSTRING(reference_name FROM 'role:(\\d+)') AS INTEGER), 0) as role_id,
				fee_amount,
				fee_percentage,
				calculation_type
			FROM fees 
			WHERE is_active = true
		) f ON pm.id = f.reference_name
		WHERE pm.type = $1 AND pm.status = 'active'
		ORDER BY pm.name ASC, pm.id, f.role_id`

	rows, err := repo.DB.QueryContext(ctx, query, methodType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	methodsMap := make(map[int]*paymentmodules.MethodData)
	var methodIds []int

	for rows.Next() {
		var methodId int
		var code, name, description, pmType, status, image string
		var minAmount, maxAmount int
		var createdAt, updatedAt time.Time
		var roleId int
		var feeAmount, feePercentage float64
		var calculationType string

		err := rows.Scan(
			&methodId, &code, &name, &description, &pmType,
			&minAmount, &maxAmount, &status, &image,
			&createdAt, &updatedAt,
			&roleId, &feeAmount, &feePercentage, &calculationType,
		)
		if err != nil {
			return nil, err
		}

		// Create method if not exists
		if _, exists := methodsMap[methodId]; !exists {
			methodsMap[methodId] = &paymentmodules.MethodData{
				Id:          methodId,
				Code:        code,
				Name:        name,
				Description: description,
				Type:        pmType,
				MinAmount:   minAmount,
				MaxAmount:   maxAmount,
				Status:      status,
				Image:       image,
				CreatedAt:   createdAt,
				UpdatedAt:   updatedAt,
			}
			methodIds = append(methodIds, methodId)
		}

	}

	// Convert map to slice maintaining order
	var methods []paymentmodules.MethodData
	for _, id := range methodIds {
		methods = append(methods, *methodsMap[id])
	}

	return methods, nil
}

func (repo *PaymentRepositories) buildSetClause(req *paymentmodules.UpdateMethodData) (string, []interface{}) {
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	v := reflect.ValueOf(req).Elem()
	t := reflect.TypeOf(req).Elem()

	fieldMap := map[string]string{
		"Name":        "name",
		"Description": "description",
		"Type":        "type",
		"MinAmount":   "min_amount",
		"MaxAmount":   "max_amount",
		"Status":      "status",
		"Image":       "image",
	}

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldName := t.Field(i).Name

		if dbColumn, exists := fieldMap[fieldName]; exists && !field.IsNil() {
			setParts = append(setParts, fmt.Sprintf("%s = $%d", dbColumn, argIndex))
			args = append(args, field.Elem().Interface())
			argIndex++
		}
	}

	// Always update updated_at
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())

	return strings.Join(setParts, ", "), args
}
