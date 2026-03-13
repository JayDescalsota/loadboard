package repo

import (
	"context"
	"load-service/internal/db"

	"github.com/google/uuid"
)

type LoadRepository interface {
	CreateLoad(ctx context.Context, params db.CreateLoadParams) (db.Load, error)
	GetLoad(ctx context.Context, id uuid.UUID) (db.Load, error)
	GetLoads(ctx context.Context) ([]db.Load, error)
}

type loadRepository struct {
	queries *db.Queries
}

func NewLoadRepository(queries *db.Queries) LoadRepository {
	return &loadRepository{queries: queries}
}

func (r *loadRepository) CreateLoad(ctx context.Context, params db.CreateLoadParams) (db.Load, error) {
	return r.queries.CreateLoad(ctx, params)
}

func (r *loadRepository) GetLoad(ctx context.Context, id uuid.UUID) (db.Load, error) {
	return r.queries.GetLoad(ctx, id)
}

// func (r *loadRepository) GetLoads(ctx context.Context) ([]db.Load, error) {
// 	return r.queries.GetLoads(ctx)
// }

func (r *loadRepository) GetLoads(ctx context.Context) ([]db.Load, error) {
	return r.queries.GetLoads(ctx)
}
