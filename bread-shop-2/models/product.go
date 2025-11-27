package models

// Product يمثل منتج الخبز
type Product struct {
	ID          int     `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Description string  `json:"description" db:"description"`
	Price       float64 `json:"price" db:"price"`
	ImageURL    string  `json:"image_url" db:"image_url"`
	Category    string  `json:"category" db:"category"`
	Ingredients string  `json:"ingredients" db:"ingredients"`
	NutritionInfo string `json:"nutrition_info" db:"nutrition_info"`
	Weight      float64 `json:"weight" db:"weight"`
	IsAvailable bool    `json:"is_available" db:"is_available"`
	IsSpecial   bool    `json:"is_special" db:"is_special"`
	SpecialPrice float64 `json:"special_price" db:"special_price"`
}
