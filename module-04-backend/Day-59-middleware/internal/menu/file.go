package menu

import (
	"encoding/json"
	"os"
)

type fileStore struct {
	dishes []Dish
}

func NewFileStore(path string) (*fileStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var dishes []Dish

	err = json.Unmarshal(data, &dishes)
	if err != nil {
		return nil, err
	}

	return &fileStore{
		dishes: dishes,
	}, nil
}

func (s *fileStore) All() ([]Dish, error) {
	return s.dishes, nil
}

func (s *fileStore) ByID(id string) (Dish, error) {
	for _, dish := range s.dishes {
		if dish.ID == id {
			return dish, nil
		}
	}

	return Dish{}, ErrNotFound
}

func (s *fileStore) Page(query Query, page, limit int) ([]Dish, int, error) {
	dishes, err := FilterAndSort(s.dishes, query)
	if err != nil {
		return nil, 0, err
	}

	pageDishes, total := paginate(dishes, page, limit)

	return pageDishes, total, nil
}

var _ DishReader = (*fileStore)(nil)
