package otomax

import (
	"context"
	"database/sql"
	"math"
)

type OtomaxRepository struct {
	db *sql.DB
}

func NewOtomaxRepository(db *sql.DB) *OtomaxRepository {
	return &OtomaxRepository{
		db: db,
	}
}

func (repo *OtomaxRepository) GetProduct(c context.Context) ([]OtomaxProduct, error) {
	query := `
		SELECT kode, harga_jual, nama
		FROM produk
		WHERE aktif = 1
	`
	rows, err := repo.db.QueryContext(c, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // Jangan lupa close rows

	var produks []OtomaxProduct
	for rows.Next() {
		var produk OtomaxProduct
		var hargaJual float64 // Variable sementara untuk scan

		err := rows.Scan(
			&produk.Kode,
			&hargaJual, // Scan ke variable sementara dulu
			&produk.Name,
		)
		if err != nil {
			return nil, err
		}

		// Convert setelah scan
		produk.HargaJual = int(math.Round(hargaJual))
		produks = append(produks, produk)
	}

	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return produks, nil
}
