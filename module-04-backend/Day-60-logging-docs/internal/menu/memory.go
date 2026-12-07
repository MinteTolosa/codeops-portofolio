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
			{ID: "d9", Name: "Doro Wat", PriceSantim: 65000, IsFasting: false},
			{ID: "d10", Name: "Shiro", PriceSantim: 25000, IsFasting: true},
			{ID: "d11", Name: "Kitfo", PriceSantim: 55000, IsFasting: false},
			{ID: "d12", Name: "Misir Wat", PriceSantim: 22000, IsFasting: true},
			{ID: "d13", Name: "Tibs", PriceSantim: 48000, IsFasting: false},
			{ID: "d14", Name: "Gomen", PriceSantim: 18000, IsFasting: true},
			{ID: "d15", Name: "Firfir", PriceSantim: 30000, IsFasting: false},
			{ID: "d16", Name: "Fasolia", PriceSantim: 20000, IsFasting: true},
			{ID: "d17", Name: "Doro Wat", PriceSantim: 65000, IsFasting: false},
			{ID: "d18", Name: "Shiro", PriceSantim: 25000, IsFasting: true},
			{ID: "d19", Name: "Kitfo", PriceSantim: 55000, IsFasting: false},
			{ID: "d20", Name: "Misir Wat", PriceSantim: 22000, IsFasting: true},
			{ID: "d21", Name: "Tibs", PriceSantim: 48000, IsFasting: false},
			{ID: "d22", Name: "Gomen", PriceSantim: 18000, IsFasting: true},
			{ID: "d23", Name: "Firfir", PriceSantim: 30000, IsFasting: false},
			{ID: "d24", Name: "Fasolia", PriceSantim: 20000, IsFasting: true},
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

func (m *MemoryStore) Page(query Query, page, limit int) ([]Dish, int, error) {
	dishes, err := FilterAndSort(m.dishes, query)
	if err != nil {
		return nil, 0, err
	}

	pageDishes, total := paginate(dishes, page, limit)

	return pageDishes, total, nil
}

var _ DishReader = (*MemoryStore)(nil)
