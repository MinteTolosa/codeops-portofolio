package order

import "testing"

func TestMemoryStore_ListFiltersByCustomer(t *testing.T) {
	store := NewMemoryStore()

	orders := []Order{
		{ID: "order-1", UserID: "customer-1"},
		{ID: "order-2", UserID: "customer-2"},
		{ID: "order-3", UserID: "customer-1"},
	}

	for i := range orders {
		if err := store.Create(&orders[i]); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}

	got, total, err := store.List(Filter{
		UserID: "customer-1",
	})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}

	if len(got) != 2 {
		t.Fatalf("got %d orders, want 2", len(got))
	}

	for _, o := range got {
		if o.UserID != "customer-1" {
			t.Errorf("returned order belonging to %q", o.UserID)
		}
	}
}

func TestMemoryStore_UpdateStatus(t *testing.T) {
	tests := []struct {
		name    string
		from    Status
		to      Status
		wantErr bool
	}{
		{"placed to accepted", StatusPlaced, StatusAccepted, false},
		{"placed to cancelled", StatusPlaced, StatusCancelled, false},
		{"placed to rejected", StatusPlaced, StatusRejected, false},
		{"accepted to cooking", StatusAccepted, StatusCooking, false},
		{"cooking to on the way", StatusCooking, StatusOnTheWay, false},
		{"on the way to delivered", StatusOnTheWay, StatusDelivered, false},
		{"delivered cannot change", StatusDelivered, StatusCancelled, true},
		{"cancelled cannot change", StatusCancelled, StatusAccepted, true},
		{"cannot skip a status", StatusPlaced, StatusDelivered, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMemoryStore()
			o := Order{
				ID:     "test-order",
				Status: tt.from,
			}

			if err := store.Create(&o); err != nil {
				t.Fatal(err)
			}

			_, err := store.UpdateStatus(o.ID, tt.to)

			if tt.wantErr && err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
