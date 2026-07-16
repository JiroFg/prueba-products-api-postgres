package repository

import (
	"context"
	"sync"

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
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.Stock,
			&product.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func (r *PostgresProductRepository) GetProduct(ctx context.Context, id string) (*entities.Product, error) {
	return nil, nil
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
