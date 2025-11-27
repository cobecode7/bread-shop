-- إضافة بعض المنتجات الافتراضية
INSERT INTO products (name, description, price, image_url, category, ingredients, nutrition_info, weight, is_available, is_special, special_price) VALUES
('خبز بلدي', 'خبز بلدي طازج من الفرن', 5.00, '/static/images/arabic-bread.jpg', 'خبز عربي', 'دقيق، ماء، خميرة، ملح', 'سعرات حرارية: 215 لكل 100جم', 200.0, true, false, 0.0),
('خبز تايلندي', 'خبز تايلندي لذيذ ومقرمش', 7.50, '/static/images/thai-bread.jpg', 'خبز خاص', 'دقيق الأرز، حليب جوز الهند، سكر، خميرة', 'سعرات حرارية: 280 لكل 100جم', 150.0, true, true, 6.75),
('خبز صحي', 'خبز مصنوع من الحبوب الكاملة', 10.00, '/static/images/whole-grain-bread.jpg', 'خبز صحي', 'دقيق القمح الكامل، بذور الكتان، بذور الشيا، خميرة', 'سعرات حرارية: 247 لكل 100جم', 250.0, true, false, 0.0),
('كرواسون', 'كرواسون فرنسي زبدى', 8.00, '/static/images/croissant.jpg', 'معجنات', 'دقيق، زبدة، خميرة، حليب، سكر', 'سعرات حرارية: 406 لكل 100جم', 80.0, true, false, 0.0),
('كعكة عيد الميلاد', 'كعكة عيد ميلاد بالكريمة', 35.00, '/static/images/birthday-cake.jpg', 'حلويات', 'دقيق، سكر، بيض، زبدة، حليب، كريمة', 'سعرات حرارية: 350 لكل 100جم', 500.0, true, true, 31.50),
('مانجو موس', 'حلوى مانجو موس منعشة', 15.00, '/static/images/mango-mousse.jpg', 'حلويات', 'مانجو، كريمة، جيلاتين', 'سعرات حرارية: 180 لكل 100جم', 200.0, true, false, 0.0)
ON CONFLICT DO NOTHING;

-- إضافة الأدوار الافتراضية
INSERT INTO roles (name, description) VALUES
('admin', 'مدير النظام'),
('user', 'مستخدم عادي'),
('manager', 'مدير المتجر'),
('employee', 'موظف المتجر')
ON CONFLICT DO NOTHING;

-- إضافة الصلاحيات الافتراضية
INSERT INTO permissions (name, description) VALUES
('view_products', 'عرض المنتجات'),
('manage_products', 'إدارة المنتجات'),
('view_users', 'عرض المستخدمين'),
('manage_users', 'إدارة المستخدمين'),
('view_orders', 'عرض الطلبات'),
('manage_orders', 'إدارة الطلبات'),
('view_reports', 'عرض التقارير'),
('manage_roles', 'إدارة الأدوار والصلاحيات')
ON CONFLICT DO NOTHING;

-- ربط الأدوار بالصلاحيات
-- صلاحيات المدير
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- صلاحيات المستخدم العادي
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'user' AND p.name IN ('view_products', 'view_orders')
ON CONFLICT DO NOTHING;

-- صلاحيات مدير المتجر
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'manager' AND p.name IN ('view_products', 'manage_products', 'view_users', 'view_orders', 'manage_orders', 'view_reports')
ON CONFLICT DO NOTHING;

-- صلاحيات موظف المتجر
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'employee' AND p.name IN ('view_products', 'view_orders', 'manage_orders')
ON CONFLICT DO NOTHING;
