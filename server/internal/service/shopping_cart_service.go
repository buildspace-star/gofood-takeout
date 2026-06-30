package service

import (
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
)

type ShoppingCartService struct {
	repo        *repository.ShoppingCartRepo
	dishRepo    *repository.DishRepo
	setmealRepo *repository.SetmealRepo
}

func NewShoppingCartService(repo *repository.ShoppingCartRepo, dishRepo *repository.DishRepo, setmealRepo *repository.SetmealRepo) *ShoppingCartService {
	return &ShoppingCartService{repo: repo, dishRepo: dishRepo, setmealRepo: setmealRepo}
}

func (s *ShoppingCartService) Add(userID int64, dto model.ShoppingCartDTO) error {
	existing, err := s.repo.FindByUserAndDish(userID, dto.DishID, dto.SetmealID, dto.DishFlavor)
	if err == nil && existing != nil {
		existing.Number++
		return s.repo.Update(existing)
	}
	item := &model.ShoppingCart{
		UserID:     userID,
		DishID:     dto.DishID,
		SetmealID:  dto.SetmealID,
		DishFlavor: dto.DishFlavor,
		Number:     1,
	}
	if dto.DishID != nil {
		dish, err := s.dishRepo.FindByID(*dto.DishID)
		if err != nil {
			return err
		}
		item.Name = dish.Name
		item.Image = dish.Image
		item.Amount = dish.Price
	}
	if dto.SetmealID != nil {
		sm, err := s.setmealRepo.FindByID(*dto.SetmealID)
		if err != nil {
			return err
		}
		item.Name = sm.Name
		item.Image = sm.Image
		item.Amount = sm.Price
	}
	return s.repo.Create(item)
}

func (s *ShoppingCartService) Sub(userID int64, dto model.ShoppingCartDTO) error {
	existing, err := s.repo.FindByUserAndDish(userID, dto.DishID, dto.SetmealID, dto.DishFlavor)
	if err != nil {
		return err
	}
	if existing.Number > 1 {
		existing.Number--
		return s.repo.Update(existing)
	}
	return s.repo.DeleteByID(existing.ID)
}

func (s *ShoppingCartService) List(userID int64) ([]model.ShoppingCart, error) {
	return s.repo.ListByUserID(userID)
}

func (s *ShoppingCartService) Clean(userID int64) error {
	return s.repo.CleanByUserID(userID)
}
