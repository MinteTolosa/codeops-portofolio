package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/time/rate"

	"github.com/MinteTolosa/addis-eats-backend/internal/auth"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/notify"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	"github.com/MinteTolosa/addis-eats-backend/internal/validator"
)

type recordingNotifier struct {
	notifications []notify.Notification
}

func (n *recordingNotifier) Send(
	_ context.Context,
	notification notify.Notification,
) error {
	n.notifications = append(n.notifications, notification)
	return nil
}
func TestPhoneNormalisationAndValidation(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      string
		wantValid bool
	}{
		{"local number", "0911223344", "0911223344", true},
		{"international plus format", "+251911223344", "0911223344", true},
		{"international format", "251911223344", "0911223344", true},
		{"number with spaces", "0911 22 33 44", "0911223344", true},
		{"missing leading zero", "911223344", "911223344", false},
		{"too many digits", "09112233445", "09112233445", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := createOrderRequest{
				Area:    "Bole",
				Phone:   tt.input,
				DishIDs: []string{"dish-1"},
			}
			req.Normalise()
			if req.Phone != tt.want {
				t.Errorf("Normalise() = %q, want %q", req.Phone, tt.want)
			}

			v := validator.New()
			req.Validate(v)
			if v.Valid() != tt.wantValid {
				t.Errorf("validation result = %v, want %v; errors: %v", v.Valid(), tt.wantValid, v.Errors)
			}
		})
	}
}

func TestOrderNotFoundResponseMatchesForbiddenObjectResponse(t *testing.T) {
	app := &application{}

	missingOrder := httptest.NewRecorder()
	app.handleError(
		missingOrder,
		httptest.NewRequest(http.MethodGet, "/v1/orders/missing", nil),
		order.ErrNotFound,
	)

	forbiddenObject := httptest.NewRecorder()
	app.notFound(
		forbiddenObject,
		"the requested resource was not found",
	)

	if missingOrder.Code != forbiddenObject.Code {
		t.Errorf("status codes differ: missing=%d forbidden=%d", missingOrder.Code, forbiddenObject.Code)
	}
	if missingOrder.Body.String() != forbiddenObject.Body.String() {
		t.Errorf("response bodies differ:\nmissing: %s\nforbidden: %s", missingOrder.Body.String(), forbiddenObject.Body.String())
	}
}

type orderHTTPFixture struct {
	handler http.Handler
	tokens  map[string]string
	store   *order.MemoryStore
	dishes  *menu.MemoryStore
	app     *application
}

type failingNotifier struct {
	called bool
}

func (f *failingNotifier) Send(
	_ context.Context,
	_ notify.Notification,
) error {
	f.called = true
	return errors.New("notification service unavailable")
}

func newOrderHTTPFixture(t *testing.T) *orderHTTPFixture {
	t.Helper()

	secret := []byte("test-secret-for-authorization-tests")
	users := []user.User{
		{ID: "customer-a", Role: user.RoleCustomer},
		{ID: "customer-b", Role: user.RoleCustomer},
		{ID: "courier-a", Role: user.RoleCourier},
		{ID: "courier-b", Role: user.RoleCourier},
		{ID: "restaurant-a", Role: user.RoleRestaurant},
		{ID: "restaurant-b", Role: user.RoleRestaurant},
	}

	userStore := user.NewStore(users)
	authService, err := auth.NewService(userStore, secret)
	if err != nil {
		t.Fatal(err)
	}

	orderStore := order.NewMemoryStore()
	orders := []order.Order{
		{
			ID:           "order-customer-a",
			UserID:       "customer-a",
			CourierID:    "courier-a",
			RestaurantID: "restaurant-a",
			Status:       order.StatusPlaced,
		},
		{
			ID:           "order-customer-b",
			UserID:       "customer-b",
			CourierID:    "courier-b",
			RestaurantID: "restaurant-b",
			Status:       order.StatusPlaced,
		},
		{
			ID:           "order-customer-a-second",
			UserID:       "customer-a",
			CourierID:    "courier-b",
			RestaurantID: "restaurant-b",
			Status:       order.StatusCooking,
		},
		{
			ID:           "order-customer-b-second",
			UserID:       "customer-b",
			CourierID:    "courier-a",
			RestaurantID: "restaurant-a",
			Status:       order.StatusCooking,
		},
		{
			ID:           "order-customer-a-pending",
			UserID:       "customer-a",
			CourierID:    "courier-a",
			RestaurantID: "restaurant-a",
			Status:       order.StatusPlaced,
		},
		{
			ID:           "order-courier-a-cooking",
			UserID:       "customer-b",
			CourierID:    "courier-a",
			RestaurantID: "restaurant-b",
			Status:       order.StatusCooking,
		},
		{
			ID:           "order-restaurant-a-placed",
			UserID:       "customer-b",
			CourierID:    "courier-b",
			RestaurantID: "restaurant-a",
			Status:       order.StatusPlaced,
		},
	}

	for i := range orders {
		if err := orderStore.Create(&orders[i]); err != nil {
			t.Fatal(err)
		}
	}

	tokens := make(map[string]string)
	for _, u := range users {
		token, err := auth.NewAccessToken(u.ID, u.Role, secret)
		if err != nil {
			t.Fatal(err)
		}
		tokens[u.ID] = token
	}

	dishStore := menu.NewMemoryStore()

	app := &application{
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		config: config{
			origins: []string{"http://localhost:3000"},
		},
		dishes:        dishStore,
		orders:        orderStore,
		authService:   authService,
		users:         userStore,
		globalLimiter: rate.NewLimiter(rate.Inf, 1000),
		outbox:        notify.NewOutbox(),
	}

	return &orderHTTPFixture{
		handler: app.routes(),
		tokens:  tokens,
		store:   orderStore,
		dishes:  dishStore,
		app:     app,
	}
}

