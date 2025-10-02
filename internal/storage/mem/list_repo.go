package mem

import (
    "sprint1/internal/domain"
)

type ListRepository interface {
    Create(list *domain.List) error
    GetByID(id string) (*domain.List, error)
    GetAll(limit, offset int) ([]*domain.List, int, error)
    Update(list *domain.List) error
    Delete(id string) error
}

type listRepo struct {
    lists map[string]*domain.List
}

func NewListRepository() ListRepository {
    return &listRepo{
        lists: make(map[string]*domain.List),
    }
}

func (r *listRepo) Create(list *domain.List) error {
    r.lists[list.ID] = list
    return nil 
}

func (r *listRepo) GetByID(id string) (*domain.List, error) {
    return r.lists[id], nil 
}

func (r *listRepo) GetAll(limit, offset int) ([]*domain.List, int, error) {
    allItems := make([]*domain.List, 0, len(r.lists))
    for _, list := range r.lists {
        allItems = append(allItems, list)
    }
    total := len(allItems)
    if offset > total {
        return []*domain.List{}, total, nil
    }
    start := offset
    end := offset + limit
    if end > total {
        end = total
    }
    return allItems[start:end], total, nil
}

func (r *listRepo) Update(list *domain.List) error {
    r.lists[list.ID] = list  
    return nil
}

func (r *listRepo) Delete(id string) error {
    delete(r.lists, id)
    return nil 
}