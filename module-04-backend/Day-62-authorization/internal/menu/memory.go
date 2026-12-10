package menu

type MemoryStore struct {
	dishes []Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "Doro Wat", PriceSantim: 65000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d2", Name: "Shiro", PriceSantim: 25000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d3", Name: "Kitfo", PriceSantim: 55000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d4", Name: "Misir Wat", PriceSantim: 22000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d5", Name: "Tibs", PriceSantim: 48000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d6", Name: "Gomen", PriceSantim: 18000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d7", Name: "Firfir", PriceSantim: 30000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d8", Name: "Fasolia", PriceSantim: 20000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d9", Name: "Doro Wat", PriceSantim: 65000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d10", Name: "Shiro", PriceSantim: 25000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d11", Name: "Kitfo", PriceSantim: 55000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d12", Name: "Misir Wat", PriceSantim: 22000, IsFasting: true, RestaurantID: "u-Minte"},
			{ID: "d13", Name: "Tibs", PriceSantim: 48000, IsFasting: false, RestaurantID: "u-Minte"},
			{ID: "d14", Name: "Gomen", PriceSantim: 18000, IsFasting: true, RestaurantID: "u-Minte"},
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

func (m *MemoryStore) Create(dish Dish) error {
	for _, existing := range m.dishes {
		if existing.ID == dish.ID {
			return ErrAlreadyExists
		}
	}

	m.dishes = append(m.dishes, dish)
	return nil
}

func (m *MemoryStore) Update(dish Dish) error {
	for i, existing := range m.dishes {
		if existing.ID == dish.ID {
			m.dishes[i] = dish
			return nil
		}
	}

	return ErrNotFound
}

var _ DishStore = (*MemoryStore)(nil)