func (f *orderHTTPFixture) request(
	method string,
	path string,
	token string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	f.handler.ServeHTTP(recorder, req)
	return recorder
}

func TestCreateOrderNotificationFailureDoesNotFailOrder(t *testing.T) {
	f := newOrderHTTPFixture(t)

	err := f.dishes.Create(menu.Dish{
		ID:           "restaurant-a-dish",
		Name:         "Special Tibs",
		PriceSantim:  45000,
		RestaurantID: "restaurant-a",
	})
	if err != nil {
		t.Fatal(err)
	}

	notifier := &failingNotifier{}
	f.app.notifier = notifier

	body := `{
        "area": "Bole",
        "phone": "0911223344",
        "dish_ids": ["restaurant-a-dish"]
    }`

	got := f.request(
		http.MethodPost,
		"/v1/orders",
		f.tokens["customer-a"],
		body,
	)

	if got.Code != http.StatusCreated {
		t.Fatalf(
			"status = %d, want %d; body: %s",
			got.Code,
			http.StatusCreated,
			got.Body.String(),
		)
	}

	f.app.waitForNotifications()

	if !notifier.called {
		t.Fatal("expected notifier to be called")
	}

	list := f.request(
		http.MethodGet,
		"/v1/orders?user_id=customer-a",
		f.tokens["customer-a"],
		"",
	)

	if list.Code != http.StatusOK {
		t.Fatalf(
			"list status = %d, want %d; body: %s",
			list.Code,
			http.StatusOK,
			list.Body.String(),
		)
	}

	var response struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Total int `json:"total"`
	}

	if err := json.Unmarshal(list.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}

	if response.Total != 4 {
		t.Errorf(
			"customer order count = %d, want 4",
			response.Total,
		)
	}
}

func TestOrderRoutes_AuthenticationAndRoles(t *testing.T) {
	f := newOrderHTTPFixture(t)

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		wantStatus int
	}{
		{
			name:       "missing token",
			method:     http.MethodGet,
			path:       "/v1/orders",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "courier cannot create order",
			method:     http.MethodPost,
			path:       "/v1/orders",
			token:      f.tokens["courier-a"],
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "restaurant cannot create order",
			method:     http.MethodPost,
			path:       "/v1/orders",
			token:      f.tokens["restaurant-a"],
			wantStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.request(
				tt.method,
				tt.path,
				tt.token,
				"",
			)
			if got.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", got.Code, tt.wantStatus, got.Body.String())
			}
		})
	}
}

