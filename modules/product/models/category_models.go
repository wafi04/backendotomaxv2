package models

import "time"

type Category struct {
	ID              int       `db:"id" json:"id"`
	Name            string    `db:"name" json:"name"`
	CategoryType    string    `db:"category_type" json:"category_type,omitempty"`
	Brand           string    `db:"brand" json:"brand"`
	SubName         string    `db:"sub_name" json:"sub_name,omitempty"`
	IsCheckNickname bool      `db:"is_check_nickname" json:"is_check_nickname"`
	Thumbnail       *string   `db:"thumbnail" json:"thumbnail,omitempty"`
	Information     *string   `db:"information" json:"information,omitempty"`
	BannerURL       *string   `db:"banner_url" json:"banner_url,omitempty"`
	SortOrder       int       `db:"sort_order" json:"sort_order"`
	IsActive        bool      `db:"is_active" json:"is_active"`
	IsDeleted       bool      `db:"is_deleted" json:"is_deleted"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type UpsertCategory struct {
	Name            string  `json:"name"`
	SubName         string  `json:"subName"`
	Brand           string  `json:"brand"`
	Thumbnail       string  `json:"thumbnail"`
	BannerUrl       *string `json:"bannerUrl"`
	IsActive        bool    `json:"isActive"`
	Information     *string `json:"information,omitempty"`
	IsCheckNickname bool    `json:"isCheckNickname"`
}
