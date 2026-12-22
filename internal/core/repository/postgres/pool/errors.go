package core_postgres_pool

import "errors"

var (
	ErrNoRows             = errors.New("no rows")
	ErrViolatesForeignKey = errors.New("нарушение связи внешнего ключа")
	ErrUnknown            = errors.New("Неизвестная ошибка")
)
