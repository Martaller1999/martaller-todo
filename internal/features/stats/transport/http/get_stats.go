package stats_transport_http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Martaller1999/martaller-todo/internal/core/domain"
	core_logger "github.com/Martaller1999/martaller-todo/internal/core/logger"
	core_http_request "github.com/Martaller1999/martaller-todo/internal/core/transport/http/request"
	core_http_response "github.com/Martaller1999/martaller-todo/internal/core/transport/http/response"
)

type GetStatsResponse struct {
	TasksCreated                   int      `json:"tasks_created" example:"666"`
	TasksCompleted                 int      `json:"tasks_completed" example:"67"`
	TasksCompletedRate             *float64 `json:"tasks_completed_rate" example:"20"`
	TasksAverageAccomplishmentTime *string  `json:"tasks_average_accomplishment_time" example:"2m28s"`
}

// GetStats godoc
// @Summary Получение статистики
// @Description Получение статистики по задачам с опц-ой фильтрацией по user_id и/или дате
// @Tags stats
// @Produce json
// @Param user_id query int false "Фильтрация статистики по определённому юзеру"
// @Param from query string false "Первый день фильтра даты (включительно), формат: YYYY-MM-DD"
// @Param to query string false "Последний день фильтра даты (не включительно), формат: YYYY-MM-DD"
// @Success 200 {object} GetStatsResponse "Успешное получение статистики"
// @Failure 400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure 500 {object} core_http_response.ErrorResponse "Internal server error"
// @Router /stats [get]
func (h *StatsHTTPHandler) GetStats(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, from, to, err := getUserIDFromToQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID/from/to query params",
		)
		return
	}
	stats, err := h.statsService.GetStats(ctx, userID, from, to)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"ошибка при получении статистики",
		)
		return
	}

	response := toDTOFromDomain(stats)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func toDTOFromDomain(stats domain.Stats) GetStatsResponse {
	var avgTime *string
	if stats.TasksAverageAccomplishmentTime != nil {
		duration := stats.TasksAverageAccomplishmentTime.String()
		avgTime = &duration
	}

	return GetStatsResponse{
		TasksCreated:                   stats.TasksCreated,
		TasksCompleted:                 stats.TasksCompleted,
		TasksCompletedRate:             stats.TasksCompletedRate,
		TasksAverageAccomplishmentTime: avgTime,
	}
}

/*type queryParams struct {
	userID *int
	from   *time.Time
	to     *time.Time
	func getUserIDFromToQueryParams(r *http.Request) (queryParams, error) {
}*/

func getUserIDFromToQueryParams(r *http.Request) (*int, *time.Time, *time.Time, error) {
	const (
		userIDQueryParamKey = "user_id"
		fromQueryParamKey   = "from"
		toQueryParamKey     = "to"
	)

	userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	}

	from, err := core_http_request.GetDateQueryParam(r, fromQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'from' query param: %w", err)
	}

	to, err := core_http_request.GetDateQueryParam(r, toQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'to' query param: %w", err)
	}

	return userID, from, to, nil
}
