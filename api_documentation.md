# E-Commerce API Documentation

## Base URL
```
http://localhost:8080/api
```

## Authentication
Most endpoints require JWT token in Authorization header:
```
Authorization: Bearer <your_token_here>
```

---

## 📝 Table of Contents
- [Authentication](#authentication-endpoints)
- [Categories](#categories-endpoints)
- [Products](#products-endpoints)
- [Cart](#cart-endpoints)
- [Orders](#orders-endpoints)

---

## Authentication Endpoints

### 1. Register
Create a new customer account.

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "registration successful",
  "data": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com",
    "role": "customer",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Response (400):**
```json
{
  "status": "error",
  "message": "email already registered"
}
```

---

### 2. Login
Authenticate and get JWT token.

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "uuid",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "customer"
    }
  }
}
```

**Error Response (401):**
```json
{
  "status": "error",
  "message": "invalid email or password"
}
```

---

## Categories Endpoints

### 1. Get All Categories
Get paginated list of categories.

**Endpoint:** `GET /categories`

**Query Parameters:**
- `page` (optional): Page number, default 1
- `page_size` (optional): Items per page, default 10, max 100

**Example:** `GET /categories?page=1&page_size=10`

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get all categories",
  "data": [
    {
      "id": "uuid",
      "name": "Electronics",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total_items": 10,
    "total_pages": 1
  }
}
```

---

### 2. Get Category by ID
Get single category details.

**Endpoint:** `GET /categories/{id}`

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get category",
  "data": {
    "id": "uuid",
    "name": "Electronics",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Response (404):**
```json
{
  "status": "error",
  "message": "category not found"
}
```

---

### 3. Create Category (Admin Only)
Create a new category.

**Endpoint:** `POST /admin/categories`

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Request Body:**
```json
{
  "name": "New Category"
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success add new category",
  "data": {
    "id": "uuid",
    "name": "New Category",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 4. Update Category (Admin Only)
Update existing category.

**Endpoint:** `PUT /admin/categories/{id}`

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Request Body:**
```json
{
  "name": "Updated Category Name"
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success update category",
  "data": {
    "id": "uuid",
    "name": "Updated Category Name",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 5. Delete Category (Admin Only)
Delete a category.

**Endpoint:** `DELETE /admin/categories/{id}`

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success delete category",
  "data": null
}
```

---

## Products Endpoints

### 1. Get All Products
Get paginated list of products.

**Endpoint:** `GET /products`

**Query Parameters:**
- `page` (optional): Page number, default 1
- `page_size` (optional): Items per page, default 10, max 100

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get all products",
  "data": [
    {
      "id": "uuid",
      "category_id": "uuid",
      "name": "Laptop Gaming RTX 4090",
      "description": "High performance gaming laptop",
      "price": 35000000,
      "stock": 5,
      "image_url": "/uploads/product.jpg",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total_items": 47,
    "total_pages": 5
  }
}
```

---

### 2. Get Product by ID
Get single product details.

**Endpoint:** `GET /products/{id}`

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get product",
  "data": {
    "id": "uuid",
    "category_id": "uuid",
    "name": "Laptop Gaming RTX 4090",
    "description": "High performance gaming laptop",
    "price": 35000000,
    "stock": 5,
    "image_url": "/uploads/product.jpg",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 3. Get Products by Category
Get products filtered by category.

**Endpoint:** `GET /products/category/{categoryId}`

**Query Parameters:**
- `page` (optional): Page number, default 1
- `page_size` (optional): Items per page, default 10

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get products by category",
  "data": [...],
  "pagination": {...}
}
```

---

### 4. Create Product (Admin Only)
Create a new product with image upload.

**Endpoint:** `POST /admin/products`

**Headers:**
```
Authorization: Bearer <admin_token>
Content-Type: multipart/form-data
```

**Form Data:**
- `data` (JSON string):
```json
{
  "category_id": "uuid",
  "name": "New Product",
  "description": "Product description",
  "price": 1000000,
  "stock": 10
}
```
- `image` (file): Product image file

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success add new product",
  "data": {
    "id": "uuid",
    "category_id": "uuid",
    "name": "New Product",
    "description": "Product description",
    "price": 1000000,
    "stock": 10,
    "image_url": "/uploads/abc123.jpg",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 5. Update Product (Admin Only)
Update existing product.

**Endpoint:** `PUT /admin/products/{id}`

**Headers:**
```
Authorization: Bearer <admin_token>
Content-Type: multipart/form-data
```

**Form Data:**
- `data` (JSON string): Same as create
- `image` (file, optional): New product image

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success update product",
  "data": {...}
}
```

---

### 6. Delete Product (Admin Only)
Delete a product.

**Endpoint:** `DELETE /admin/products/{id}`

**Headers:**
```
Authorization: Bearer <admin_token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success delete product",
  "data": null
}
```

---

## Cart Endpoints

### 1. Get Cart
Get current user's cart items.

**Endpoint:** `GET /cart`

**Headers:**
```
Authorization: Bearer <token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get cart",
  "data": [
    {
      "id": "cart-uuid",
      "user_id": "user-uuid",
      "product_id": "product-uuid",
      "quantity": 2,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z",
      "product": {
        "id": "product-uuid",
        "name": "Laptop Gaming",
        "price": 35000000,
        "stock": 5,
        "image_url": "/uploads/product.jpg"
      }
    }
  ]
}
```

---

### 2. Add to Cart
Add product to cart.

**Endpoint:** `POST /cart`

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "product_id": "uuid",
  "quantity": 2
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success add to cart",
  "data": {
    "id": "uuid",
    "user_id": "uuid",
    "product_id": "uuid",
    "quantity": 2,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Responses:**
- `400`: Product not found
- `400`: Insufficient stock

---

### 3. Update Cart Item
Update quantity of cart item.

**Endpoint:** `PUT /cart/{id}`

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "quantity": 3
}
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success update cart",
  "data": {...}
}
```

---

### 4. Delete Cart Item
Remove item from cart.

**Endpoint:** `DELETE /cart/{id}`

**Headers:**
```
Authorization: Bearer <token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success delete cart item",
  "data": null
}
```

---

## Orders Endpoints

### 1. Checkout
Create order from cart items.

**Endpoint:** `POST /checkout`

**Headers:**
```
Authorization: Bearer <token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "payment successful",
  "data": {
    "id": "order-uuid",
    "user_id": "user-uuid",
    "total_amount": 70000000,
    "status": "paid",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**Error Responses:**
- `400`: Cart is empty
- `400`: Insufficient stock for product: {name}

---

### 2. Get Order History
Get list of user's orders.

**Endpoint:** `GET /orders`

**Headers:**
```
Authorization: Bearer <token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get order history",
  "data": [
    {
      "id": "uuid",
      "user_id": "uuid",
      "total_amount": 70000000,
      "status": "paid",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

---

### 3. Get Order Detail
Get detailed information of specific order.

**Endpoint:** `GET /orders/{id}`

**Headers:**
```
Authorization: Bearer <token>
```

**Success Response (200):**
```json
{
  "status": "success",
  "message": "success get order detail",
  "data": {
    "order": {
      "id": "uuid",
      "user_id": "uuid",
      "total_amount": 70000000,
      "status": "paid",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    },
    "items": [
      {
        "id": "uuid",
        "order_id": "uuid",
        "product_id": "uuid",
        "quantity": 2,
        "price": 35000000,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ]
  }
}
```

---

## Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 400 | Bad Request (validation error) |
| 401 | Unauthorized (invalid/missing token) |
| 403 | Forbidden (no permission) |
| 404 | Not Found |
| 500 | Internal Server Error |

---

## Default Login Credentials

### Admin
- Email: `admin@example.com`
- Password: `admin123`

### Customer
- Email: `customer1@example.com` (or customer2, customer3, etc.)
- Password: `customer123`

---

## Testing with cURL

### Register
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

### Get Products
```bash
curl http://localhost:8080/api/products?page=1&page_size=10
```

### Add to Cart (requires token)
```bash
curl -X POST http://localhost:8080/api/cart \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": "PRODUCT_UUID",
    "quantity": 2
  }'
```