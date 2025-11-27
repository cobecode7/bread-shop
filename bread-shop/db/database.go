package db

import (
	"database/sql"
	"fmt"

	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB يقوم بتهيئة الاتصال بقاعدة البيانات
func InitDB() error {
	// قراءة متغيرات البيئة
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "bread_shop")

	// إنشاء سلسلة الاتصال
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// فتح الاتصال بقاعدة البيانات
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}

	// التحقق من الاتصال
	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("failed to ping database: %v", err)
	}

	fmt.Println("Database connection established")



	// تشغيل الترحيلات
	if err := RunMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %v", err)
	}

	return nil
}

// CloseDB يغلق الاتصال بقاعدة البيانات
func CloseDB() {
	if DB != nil {
		DB.Close()
		fmt.Println("Database connection closed")
	}
}

// getEnv يقرأ متغير البيئة أو يعيد القيمة الافتراضية
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}



// RunMigrations ينفذ عمليات الترحيل
func RunMigrations() error {
	fmt.Println("Starting database migrations...")

	// التحقق المسبق من حالة قاعدة البيانات
	fmt.Println("About to run pre-migration checks...")
	if err := preMigrationCheck(); err != nil {
		return fmt.Errorf("pre-migration check failed: %v", err)
	}
	fmt.Println("Pre-migration checks completed successfully!")

	// قراءة ملفات الترحيل من مجلد migrations
	files, err := os.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %v", err)
	}

	// ترتيب الملفات حسب الاسم
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})

	// تنفيذ الترحيلات التي لم يتم تنفيذها بعد
	for _, file := range files {
		// تجاهل الملفات التي ليست ملفات SQL أو تبدأ بـ _
		if !strings.HasSuffix(file.Name(), ".sql") || strings.HasPrefix(file.Name(), "_") {
			continue
		}

		// استخراج رقم الإصدار من اسم الملف
		version := strings.TrimSuffix(file.Name(), ".sql")

		// التحقق مما إذا كان الترحيل قد تم تنفيذه بالفعل
		var count int
		err := DB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = $1", version).Scan(&count)
		if err != nil {
			return fmt.Errorf("failed to check migration status: %v", err)
		}

		// إذا كان الترحيل قد تم تنفيذه بالفعل، تجاوزه
		if count > 0 {
			fmt.Printf("Migration %s already applied, skipping\n", version)
			continue
		}

		// قراءة ملف الترحيل
		content, err := os.ReadFile(filepath.Join("migrations", file.Name()))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %v", file.Name(), err)
		}

		// تنفيذ الترحيل
		_, err = DB.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to apply migration %s: %v", version, err)
		}

		// تسجيل الترحيل في جدول schema_migrations
		_, err = DB.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", version)
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %v", version, err)
		}

		fmt.Printf("Applied migration %s\n", version)
	}

	fmt.Println("All migrations completed successfully")
	return nil
}

// preMigrationCheck ينفذ التحقق المسبق من حالة قاعدة البيانات
func preMigrationCheck() error {
	fmt.Println("Running pre-migration checks...")

	// إنشاء جدول تتبع الترحيلات
	_, err := DB.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)")
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %v", err)
	}

	fmt.Println("Pre-migration checks completed successfully")
	return nil
}