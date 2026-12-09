package main

import (
	"testing"

	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
)

func TestCanView(t *testing.T) {
	tests := []struct {
		name  string
		user  authenticatedUser
		order order.Order
		want  bool
	}{
		{
			name:  "customer can view own order",
			user:  authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1"},
			want:  true,
		},
		{
			name:  "customer cannot view another customer's order",
			user:  authenticatedUser{ID: "customer-2", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1"},
			want:  false,
		},
		{
			name:  "courier can view assigned order",
			user:  authenticatedUser{ID: "courier-1", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-1"},
			want:  true,
		},
		{
			name:  "courier cannot view unassigned order",
			user:  authenticatedUser{ID: "courier-2", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-1"},
			want:  false,
		},
		{
			name:  "restaurant can view own order",
			user:  authenticatedUser{ID: "restaurant-1", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1"},
			want:  true,
		},
		{
			name:  "restaurant cannot view another restaurant's order",
			user:  authenticatedUser{ID: "restaurant-2", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canView(tt.user, tt.order)
			if got != tt.want {
				t.Errorf("canView() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanModify(t *testing.T) {
	tests := []struct {
		name  string
		user  authenticatedUser
		order order.Order
		want  bool
	}{
		{
			name:  "customer can modify own order",
			user:  authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1"},
			want:  true,
		},
		{
			name:  "customer cannot modify another customer's order",
			user:  authenticatedUser{ID: "customer-2", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1"},
			want:  false,
		},
		{
			name:  "assigned courier can modify order",
			user:  authenticatedUser{ID: "courier-1", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-1"},
			want:  true,
		},
		{
			name:  "unassigned courier cannot modify order",
			user:  authenticatedUser{ID: "courier-2", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-1"},
			want:  false,
		},
		{
			name:  "owning restaurant can modify order",
			user:  authenticatedUser{ID: "restaurant-1", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1"},
			want:  true,
		},
		{
			name:  "another restaurant cannot modify order",
			user:  authenticatedUser{ID: "restaurant-2", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1"},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canModify(tt.user, tt.order)
			if got != tt.want {
				t.Errorf("canModify() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanCancel(t *testing.T) {
	tests := []struct {
		name  string
		user  authenticatedUser
		order order.Order
		want  bool
	}{
		{
			name: "customer can cancel own placed order",
			user: authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{
				UserID: "customer-1",
				Status: order.StatusPlaced,
			},
			want: true,
		},
		{
			name: "customer cannot cancel another customer's order",
			user: authenticatedUser{ID: "customer-2", Role: user.RoleCustomer},
			order: order.Order{
				UserID: "customer-1",
				Status: order.StatusPlaced,
			},
			want: false,
		},
		{
			name: "customer cannot cancel an accepted order",
			user: authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{
				UserID: "customer-1",
				Status: order.StatusAccepted,
			},
			want: false,
		},
		{
			name: "courier cannot cancel customer order",
			user: authenticatedUser{ID: "courier-1", Role: user.RoleCourier},
			order: order.Order{
				UserID:    "customer-1",
				CourierID: "courier-1",
				Status:    order.StatusPlaced,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canCancel(tt.user, tt.order)
			if got != tt.want {
				t.Errorf("canCancel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanChangeStatus(t *testing.T) {
	tests := []struct {
		name  string
		user  authenticatedUser
		order order.Order
		next  order.Status
		want  bool
	}{
		{
			name:  "customer cancels own placed order",
			user:  authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1", Status: order.StatusPlaced},
			next:  order.StatusCancelled,
			want:  true,
		},
		{
			name:  "customer cannot accept own order",
			user:  authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-1", Status: order.StatusPlaced},
			next:  order.StatusAccepted,
			want:  false,
		},
		{
			name:  "customer cannot cancel another customer's order",
			user:  authenticatedUser{ID: "customer-1", Role: user.RoleCustomer},
			order: order.Order{UserID: "customer-2", Status: order.StatusPlaced},
			next:  order.StatusCancelled,
			want:  false,
		},
		{
			name:  "restaurant accepts own order",
			user:  authenticatedUser{ID: "restaurant-1", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1", Status: order.StatusPlaced},
			next:  order.StatusAccepted,
			want:  true,
		},
		{
			name:  "restaurant rejects own order",
			user:  authenticatedUser{ID: "restaurant-1", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-1", Status: order.StatusPlaced},
			next:  order.StatusRejected,
			want:  true,
		},
		{
			name:  "restaurant cannot accept another restaurant's order",
			user:  authenticatedUser{ID: "restaurant-1", Role: user.RoleRestaurant},
			order: order.Order{RestaurantID: "restaurant-2", Status: order.StatusPlaced},
			next:  order.StatusAccepted,
			want:  false,
		},
		{
			name:  "courier updates assigned order",
			user:  authenticatedUser{ID: "courier-1", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-1", Status: order.StatusCooking},
			next:  order.StatusOnTheWay,
			want:  true,
		},
		{
			name:  "courier cannot update another courier's order",
			user:  authenticatedUser{ID: "courier-1", Role: user.RoleCourier},
			order: order.Order{CourierID: "courier-2", Status: order.StatusCooking},
			next:  order.StatusOnTheWay,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canChangeStatus(tt.user, tt.order, tt.next)
			if got != tt.want {
				t.Fatalf("canChangeStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}
