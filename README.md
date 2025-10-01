# Fullstack Developer Test - Microservices Application

Event-driven microservices application built with NestJS and Golang, featuring product and order management with Redis caching and RabbitMQ message broker.

### Services

- **Product Service (NestJS)**: Manages products, handles product creation, retrieval with Redis caching, and listens to order events to reduce stock
- **Order Service (Golang)**: Manages orders, validates products before order creation, publishes order events, handles high throughput (1000+ req/s)
- **RabbitMQ**: Message broker for asynchronous event communication
- **Redis**: Caching layer for frequently accessed data
- **PostgreSQL**: Primary database for both services

## Tech Stack

- **Product Service**: NestJS, TypeORM, TypeScript, Jest
- **Order Service**: Golang, Gin, GORM, Testify
- **Message Broker**: RabbitMQ
- **Cache**: Redis
- **Database**: PostgreSQL
- **Containerization**: Docker, Docker Compose
- **Testing**: Jest (NestJS), Go Test (Golang), k6 (Load Testing)

## Features

### Product Service
- Create products with name, price, and quantity
- Get product by ID with Redis caching (1-hour TTL)
- Emit `product.created` events on product creation
- Listen to `order.created` events and reduce product quantity
- Automatic cache invalidation on quantity updates
- Unit tests with mocking

### Order Service
- Create orders with product validation
- Fetch product info from product-service before order creation
- Get orders by product ID with Redis caching
- Publish `order.created` events to RabbitMQ
- Handle 1000+ requests/second (tested with k6)
- Unit tests with mocking

## Prerequisites

- Docker & Docker Compose
- Node.js 22+ (for local development)
- Go 1.25+ (for local development)
- k6 (for load testing): `brew install k6` or [download here](https://k6.io/docs/get-started/installation/)

## Quick Start

### 1. Clone the Repository

```bash
git clone <your-repo-url>
cd fullstack-test
```

### 2. Run with Docker Compose

```bash
docker-compose up --build
```

Wait for all services to start. You should see:
- PostgreSQL ready on port 5432
- Redis ready on port 6379
- RabbitMQ ready on ports 5672 (AMQP) and 15672 (Management UI)
- Product Service ready on port 3000
- Order Service ready on port 3001

### 3. Verify Services

**Product Service Health:**
```bash
curl http://localhost:3000/products
```

**Order Service Health:**
```bash
curl http://localhost:3001/orders/product/test-id
```

**RabbitMQ Management UI:**
Open http://localhost:15672 (guest/guest)

## API Documentation

### Product Service (Port 3000)

#### Create Product
```bash
curl -X POST http://localhost:3000/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "price": 1500,
    "qty": 50
  }'
```

**Response:**
```json
{
  "id": "uuid-here",
  "name": "Laptop",
  "price": 1500,
  "qty": 50,
  "createdAt": "2025-10-01T20:50:54.000Z"
}
```

#### Get Product by ID
```bash
curl http://localhost:3000/products/{product-id}
```

**Response:**
```json
{
  "id": "uuid-here",
  "name": "Laptop",
  "price": 1500,
  "qty": 50,
  "createdAt": "2025-10-01T20:50:54.000Z"
}
```

### Order Service (Port 3001)

#### Create Order
```bash
curl -X POST http://localhost:3001/orders \
  -H "Content-Type: application/json" \
  -d '{
    "productId": "your-product-uuid",
    "totalPrice": 1500
  }'
```

**Response:**
```json
{
  "id": "uuid-here",
  "productId": "product-uuid",
  "totalPrice": 1500,
  "status": "pending",
  "createdAt": "2025-10-01T20:51:06.000Z"
}
```

#### Get Orders by Product ID
```bash
curl http://localhost:3001/orders/product/{product-id}
```

**Response:**
```json
[
  {
    "id": "order-uuid-1",
    "productId": "product-uuid",
    "totalPrice": 1500,
    "status": "pending",
    "createdAt": "2025-10-01T20:51:06.000Z"
  }
]
```

## Event Flow

### Product Creation Flow
```
Client → POST /products → Product Service
         ↓
Product Service → Save to DB
         ↓
Product Service → Emit "product.created" → RabbitMQ
```

### Order Creation Flow
```
Client → POST /orders → Order Service
         ↓
Order Service → Validate Product (GET /products/:id)
         ↓
Order Service → Save Order to DB
         ↓
Order Service → Emit "order.created" → RabbitMQ
         ↓
Product Service (listener) → Reduce Product Qty
         ↓
Product Service → Update DB & Invalidate Cache
```

## Testing

### Unit Tests

**Product Service:**
```bash
cd product-service
npm test
```

**Order Service:**
```bash
cd order-service
go test -v ./...
```

### Performance Test (k6)

**Prerequisites:**
1. Ensure services are running
2. Install k6

**Run Load Test:**
```bash
k6 run load-test.js
```

**Expected Results:**
- 1000+ virtual users
- 95% requests under 500ms
- Error rate < 5%

**Sample Output:**
```
     ✓ create order status is 201
     ✓ create order response has id
     ✓ get orders status is 200
     ✓ get orders response is array

     checks.........................: 99.95% ✓ 45234 ✗ 23
     data_received..................: 15 MB  42 kB/s
     data_sent......................: 8.2 MB 23 kB/s
     http_req_duration..............: avg=245ms min=12ms med=198ms max=1.2s p(95)=456ms
     http_reqs......................: 23456  654/s
     iteration_duration.............: avg=1.5s  min=1s   med=1.4s  max=3s
```

## Database Schema

### Products Table
```sql
CREATE TABLE products (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name VARCHAR(255) NOT NULL,
  price DECIMAL(10,2) NOT NULL,
  qty INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Orders Table
```sql
CREATE TABLE orders (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  product_id UUID NOT NULL,
  total_price DECIMAL(10,2) NOT NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'pending',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Caching Strategy

### Product Cache
- **Key**: `product:{productId}`
- **TTL**: 1 hour (3600 seconds)
- **Invalidation**: On quantity update

###
