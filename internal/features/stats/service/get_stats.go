package stats_service

import (
	"context"
	"fmt"
	"time"

	"github.com/Martaller1999/martaller-todo/internal/core/domain"
	core_errors "github.com/Martaller1999/martaller-todo/internal/core/errors"
)

func (s *StatsService) GetStats(
	ctx context.Context,
	userID *int,
	from *time.Time,
	to *time.Time,
) (domain.Stats, error) {
	if from != nil && to != nil {
		if to.Before(*from) || to.Equal(*from) {
			return domain.Stats{}, fmt.Errorf(
				"`to` must be after `from`: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	tasks, err := s.statsRepository.GetTasks(ctx, userID, from, to)
	if err != nil {
		return domain.Stats{}, fmt.Errorf("get tasks from repository: %w", err)
	}

	stats := calcStats(tasks)

	return stats, nil
}

func calcStats(tasks []domain.Task) domain.Stats {
	if len(tasks) == 0 {
		return domain.NewStats(0, 0, nil, nil)
	}
	tasksCreated := len(tasks)

	tasksCompleted := 0
	var totalAccomplishmentDuration time.Duration
	for _, task := range tasks {
		if task.Completed {
			tasksCompleted++
		}
		accomplishmentDuration := task.AccomplishmentDuration()
		if accomplishmentDuration != nil {
			totalAccomplishmentDuration += *accomplishmentDuration
		}
	}
	tasksCompletedRate := float64(tasksCompleted) / float64(tasksCreated) * 100

	var tasksAverageAccomplishmentTime *time.Duration
	if tasksCompleted > 0 && totalAccomplishmentDuration != 0 {
		avg := totalAccomplishmentDuration / time.Duration(tasksCompleted)

		tasksAverageAccomplishmentTime = &avg
	}

	return domain.NewStats(
		tasksCreated,
		tasksCompleted,
		&tasksCompletedRate,
		tasksAverageAccomplishmentTime,
	)
}
