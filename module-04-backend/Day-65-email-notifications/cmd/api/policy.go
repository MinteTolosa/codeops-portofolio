package main

import (
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

func canView(u authenticatedUser, o order.Order) bool {
	switch u.Role {
	case user.RoleCustomer:
		return o.UserID == u.ID

	case user.RoleCourier:
		return o.CourierID != "" && o.CourierID == u.ID

	case user.RoleRestaurant:
		return o.RestaurantID != "" && o.RestaurantID == u.ID

	default:
		return false
	}
}

func canModify(u authenticatedUser, o order.Order) bool {
	switch u.Role {
	case user.RoleCustomer:
		return o.UserID == u.ID

	case user.RoleCourier:
		return o.CourierID != "" && o.CourierID == u.ID

	case user.RoleRestaurant:
		return o.RestaurantID != "" && o.RestaurantID == u.ID

	default:
		return false
	}
}

func canCancel(u authenticatedUser, o order.Order) bool {
	return u.Role == user.RoleCustomer &&
		o.UserID == u.ID &&
		o.Status == order.StatusPlaced
}

func canChangeStatus(
	u authenticatedUser,
	o order.Order,
	next order.Status,
) bool {
	switch u.Role {
	case user.RoleCustomer:
		return next == order.StatusCancelled && canCancel(u, o)

	case user.RoleRestaurant:
		if o.RestaurantID != u.ID {
			return false
		}

		return (o.Status == order.StatusPlaced &&
			(next == order.StatusAccepted || next == order.StatusRejected)) ||
			(o.Status == order.StatusAccepted &&
				next == order.StatusCooking)

	case user.RoleCourier:
		if o.CourierID != u.ID {
			return false
		}

		return (o.Status == order.StatusCooking &&
			next == order.StatusOnTheWay) ||
			(o.Status == order.StatusOnTheWay &&
				next == order.StatusDelivered)

	default:
		return false
	}
}
