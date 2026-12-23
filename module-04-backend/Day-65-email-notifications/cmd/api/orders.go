package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/MinteTolosa/addis-eats-backend/internal/delivery"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/notify"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

type createOrderRequest struct {
	Area    string   `json:"area"`
	Phone   string   `json:"phone"`
	DishIDs []string `json:"dish_ids"`
}

func (in *createOrderRequest) Normalise() {
	phone := strings.NewReplacer(" ", "", "-", "").Replace(in.Phone)

	if strings.HasPrefix(phone, "+251") {
		phone = "0" + strings.TrimPrefix(phone, "+251")
	} else if strings.HasPrefix(phone, "251") {
		phone = "0" + strings.TrimPrefix(phone, "251")
	}

	in.Phone = phone
	in.Area = strings.TrimSpace(in.Area)
}

func (in createOrderRequest) Validate(v *validator.Validator) {
	v.Check(in.Phone != "", "phone", "must be provided")

	v.Check(
		validator.Matches(in.Phone, validator.PhoneRx),
		"phone",
		"must be a valid TeleBirr number",
	)

	v.Check(in.Area != "", "area", "must be provided")

	v.Check(
		validator.In(in.Area, delivery.ServedAreas...),
		"area",
		"must be a served delivery area",
	)

	v.Check(len(in.DishIDs) > 0, "dish_ids", "must not be empty")

	v.Check(
		len(in.DishIDs) <= 50,
		"dish_ids",
		"must not contain more than 50 items",
	)

	v.Check(
		validator.Unique(in.DishIDs),
		"dish_ids",
		"must not contain duplicates",
	)
}

type updateOrderRequest struct {
	Status *string `json:"status"`
}

// @Summary List orders
// @Description Returns orders belonging to the authenticated user.
// @Tags orders
// @Produce json
// @Success 200 {object} OrderListResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /v1/orders [get]
// @Security BearerAuth
func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	u := currentUser(r)

	filter := order.Filter{}

	switch u.Role {
	case user.RoleCustomer:
		filter.UserID = u.ID
	case user.RoleCourier:
		filter.CourierID = u.ID
	case user.RoleRestaurant:
		filter.RestaurantID = u.ID
	default:
		app.forbidden(w)
		return
	}

	orders, total, err := app.orders.List(filter)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, http.StatusOK, envelope{
		"data":  orders,
		"total": total,
	})
}

// @Summary Get an order
// @Description Returns order details using its ID.
// @Tags orders
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Success 200 {object} OrderResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders/{id} [get]
func (app *application) showOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "the requested resource was not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	u := currentUser(r)

	if !canView(u, o) {
		app.notFound(w, "the requested resource was not found")
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": o})
}

// / @Summary Create an order
// @Description Creates a food delivery order. The phone number is normalized before validation.
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createOrderRequest true "Order details"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 422 {object} ValidationErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders [post]
func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in createOrderRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	in.Normalise()

	v := validator.New()
	in.Validate(v)

	if !v.Valid() {
		app.handleError(w, r, &validator.Error{
			Fields: v.Errors,
		})
		return
	}

	items := make([]menu.Dish, 0, len(in.DishIDs))
	unknownDishIDs := make([]string, 0)
	restaurantID := ""

	for _, id := range in.DishIDs {
		d, err := app.dishes.ByID(id)

		if err != nil {
			if err == menu.ErrNotFound {
				unknownDishIDs = append(unknownDishIDs, id)
				continue
			}

			app.handleError(w, r, err)
			return
		}

		if d.RestaurantID == "" {
			app.serverError(w, r, errors.New("dish has no restaurant owner"))
			return
		}

		if restaurantID == "" {
			restaurantID = d.RestaurantID
		} else if restaurantID != d.RestaurantID {
			app.badRequest(w, "an order cannot contain dishes from different restaurants")
			return
		}

		items = append(items, d)
	}

	if len(unknownDishIDs) > 0 {
		app.handleError(w, r, &validator.Error{
			Fields: map[string]string{
				"dish_ids": "contains unknown dish IDs: " +
					strings.Join(unknownDishIDs, ", "),
			},
		})
		return
	}

	o := order.New(in.Area, in.Phone, items)
	o.UserID = currentUser(r).ID
	o.RestaurantID = restaurantID

	if _, err := o.TotalSantim(); err != nil {
		app.handleError(w, r, &validator.Error{
			Fields: map[string]string{
				"total": "the order total is invalid",
			},
		})
		return
	}

	if err := app.orders.Create(&o); err != nil {
		app.handleError(w, r, err)
		return
	}

	if app.notifier != nil {
		app.sendNotificationInBackground(notify.Notification{
			To: notify.Recipient{
				UserID: o.UserID,
				Phone:  user.Phone(in.Phone),
			},
			Template: "order.confirmed",
			Data: map[string]any{
				"order_id": o.ID,
				"area":     o.Area,
			},
		})

		// Look up the restaurant independently.
		restaurant, err := app.users.ByID(o.RestaurantID)
		if err != nil {
			app.logger.Error(
				"could not find restaurant notification recipient",
				"restaurant_id", o.RestaurantID,
				"order_id", o.ID,
				"error", err,
			)
		} else {
			// Notify the restaurant separately.
			app.sendNotificationInBackground(notify.Notification{
				To: notify.Recipient{
					UserID: restaurant.ID,
					Phone:  restaurant.Phone,
				},
				Template: "restaurant.new_order",
				Data: map[string]any{
					"order_id":     o.ID,
					"area":         o.Area,
					"total_santim": o.Total,
				},
			})
		}
	}
	w.Header().Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": o})
}

// @Summary Update order status
// @Description Changes an order to a valid status, provided the transition is allowed.
// @Tags orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID"
// @Param request body updateOrderRequest true "New order status"
// @Success 200 {object} OrderResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 422 {object} ValidationErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /v1/orders/{id} [patch]
func (app *application) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "the requested resource was not found")
		return
	}

	o, err := app.orders.ByID(id)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	u := currentUser(r)

	if !canModify(u, o) {
		app.notFound(w, "the requested resource was not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in updateOrderRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if in.Status == nil {
		app.handleError(w, r, &validator.Error{
			Fields: map[string]string{
				"status": "must be provided",
			},
		})
		return
	}

	newStatus, err := order.ParseStatus(*in.Status)
	if err != nil {
		app.handleError(w, r, &validator.Error{
			Fields: map[string]string{
				"status": "must be a valid order status",
			},
		})
		return
	}
	if !canChangeStatus(u, o, newStatus) {
		app.forbidden(w)
		return
	}

	updatedOrder, err := app.orders.UpdateStatus(id, newStatus)
	if err != nil {
		app.handleError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, envelope{"data": updatedOrder})
}
