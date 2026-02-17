package domain

import "context"

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id string) (*Product, error)
	GetBySKU(ctx context.Context, sku string) (*Product, error)
	GetAll(ctx context.Context, limit, offset int) ([]*Product, int64, error)
	GetByWarehouse(ctx context.Context, warehouseID string, limit, offset int) ([]*Product, int64, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id string) error
	UpdateQuantity(ctx context.Context, productID string, quantity int32) error
}

// StockMovementRepository defines the interface for stock movement data access
type StockMovementRepository interface {
	Create(ctx context.Context, movement *StockMovement) error
	GetByID(ctx context.Context, id string) (*StockMovement, error)
	GetByProductID(ctx context.Context, productID string, limit, offset int) ([]*StockMovement, int64, error)
	GetByWarehouseID(ctx context.Context, warehouseID string, limit, offset int) ([]*StockMovement, int64, error)
	GetAll(ctx context.Context, limit, offset int) ([]*StockMovement, int64, error)
}

// WarehouseRepository defines the interface for warehouse data access
type WarehouseRepository interface {
	Create(ctx context.Context, warehouse *Warehouse) error
	GetByID(ctx context.Context, id string) (*Warehouse, error)
	GetAll(ctx context.Context) ([]*Warehouse, error)
	Update(ctx context.Context, warehouse *Warehouse) error
	Delete(ctx context.Context, id string) error
}

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context, limit, offset int) ([]*User, int64, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}
