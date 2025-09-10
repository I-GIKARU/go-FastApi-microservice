# Go + FastAPI Microservices

## Architecture
- **Product Service** (Go gRPC, Port 50053): Product catalog
- **Inventory Service** (FastAPI REST, Port 8084): Inventory management
- **GraphQL Server** (Port 8081): Unified API for both services
- **Mixed Stack**: Go for high-performance gRPC, Python for rapid API development

## Services

### Product Service (Go)
- **Type**: gRPC
- **Endpoint**: `ProductService.GetProducts()`
- **Port**: 50053
- **Returns**: Product list with ID, name, and price

### Inventory Service (FastAPI)
- **Type**: REST API
- **Endpoints**: 
  - `GET /inventory` - Basic inventory data
  - `GET /inventory-with-products` - Enhanced inventory with product info
- **Port**: 8084
- **Returns**: JSON inventory data

### GraphQL Server
- **Port**: 8081
- **Queries**:
  - `?query=products` - Get all products via gRPC
  - `?query=inventory` - Get inventory data

## Quick Start

```bash
# Start Product Service (Go)
cd product-service
go run main.go

# Start Inventory Service (FastAPI)
cd inventory-service
source .venv/bin/activate
python main.py

# Start GraphQL Server (new terminal)
cd graphql-server
go run main.go
```

## Testing

### GraphQL Endpoints
```bash
# Test products
curl "http://localhost:8081/graphql?query=products"
# Expected: {"data":{"products":[{"id":1,"name":"Laptop","price":999.99},{"id":2,"name":"Phone","price":599.99}]}}

# Test inventory
curl "http://localhost:8081/graphql?query=inventory"
# Expected: {"data":{"inventory":[{"product_id":1,"quantity":50},{"product_id":2,"quantity":30}]}}
```

### FastAPI REST Endpoints
```bash
# Test inventory service
curl http://localhost:8084/inventory
# Expected: [{"product_id":1,"quantity":50},{"product_id":2,"quantity":30}]

# Test enhanced inventory
curl http://localhost:8084/inventory-with-products
# Expected: [{"id":1,"name":"Laptop","price":999.99,"quantity":50},{"id":2,"name":"Phone","price":599.99,"quantity":30}]
```

### gRPC Testing (with grpcurl)
```bash
# Test product service
grpcurl -plaintext localhost:50053 product.ProductService/GetProducts
```

## Setup

### Go Service
```bash
go mod tidy
```

### FastAPI Service
```bash
uv venv
source .venv/bin/activate
uv pip install -r requirements.txt
```

## Protocol Buffers
- `proto/product.proto` - Product service definitions

## Dependencies
- **Go**: 1.24+, gRPC, protobuf
- **Python**: FastAPI, uvicorn, optional gRPC client libraries
# go-FastApi-microservice
