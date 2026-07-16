package repository

import (
	"context"
	"sync"
	"time"

	"github.com/JiroFg/prueba-products-api/internal/domain/entities"
	"github.com/jackc/pgx/v5"
)

type PostgresProductRepository struct {
	mu   sync.RWMutex
	conn *pgx.Conn
}

func NewPostgresProductRepository(conn *pgx.Conn) *PostgresProductRepository {
	return &PostgresProductRepository{
		conn: conn,
	}
}

func (r *PostgresProductRepository) GetProducts(ctx context.Context) ([]*entities.Product, error) {
	rows, err := r.conn.Query(ctx, "SELECT * FROM productos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var products []*entities.Product

	for rows.Next() {
		product := &entities.Product{}
		var createdAt time.Time
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Stock,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}
		product.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func (r *PostgresProductRepository) GetProduct(ctx context.Context, id string) (*entities.Product, error) {
	product := &entities.Product{}
	var createdAt time.Time
	err := r.conn.QueryRow(ctx, "SELECT * FROM productos WHERE id = $1", id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
		&createdAt,
	)
	if err != nil {
		return nil, err
	}
	product.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
	return product, nil
}

func (r *PostgresProductRepository) CreateProduct(ctx context.Context, product *entities.Product) error {
	return nil
}

func (r *PostgresProductRepository) UpdateProduct(ctx context.Context, id string, updateProduct *entities.UpdateProduct) error {
	return nil
}

func (r *PostgresProductRepository) DeleteProduct(ctx context.Context, id string) error {
	return nil
}
