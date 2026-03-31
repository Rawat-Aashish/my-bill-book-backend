package dbutil

import "gorm.io/gorm"

func Reset(db *gorm.DB) error {
	return db.Exec(`
		TRUNCATE TABLE
			auth_tokens,
			order_items,
			orders,
			products_ingredients,
			product_images,
			products,
			users
		RESTART IDENTITY CASCADE;
	`).Error
}
