package domain

import "time"

type Stats struct {
	TasksCreated                   int
	TasksCompleted                 int
	TasksCompletedRate             *float64
	TasksAverageAccomplishmentTime *time.Duration
}

func NewStats(
	tasksCreated int,
	tasksCompleted int,
	tasksCompletedRate *float64,
	tasksAverageAccomplishmentTime *time.Duration,
) Stats {
	return Stats{
		TasksCreated:                   tasksCreated,
		TasksCompleted:                 tasksCompleted,
		TasksCompletedRate:             tasksCompletedRate,
		TasksAverageAccomplishmentTime: tasksAverageAccomplishmentTime,
	}
}
