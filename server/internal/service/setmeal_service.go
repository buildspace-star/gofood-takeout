package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"

	"github.com/redis/go-redis/v9"
)

type SetmealService struct {
	repo            *repository.SetmealRepo
	setmealDishRepo *repository.SetmealDishRepo
	catRepo         *repository.CategoryRepo
	rdb             *redis.Client
}

func NewSetmealService(repo *repository.SetmealRepo, setmealDishRepo *repository.SetmealDishRepo, catRepo *repository.CategoryRepo, rdb *redis.Client) *SetmealService {
	return &SetmealService{repo: repo, setmealDishRepo: setmealDishRepo, catRepo: catRepo, rdb: rdb}
}

func (s *SetmealService) Create(dto model.SetmealDTO, createUserID int64) error {
	sm := &model.Setmeal{
		CategoryID:  dto.CategoryID,
		Name:        dto.Name,
		Price:       dto.Price,
		Status:      1,
		Description: dto.Description,
		Image:       dto.Image,
		CreateUser:  createUserID,
		UpdateUser:  createUserID,
	}
	if err := s.repo.Create(sm); err != nil {
		return err
	}
	var dishes []model.SetmealDish
	for _, d := range dto.SetmealDishes {
		dishes = append(dishes, model.SetmealDish{
			SetmealID: sm.ID,
			DishID:    d.DishID,
			Name:      d.Name,
			Price:     d.Price,
			Copies:    d.Copies,
		})
	}
	if len(dishes) > 0 {
		if err := s.setmealDishRepo.BatchCreate(dishes); err != nil {
			return err
		}
	}
	s.invalidateCache(dto.CategoryID)
	return nil
}

func (s *SetmealService) PageQuery(categoryID int, name string, status *int, page, pageSize int) (*model.PageResult, error) {
	list, total, err := s.repo.PageQuery(categoryID, name, status, page, pageSize)
	if err != nil {
		return nil, err
	}
	var vos []model.SetmealVO
	for _, sm := range list {
		cat, _ := s.catRepo.FindByID(sm.CategoryID)
		catName := ""
		if cat != nil {
			catName = cat.Name
		}
		vos = append(vos, model.SetmealVO{Setmeal: sm, CategoryName: catName})
	}
	return &model.PageResult{Total: total, Records: vos}, nil
}

func (s *SetmealService) FindByID(id int64) (*model.SetmealVO, error) {
	sm, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	dishes, _ := s.setmealDishRepo.FindBySetmealID(id)
	cat, _ := s.catRepo.FindByID(sm.CategoryID)
	catName := ""
	if cat != nil {
		catName = cat.Name
	}
	return &model.SetmealVO{Setmeal: *sm, SetmealDishes: dishes, CategoryName: catName}, nil
}

func (s *SetmealService) Update(id int64, dto model.SetmealDTO, updateUserID int64) error {
	sm, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	oldCatID := sm.CategoryID
	sm.CategoryID = dto.CategoryID
	sm.Name = dto.Name
	sm.Price = dto.Price
	sm.Description = dto.Description
	sm.Image = dto.Image
	sm.UpdateUser = updateUserID
	if err := s.repo.Update(sm); err != nil {
		return err
	}
	s.setmealDishRepo.DeleteBySetmealID(id)
	var dishes []model.SetmealDish
	for _, d := range dto.SetmealDishes {
		dishes = append(dishes, model.SetmealDish{
			SetmealID: id,
			DishID:    d.DishID,
			Name:      d.Name,
			Price:     d.Price,
			Copies:    d.Copies,
		})
	}
	if len(dishes) > 0 {
		if err := s.setmealDishRepo.BatchCreate(dishes); err != nil {
			return err
		}
	}
	s.invalidateCache(oldCatID)
	s.invalidateCache(dto.CategoryID)
	return nil
}

func (s *SetmealService) Delete(id int64) error {
	sm, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if sm.Status == 1 {
		return errors.New("起售中的套餐不能删除")
	}
	s.setmealDishRepo.DeleteBySetmealID(id)
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	s.invalidateCache(sm.CategoryID)
	return nil
}

func (s *SetmealService) UpdateStatus(id int64, status int, updateUserID int64) error {
	sm, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateStatus(id, status); err != nil {
		return err
	}
	s.invalidateCache(sm.CategoryID)
	return nil
}

func (s *SetmealService) ListByCategoryID(categoryID int64) ([]model.Setmeal, error) {
	ctx := context.Background()
	key := fmt.Sprintf("setmeal:list:%d", categoryID)
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		var list []model.Setmeal
		if json.Unmarshal([]byte(val), &list) == nil {
			return list, nil
		}
	}
	list, err := s.repo.ListByCategoryID(categoryID)
	if err != nil {
		return nil, err
	}
	if data, e := json.Marshal(list); e == nil {
		s.rdb.Set(ctx, key, string(data), 30*time.Minute)
	}
	return list, nil
}

func (s *SetmealService) invalidateCache(categoryID int64) {
	ctx := context.Background()
	s.rdb.Del(ctx, fmt.Sprintf("setmeal:list:%d", categoryID))
}
