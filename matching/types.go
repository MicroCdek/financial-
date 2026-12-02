package matching

import (
	"errors"
)

var (
	ErrSymbo           = errors.New("Сделка не может быть совершена в связи несовпадением валют")
	ErrInactiveOrder   = errors.New("Заказы уже завершены")
	ErrPriceNotCrossed = errors.New("Сделка не может быть совершена из-за несовпадения цен")
	ErrNothingToFill   = errors.New("Remaining слишком мал для исполнения")
)
