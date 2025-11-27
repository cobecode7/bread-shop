package handlers

import (
	"bread-shop/db"
	"bread-shop/models"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// HomeHandler يعرض الصفحة الرئيسية
func HomeHandler(c *gin.Context) {
	// جلب المنتجات من قاعدة البيانات
	fmt.Println("HomeHandler: Querying products from database")
	rows, err := db.DB.Query("SELECT id, name, description, price, image_url, category, is_available, is_special, special_price FROM products LIMIT 3")
	if err != nil {
		fmt.Printf("HomeHandler: Error querying products: %v\n", err)
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب المنتجات",
			"error":   err.Error(),
		})
		return
	}
	defer rows.Close()
	
	fmt.Println("HomeHandler: Query executed successfully")

	var products []models.Product
	count := 0
	for rows.Next() {
		var product models.Product
		var specialPrice sql.NullFloat64
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageURL, &product.Category, &product.IsAvailable, &product.IsSpecial, &specialPrice); err != nil {
			fmt.Printf("HomeHandler: Error scanning product: %v\n", err)
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{
				"message": "حدث خطأ في قراءة بيانات المنتجات",
				"error":   err.Error(),
			})
			return
		}
		if specialPrice.Valid {
			product.SpecialPrice = specialPrice.Float64
		}
		products = append(products, product)
		count++
	}
	
	fmt.Printf("HomeHandler: Successfully read %d products\n", count)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":      "متجر الخبز",
		"products":   products,
		"activePage": "home",
	})
}

// ProductsHandler يعرض صفحة جميع المنتجات
func ProductsHandler(c *gin.Context) {
	// جلب المنتجات من قاعدة البيانات
	rows, err := db.DB.Query("SELECT id, name, description, price, image_url, category, is_available, is_special, special_price FROM products")
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"message": "حدث خطأ في جلب المنتجات",
		})
		return
	}
	defer rows.Close()
	
	fmt.Println("HomeHandler: Query executed successfully")

	var products []models.Product
	for rows.Next() {
		var product models.Product
		var specialPrice sql.NullFloat64
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageURL, &product.Category, &product.IsAvailable, &product.IsSpecial, &specialPrice); err != nil {
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{
				"message": "حدث خطأ في قراءة بيانات المنتجات",
				"error":   err.Error(),
			})
			return
		}
		if specialPrice.Valid {
			product.SpecialPrice = specialPrice.Float64
		}
		products = append(products, product)
	}

	c.HTML(http.StatusOK, "products.html", gin.H{
		"title":      "منتجاتنا",
		"products":   products,
		"activePage": "products",
	})
}

// ProductHandler يعرض تفاصيل منتج محدد
func ProductHandler(c *gin.Context) {
	id := c.Param("id")

	// التحقق من أن المعرف رقم صحيح
	productID, err := strconv.Atoi(id)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{
			"message": "معرف المنتج غير صالح",
		})
		return
	}

	// جلب المنتج من قاعدة البيانات
	row := db.DB.QueryRow("SELECT id, name, description, price, image_url, category, ingredients, nutrition_info, weight, is_available, is_special, special_price FROM products WHERE id = $1", productID)

	var product models.Product
	var specialPrice sql.NullFloat64
	err = row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageURL, &product.Category, &product.Ingredients, &product.NutritionInfo, &product.Weight, &product.IsAvailable, &product.IsSpecial, &specialPrice)
	if specialPrice.Valid {
		product.SpecialPrice = specialPrice.Float64
	}
	if err != nil {
		c.HTML(http.StatusNotFound, "error.html", gin.H{
			"message": "المنتج غير موجود",
		})
		return
	}

	c.HTML(http.StatusOK, "product.html", gin.H{
		"title":      product.Name,
		"product":    product,
		"activePage": "products",
	})
}
