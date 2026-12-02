package modifiers

import (
	"enump/enum"
)

// ModifierForOrderBuy возвращает модификатор для обновления ордера на покупку.
func Mutate(Quantity float64) func(orderSell, orderBuy *enum.Order) error {
	return func(orderSell, orderBuy *enum.Order) error {
		// Обновляем исполненное количество.
		orderSell.Filled += Quantity

		// Обновляем статус ордера.
		if orderSell.Filled >= orderSell.Quantity {
			orderSell.Status = enum.OrderStatusFilled
		} else {
			orderSell.Status = enum.OrderStatusPartiallyFilled
		}
		orderBuy.Filled += Quantity
		if orderBuy.Filled >= orderBuy.Quantity {
			orderBuy.Status = enum.OrderStatusFilled
		} else {
			orderBuy.Status = enum.OrderStatusPartiallyFilled
		}

		// Возвращаем обновлённый ордер.
		return nil
	}
}
