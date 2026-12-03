package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "Doro Wat", PriceSantim: 65000, IsFasting: false},
			{ID: "d2", Name: "Shiro", PriceSantim: 25000, IsFasting: true},
			{ID: "d3", Name: "Kitfo", PriceSantim: 55000, IsFasting: false},
			{ID: "d4", Name: "Misir Wat", PriceSantim: 22000, IsFasting: true},
			{ID: "d5", Name: "Tibs", PriceSantim: 48000, IsFasting: false},
			{ID: "d6", Name: "Gomen", PriceSantim: 18000, IsFasting: true},
			{ID: "d7", Name: "Firfir", PriceSantim: 30000, IsFasting: false},
			{ID: "d8", Name: "Fasolia", PriceSantim: 20000, IsFasting: true},
		},
	}
}

func (m *MemoryStore) All() ([]Dish, error) {
	return m.dishes, nil
}

func (m *MemoryStore) ByID(id string) (Dish, error) {
	for _, dish := range m.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}
	return Dish{}, ErrNotFound

}
