package menu

import (
	"encoding/json"
	"os"
)

type fileStore struct {
	dishes []Dish
	path   string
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
		path:   path,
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

func (s *fileStore) save() error {
	data, err := json.MarshalIndent(s.dishes, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, data, 0644)
}

func (s *fileStore) Create(dish Dish) error {
	for _, existing := range s.dishes {
		if existing.ID == dish.ID {
			return ErrAlreadyExists
		}
	}

	s.dishes = append(s.dishes, dish)

	if err := s.save(); err != nil {
		s.dishes = s.dishes[:len(s.dishes)-1]
		return err
	}

	return nil
}

func (s *fileStore) Update(dish Dish) error {
	for i, existing := range s.dishes {
		if existing.ID == dish.ID {
			oldDish := s.dishes[i]
			s.dishes[i] = dish

			if err := s.save(); err != nil {
				s.dishes[i] = oldDish
				return err
			}

			return nil
		}
	}

	return ErrNotFound
}

var _ DishStore = (*fileStore)(nil)
