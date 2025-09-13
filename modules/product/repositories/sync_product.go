package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/wafi04/backendotomaxv2/modules/providers/integrations/digiflazz"
)

type SyncProducts struct {
	digiflazz *digiflazz.DigiflazzService
	db        *sql.DB
}

func NewSyncProducts(digiflazz *digiflazz.DigiflazzService, db *sql.DB) *SyncProducts {
	return &SyncProducts{
		digiflazz: digiflazz,
		db:        db,
	}
}

func (repo *SyncProducts) processProduct(ctx context.Context, productData *digiflazz.ProductData, providerID int64) error {

	if err := repo.ValidateProductData(productData); err != nil {
		return fmt.Errorf("invalid product data: %w", err)
	}

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	isActive := productData.BuyerProductStatus && productData.SellerProductStatus

	productID, err := repo.UpsertProductTx(ctx, tx, productData, isActive, providerID)
	if err != nil {
		return fmt.Errorf("failed to upsert product: %w", err)
	}
	err = repo.UpsertProviderProductTx(ctx, tx, productData, int64(productID), providerID)
	if err != nil {
		return fmt.Errorf("failed to upsert product: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
func CleanProductName(productName, brand string) string {
	if strings.HasPrefix(productName, brand) {
		name := strings.TrimPrefix(productName, brand)
		return strings.TrimSpace(name)
	}
	return productName
}
func (s *SyncProducts) UpsertProductTx(ctx context.Context, tx *sql.Tx, productData *digiflazz.ProductData, isActive bool, providerID int64) (int, error) {
	basePrice := int64(productData.Price)
	productName := CleanProductName((productData.ProductName), (productData.Brand))
	query := `
		INSERT INTO products (
			name,
			code,
			category_brand,
			base_price,
			main_provider_id,
			description,
			is_active,
			is_deleted,
			created_at,
			updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, false, $8, $9
		)
		ON CONFLICT (code) 
		DO UPDATE SET
			base_price = EXCLUDED.base_price,
			is_active = EXCLUDED.is_active,
			updated_at = EXCLUDED.updated_at
		WHERE 
			products.base_price != EXCLUDED.base_price OR
			products.is_active != EXCLUDED.is_active
		RETURNING id

	`

	productIsActive := productData.BuyerProductStatus && productData.SellerProductStatus
	var productID int64

	err := tx.QueryRowContext(ctx, query,
		productName,
		productData.BuyerSkuCode, // $2
		productData.Brand,        // $3
		basePrice,
		providerID,       // $5
		productData.Desc, // $6
		productIsActive,  // $7
		time.Now(),       // $8
		time.Now(),       // $9
	).Scan(&productID)

	if err != nil {
		return 0, fmt.Errorf("failed to upsert product %s: %w", productData.BuyerSkuCode, err)
	}

	return int(productID), nil
}
func (s *SyncProducts) UpsertProviderProductTx(ctx context.Context, tx *sql.Tx, productData *digiflazz.ProductData, productID, providerID int64) error {

	providerPrice := int64(productData.Price)
	query := `
		INSERT INTO product_providers (
			provider_id,
			product_id,
			product_code,
			provider_price,
			is_active,
			is_deleted,
			created_at,
			updated_at
		) VALUES (
			$1, $2, $3, $4, $5, false, $6, $7
		)
		ON CONFLICT (provider_id, product_code)
		DO UPDATE SET
			provider_price = EXCLUDED.provider_price,
			is_active = EXCLUDED.is_active,
			updated_at = EXCLUDED.updated_at
		WHERE 
			product_providers.provider_price != EXCLUDED.provider_price OR
			product_providers.is_active != EXCLUDED.is_active OR
			product_providers.product_id != EXCLUDED.product_id;

	`

	_, err := tx.ExecContext(ctx, query,
		providerID,
		productID,
		productData.BuyerSkuCode,
		providerPrice,
		productData.BuyerProductStatus && productData.SellerProductStatus, // $5
		time.Now(), // $6
		time.Now(), // $7
	)
	if err != nil {
		return fmt.Errorf("failed to upsert provider product %s: %w", productData.BuyerSkuCode, err)
	}

	return nil
}

func (s *SyncProducts) ValidateProductData(productData *digiflazz.ProductData) error {
	if productData == nil {
		return fmt.Errorf("product data is nil")
	}

	if strings.TrimSpace(productData.BuyerSkuCode) == "" {
		return fmt.Errorf("buyer sku code is required")
	}

	if strings.TrimSpace(productData.ProductName) == "" {
		return fmt.Errorf("product name is required")
	}

	if productData.Price <= 0 {
		return fmt.Errorf("product price must be greater than 0")
	}

	if strings.TrimSpace(productData.Brand) == "" {
		return fmt.Errorf("brand is required")
	}

	return nil
}

func (repo *SyncProducts) SyncProductsWithBatch(ctx context.Context, providerID int64, batchSize int) error {
	products, err := repo.digiflazz.CheckPrice(ctx)
	if err != nil {
		return fmt.Errorf("failed to get products from Digiflazz: %w", err)
	}

	log.Printf("Starting sync of %d products with batch size %d", len(products), batchSize)

	for i := 0; i < len(products); i += batchSize {
		end := i + batchSize
		if end > len(products) {
			end = len(products)
		}

		batch := products[i:end]
		log.Printf("Processing batch %d-%d of %d products", i+1, end, len(products))

		for _, productData := range batch {
			if err := repo.processProduct(ctx, productData, providerID); err != nil {
				log.Printf("Failed to process product %s: %v", productData.BuyerSkuCode, err)
				continue
			}
		}

		if end < len(products) {
			time.Sleep(100 * time.Millisecond)
		}
	}

	log.Printf("Completed sync of %d products", len(products))
	return nil
}
