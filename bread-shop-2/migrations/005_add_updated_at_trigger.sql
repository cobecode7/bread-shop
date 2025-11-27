-- إضافة حقل updated_at وتريجر التحديث التلقائي لجدول المستخدمين
-- هذا الملف يحل محل ملفات الترحيل 005 و 006 و 007 غير الفعالة

-- التحقق من وجود حقل updated_at وإضافته إذا لم يكن موجوداً
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name='users'
        AND column_name='updated_at'
    ) THEN
        ALTER TABLE users ADD COLUMN updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;
        RAISE NOTICE 'تمت إضافة حقل updated_at بنجاح';
    ELSE
        RAISE NOTICE 'حقل updated_at موجود بالفعل';
    END IF;
END $$;

-- إنشاء دالة تحديث التاريخ
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- التحقق من وجود التريجر وإضافته إذا لم يكن موجوداً
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 
        FROM information_schema.triggers 
        WHERE trigger_name = 'update_users_updated_at'
        AND event_object_table = 'users'
    ) THEN
        CREATE TRIGGER update_users_updated_at
            BEFORE UPDATE ON users
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
        RAISE NOTICE 'تمت إضافة التريجر update_users_updated_at بنجاح';
    ELSE
        RAISE NOTICE 'التريجر update_users_updated_at موجود بالفعل';
    END IF;
END $$;