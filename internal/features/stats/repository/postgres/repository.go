package stats_postgres_repository

import core_postgres_pool "github.com/Martaller1999/martaller-todo/internal/core/repository/postgres/pool"

type StatsRepository struct {
	pool core_postgres_pool.Pool
}

func NewStatsRepository(
	pool core_postgres_pool.Pool,
) *StatsRepository {
	return &StatsRepository{
		pool: pool,
	}
}
