# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **产品管理系统** (Product Management System) built with GoFrame backend and Vue Element Admin frontend. The system manages products, categories, orders, and users with complete CRUD operations.

**Module name**: `good` (defined in go.mod, but code references show `demo` - there's a mismatch)
**Go version**: 1.23.0
**Framework**: GoFrame v2.9.5
**Frontend**: Vue Element Admin (separate repository)

### Business Modules

1. **基础档案 (Master Data)**
   - Category Management (分类管理): CRUD with usage validation
   - Product Management (产品管理): CRUD with pinyin search, custom attributes
   - Unit Management (单位管理): Simple unit dictionary
   - Custom Attributes (自定义属性): Dynamic fields per category

2. **流程使用 (Operations)**
   - Order Management (报价单管理): Create/update/abandon orders with auto-generated order numbers (CK+timestamp+sequence)

3. **User Management (用户管理)**
   - User authentication and CRUD operations

## Common Commands

All commands require the GoFrame CLI tool (`gf`). The CLI will auto-install if missing when using `make` targets.

### Database Setup
```bash
# 1. Create database and import schema
mysql -uroot -p < manifest/sql/schema.sql

# 2. Generate DAO/DO/Entity from database (after schema changes)
make dao
```

### Building and Running
```bash
make build          # Build binary (uses hack/config.yaml, watches for changes)
go run main.go      # Run directly without building
```

### Code Generation
```bash
make ctrl           # Generate controllers from API definitions (gf gen ctrl)
make dao            # Generate DAO/DO/Entity files from database schema
make service        # Generate service interfaces
make enums          # Generate enum files from Go source
```

### GoFrame CLI Management
```bash
make cli            # Install/update GoFrame CLI to latest version
make up             # Update GoFrame framework and CLI to latest stable
```

### Docker and Deployment
```bash
make image          # Build docker image (tags with git commit hash)
make image.push     # Build and push docker image
make deploy         # Deploy to kubectl environment using kustomize
```

## Architecture

### Database Tables

- **category**: Product categories
- **product**: Products with pinyin for fuzzy search
- **unit**: Measurement units
- **category_custom_attr**: Dynamic attributes per category
- **product_custom_attr_value**: Attribute values for products
- **order**: Quotations (报价单) with auto-generated order numbers (CK+YYYYMMDDHHmmss+nnn)
- **order_item**: Quotation line items with product snapshots
- **user**: User accounts with MD5 password hashing

### Request Flow
1. `main.go` → initializes context and runs `cmd.Main`
2. `internal/cmd/cmd.go` → starts HTTP server at `:8000`, registers routes with middleware
3. Routes bound to controllers under `/api/v1/`
4. Controllers implement interfaces defined in `api/` package

### API Structure

All APIs follow RESTful conventions under `/api/v1/`:

**Category APIs**
- GET `/api/v1/category/list` - List categories with pagination
- GET `/api/v1/category/detail` - Get category details
- POST `/api/v1/category/create` - Create category
- POST `/api/v1/category/update` - Update category
- POST `/api/v1/category/delete` - Delete (validates no products using it)

**Product APIs**
- GET `/api/v1/product/list` - List with fuzzy search (name/pinyin/code)
- GET `/api/v1/product/detail` - Get product with custom attributes
- POST `/api/v1/product/create` - Create with auto pinyin generation
- POST `/api/v1/product/update` - Update product and custom attributes
- POST `/api/v1/product/delete` - Soft delete

**Unit APIs**
- GET `/api/v1/unit/list` - List units
- POST `/api/v1/unit/create` - Create unit
- POST `/api/v1/unit/update` - Update unit
- POST `/api/v1/unit/delete` - Delete unit

**Custom Attribute APIs**
- GET `/api/v1/custom-attr/list` - List attributes by category
- POST `/api/v1/custom-attr/create` - Create attribute
- POST `/api/v1/custom-attr/update` - Update attribute
- POST `/api/v1/custom-attr/delete` - Delete attribute

**Quotation APIs (报价单)**
- GET `/api/v1/order/list` - List with search filters
- GET `/api/v1/order/detail` - Get quotation with items
- POST `/api/v1/order/create` - Create with auto order number
- POST `/api/v1/order/update` - Update quotation items
- POST `/api/v1/order/abandon` - Mark quotation as abandoned
- GET `/api/v1/order/export` - Export quotation details to Excel

**User APIs**
- POST `/api/v1/user/login` - User login (returns token)
- GET `/api/v1/user/list` - List users
- POST `/api/v1/user/create` - Create user
- POST `/api/v1/user/update` - Update user info
- POST `/api/v1/user/change-password` - Change password
- POST `/api/v1/user/toggle-status` - Enable/disable user

### Directory Structure

- **`api/`**: API definitions with request/response structs
  - Contains interface definitions (auto-generated, DO NOT EDIT)
  - `g.Meta` tags define routing, HTTP methods, OpenAPI metadata
  - Example: `api/product/v1/product.go` defines request/response types

- **`internal/controller/`**: Controller implementations
  - `*_new.go`: Auto-generated factory functions (DO NOT EDIT)
  - `*_v1.go`: Actual handler implementations (edit freely)
  - Controllers implement interfaces from `api/` package
  - Database operations use `g.DB()` for queries

- **`internal/cmd/`**: Application entry point and HTTP server setup
  - Registers routes, middleware, and controller bindings at `/api/v1/`
  - Uses `ghttp.MiddlewareHandlerResponse` for standardized JSON responses
  - CORS middleware enabled

- **`internal/util/pinyin/`**: Pinyin utility for Chinese character conversion
  - Used in product management for fuzzy search

- **`manifest/`**: Configuration and deployment files
  - `sql/schema.sql`: Database schema definition
  - `config/`: Application configuration (YAML)
  - `docker/`: Docker build files
  - `deploy/kustomize/`: Kubernetes deployment manifests

### Code Generation Pattern

GoFrame uses code generation extensively. Files marked with "DO NOT EDIT" are regenerated from:
- API definitions → Controllers (via `make ctrl`)
- Database schema → DAO/DO/Entity (via `make dao`)

When adding new endpoints:
1. Define request/response structs in `api/*/v*.go` with `g.Meta` tags
2. Run `make ctrl` to generate interface and factory code
3. Implement handler in `internal/controller/*/*.go`
4. Register route in `internal/cmd/cmd.go` (if new controller)

### Key Features Implementation

**Pinyin Search**
- Product names automatically generate pinyin initials via `internal/util/pinyin`
- Stored in `product.pinyin` field for fuzzy search
- Search query: `name LIKE ? OR pinyin LIKE ? OR code LIKE ?`

**Quotation Number Generation (报价单号生成)**
- Format: `CF` + `YYYYMMDD` + `0001` (4-digit sequence)
- Example: `CF202501031234`
- Auto-increment within same day using transaction lock

**Category Delete Validation**
- Checks if any products reference the category before deletion
- Returns error with count if products exist

**Custom Attributes**
- Dynamic fields defined per category
- Attribute types: text, textarea, radio, select, date, time, datetime, number
- Values stored in `product_custom_attr_value` linked to products

**Soft Deletes**
- All entities use `status` field (0=deleted, 1=active)
- Queries always filter by `status = 1`

### Module Name Discrepancy

**Important**: `go.mod` declares module as `good`, but code imports use `demo`. When adding new files or imports, use `demo` to match existing code patterns.

## Development Workflow

### Initial Setup
1. Import database schema: `mysql -uroot -p < manifest/sql/schema.sql`
2. Update database config in `manifest/config/config.yaml` and `hack/config.yaml`
3. Generate DAO files: `make dao` (optional, if using GoFrame ORM features)
4. Run the server: `go run main.go` or `make build && ./bin/main`

### Adding New Features
1. Define API contract in `api/` with proper `g.Meta` tags
2. Run `make ctrl` to generate controller interface (optional, or create manually)
3. Implement handler in `internal/controller/`
4. Register in `internal/cmd/cmd.go` if new controller
5. Test using Swagger UI at `http://localhost:8000/swagger`

### Database Changes
1. Modify `manifest/sql/schema.sql`
2. Apply changes to database manually or via migration
3. Run `make dao` to regenerate DAO/DO/Entity files (if using)

### Testing APIs
- Swagger documentation available at: `http://localhost:8000/swagger`
- OpenAPI spec at: `http://localhost:8000/api.json`
- Test user: `admin` (password needs to be hashed and inserted via SQL)

### Notes
- Password hashing uses MD5 (simplified, should use bcrypt in production)
- Authentication token is currently a GUID (should implement JWT in production)
- User ID is hardcoded in order operations (should extract from JWT token context)