func TestListOrders_HTTPAuthorizationScope(t *testing.T) {
	f := newOrderHTTPFixture(t)

	tests := []struct {
		name     string
		userID   string
		expected map[string]bool
	}{
		{
			name:   "customer sees own orders",
			userID: "customer-a",
			expected: map[string]bool{
				"order-customer-a":         true,
				"order-customer-a-second":  true,
				"order-customer-a-pending": true,
			},
		},
		{
			name:   "courier sees assigned orders",
			userID: "courier-a",
			expected: map[string]bool{
				"order-customer-a":         true,
				"order-customer-b-second":  true,
				"order-customer-a-pending": true,
				"order-courier-a-cooking":  true,
			},
		},
		{
			name:   "restaurant sees own orders",
			userID: "restaurant-a",
			expected: map[string]bool{
				"order-customer-a":          true,
				"order-customer-b-second":   true,
				"order-customer-a-pending":  true,
				"order-restaurant-a-placed": true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.request(
				http.MethodGet,
				"/v1/orders?user_id=customer-b&courier_id=courier-b&restaurant_id=restaurant-b",
				f.tokens[tt.userID],
				"",
			)
			if got.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body: %s", got.Code, got.Body.String())
			}

			var response struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
				Total int `json:"total"`
			}
			if err := json.Unmarshal(got.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}

			if response.Total != len(tt.expected) {
				t.Errorf("total = %d, want %d", response.Total, len(tt.expected))
			}
			if len(response.Data) != len(tt.expected) {
				t.Errorf("returned %d orders, want %d", len(response.Data), len(tt.expected))
			}
			for _, o := range response.Data {
				if !tt.expected[o.ID] {
					t.Errorf("unexpected order returned: %s", o.ID)
				}
			}
		})
	}
}

func TestUpdateOrder_HTTPAuthorization(t *testing.T) {
	tests := []struct {
		name       string
		userID     string
		orderID    string
		newStatus  string
		wantStatus int
	}{
		{
			"customer cancels own pending order",
			"customer-a",
			"order-customer-a-pending",
			"cancelled",
			http.StatusOK,
		},
		{
			"courier updates assigned cooking order",
			"courier-a",
			"order-courier-a-cooking",
			"on_the_way",
			http.StatusOK,
		},
		{
			"restaurant accepts own order",
			"restaurant-a",
			"order-restaurant-a-placed",
			"accepted",
			http.StatusOK,
		},
		{
			"customer cannot update another customer's order",
			"customer-a",
			"order-customer-b",
			"cancelled",
			http.StatusNotFound,
		},
		{
			"courier cannot update another courier's order",
			"courier-a",
			"order-customer-b",
			"on_the_way",
			http.StatusNotFound,
		},
		{
			"restaurant cannot update another restaurant's order",
			"restaurant-a",
			"order-customer-b",
			"accepted",
			http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrderHTTPFixture(t)
			body := `{"status":"` + tt.newStatus + `"}`
			got := f.request(
				http.MethodPatch,
				"/v1/orders/"+tt.orderID,
				f.tokens[tt.userID],
				body,
			)
			if got.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", got.Code, tt.wantStatus, got.Body.String())
			}
		})
	}
}

func TestCreateOrderNotifiesCustomerAndRestaurant(t *testing.T) {
	f := newOrderHTTPFixture(t)

	err := f.dishes.Create(menu.Dish{
		ID:           "restaurant-a-dish",
		Name:         "Special Tibs",
		PriceSantim:  45000,
		RestaurantID: "restaurant-a",
	})
	if err != nil {
		t.Fatal(err)
	}

	notifier := &recordingNotifier{}
	f.app.notifier = notifier

	body := `{
        "area": "Bole",
        "phone": "0911223344",
        "dish_ids": ["restaurant-a-dish"]
    }`

	got := f.request(
		http.MethodPost,
		"/v1/orders",
		f.tokens["customer-a"],
		body,
	)

	if got.Code != http.StatusCreated {
		t.Fatalf(
			"status = %d, want %d; body: %s",
			got.Code,
			http.StatusCreated,
			got.Body.String(),
		)
	}

	f.app.waitForNotifications()

	if len(notifier.notifications) != 2 {
		t.Fatalf(
			"notifications = %d, want 2",
			len(notifier.notifications),
		)
	}

	notifications := make(map[string]notify.Notification)

	for _, n := range notifier.notifications {
		notifications[n.Template] = n
	}

	customer, ok := notifications["order.confirmed"]
	if !ok {
		t.Fatal("customer confirmation notification was not sent")
	}

	restaurant, ok := notifications["restaurant.new_order"]
	if !ok {
		t.Fatal("restaurant notification was not sent")
	}

	if customer.To.UserID != "customer-a" {
		t.Errorf("customer recipient = %q, want customer-a", customer.To.UserID)
	}

	if restaurant.To.UserID != "restaurant-a" {
		t.Errorf("restaurant recipient = %q, want restaurant-a", restaurant.To.UserID)
	}

	if restaurant.Data["area"] != "Bole" {
		t.Errorf("restaurant area = %v, want Bole", restaurant.Data["area"])
	}

	if restaurant.Data["total_santim"] != 47250 {
		{
			t.Errorf(
				"restaurant total = %v, want 47250",
				restaurant.Data["total_santim"],
			)
		}
	}
}
