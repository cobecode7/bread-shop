
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
)

func main() {
	// إنشاء مجلد الصور إذا لم يكن موجودًا
	imgDir := "static/images"
	if err := os.MkdirAll(imgDir, 0755); err != nil {
		panic(err)
	}

	// قائمة الصور التي سيتم إنشاؤها
	images := []struct {
		filename string
		bgColor  color.RGBA
		text     string
	}{
		{"arabic-bread.jpg", color.RGBA{210, 180, 140, 255}, "خبز بلدي"},
		{"thai-bread.jpg", color.RGBA{205, 133, 63, 255}, "خبز تايلندي"},
		{"whole-grain-bread.jpg", color.RGBA{139, 69, 19, 255}, "خبز صحي"},
		{"croissant.jpg", color.RGBA{255, 228, 196, 255}, "كرواسون"},
		{"birthday-cake.jpg", color.RGBA{255, 192, 203, 255}, "كعكة عيد الميلاد"},
		{"mango-mousse.jpg", color.RGBA{255, 215, 0, 255}, "مانجو موس"},
	}

	// إنشاء وحفظ كل صورة
	for _, img := range images {
		createImage(filepath.Join(imgDir, img.filename), img.bgColor, img.text)
	}
}

func createImage(filename string, bgColor color.RGBA, text string) {
	// إنشاء صورة جديدة بحجم 800x600
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))

	// ملء الخلفية باللون المحدد
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)

	// إنشاء ملف الصورة
	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// حفظ الصورة بتنسيق JPEG
	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 90}); err != nil {
		panic(err)
	}
}
