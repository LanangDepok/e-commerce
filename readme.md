# E-Commerce Backend API

API e-commerce dengan fitur lengkap menggunakan Golang, PostgreSQL, dan clean architecture.

## 🚀 Fitur Baru

✅ **Pagination** - Semua endpoint list sekarang mendukung pagination
✅ **More Dummy Data** - 47 products, 10 categories, 10 customers, 5 sample orders

## Pagination Usage

Semua endpoint list mendukung query parameters:
- `page` - Nomor halaman (default: 1)
- `page_size` - Jumlah item per halaman (default: 10, max: 100)

**Contoh:**
```bash
# Get products dengan pagination
GET /api/products?page=1&page_size=20

# Get categories halaman 2 dengan 5 items per page
GET /api/categories?page=2&page_size=5

# Get products by category dengan pagination
GET /api/products/category/{categoryId}?page=1&page_size=10
```

**Response Format dengan Pagination:**
```json
{
  "status": "success",
  "message": "success get all products",
  "data": [...],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total_items": 47,
    "total_pages": 5
  }
}
```

## 📊 Dummy Data yang Diseeder

- **Users:**
  - 1 Admin (admin@example.com / admin123)
  - 10 Customers (customer1@example.com to customer10@example.com / customer123)

- **Categories:** 10 categories
  - Electronics, Fashion, Books, Home & Kitchen, Sports & Outdoors, 
    Beauty & Personal Care, Toys & Games, Automotive, Health & Wellness, 
    Food & Beverages

- **Products:** 47 products across all categories
  - Electronics: 10 items (Laptops, Smartphones, Headphones, etc.)
  - Fashion: 10 items (Shirts, Jeans, Jackets, Shoes, etc.)
  - Books: 10 items (Tech books, Self-help, Fiction, etc.)
  - Home & Kitchen: 5 items (Air Fryer, Blender, etc.)
  - Sports: 5 items (Yoga Mat, Dumbbells, Bikes, etc.)
  - Beauty: 5 items (Skincare, Hair Dryer, etc.)
  - Toys & Games: 5 items (LEGO, Board Games, RC Cars, etc.)

- **Orders:** 5 sample orders with history

## 🔧 API Endpoints

### Products (dengan Pagination)
```bash
# Get all products (paginated)
curl "http://localhost:8080/api/products?page=1&page_size=10"

# Get products by category (paginated)
curl "http://localhost:8080/api/products/category/{categoryId}?page=1&page_size=20"
```

### Categories (dengan Pagination)
```bash
# Get all categories (paginated)
curl "http://localhost:8080/api/categories?page=1&page_size=10"
```

## 🎯 Pagination Best Practices

1. **Default Values:**
   - Default page = 1
   - Default page_size = 10
   - Max page_size = 100

2. **Response:**
   - Includes pagination metadata
   - Total items & total pages
   - Current page & page size

3. **Performance:**
   - Efficient SQL queries dengan LIMIT & OFFSET
   - Count queries untuk total items
   - Index pada kolom created_at untuk sorting

## 🔑 Test Accounts

**Admin Access:**
```
Email: admin@example.com
Password: admin123
```

**Customer Access:**
```
Email: customer1@example.com
Password: customer123
```

(customer2 s/d customer10 juga tersedia dengan password yang sama)