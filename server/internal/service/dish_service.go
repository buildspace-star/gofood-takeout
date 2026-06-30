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

type DishService struct {
	dishRepo   *repository.DishRepo
	flavorRepo *repository.DishFlavorRepo
	catRepo    *repository.CategoryRepo
	rdb        *redis.Client
}

func NewDishService(dishRepo *repository.DishRepo, flavorRepo *repository.DishFlavorRepo, catRepo *repository.CategoryRepo, rdb *redis.Client) *DishService {
	return &DishService{dishRepo: dishRepo, flavorRepo: flavorRepo, catRepo: catRepo, rdb: rdb}
}

func (s *DishService) Create(dto model.DishDTO, createUserID int64) error {
	d := &model.Dish{
		Name:        dto.Name,
		CategoryID:  dto.CategoryID,
		Price:       dto.Price,
		Image:       dto.Image,
		Description: dto.Description,
		Status:      1,
		CreateUser:  createUserID,
		UpdateUser:  createUserID,
	}
	if err := s.dishRepo.Create(d); err != nil {
		return err
	}
	var flavors []model.DishFlavor
	for _, f := range dto.Flavors {
		valBytes, _ := json.Marshal(f.Value)
		flavors = append(flavors, model.DishFlavor{
			DishID: d.ID,
			Name:   f.Name,
			Value:  string(valBytes),
		})
	}
	if len(flavors) > 0 {
		if err := s.flavorRepo.BatchCreate(flavors); err != nil {
			return err
		}
	}
	s.invalidateCache(dto.CategoryID)
	return nil
}

func (s *DishService) PageQuery(categoryID int, name string, status *int, page, pageSize int) (*model.PageResult, error) {
	list, total, err := s.dishRepo.PageQuery(categoryID, name, status, page, pageSize)
	if err != nil {
		return nil, err
	}
	var vos []model.DishVO
	for _, d := range list {
		cat, _ := s.catRepo.FindByID(d.CategoryID)
		catName := ""
		if cat != nil {
			catName = cat.Name
		}
		vos = append(vos, model.DishVO{Dish: d, CategoryName: catName})
	}
	return &model.PageResult{Total: total, Records: vos}, nil
}

func (s *DishService) FindByID(id int64) (*model.DishVO, error) {
	d, err := s.dishRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	flavors, _ := s.flavorRepo.FindByDishID(id)
	cat, _ := s.catRepo.FindByID(d.CategoryID)
	catName := ""
	if cat != nil {
		catName = cat.Name
	}
	return &model.DishVO{Dish: *d, Flavors: toFlavorVOs(flavors), CategoryName: catName}, nil
}

func (s *DishService) Update(id int64, dto model.DishDTO, updateUserID int64) error {
	d, err := s.dishRepo.FindByID(id)
	if err != nil {
		return err
	}
	oldCatID := d.CategoryID
	d.Name = dto.Name
	d.CategoryID = dto.CategoryID
	d.Price = dto.Price
	d.Image = dto.Image
	d.Description = dto.Description
	d.UpdateUser = updateUserID
	if err := s.dishRepo.Update(d); err != nil {
		return err
	}
	s.flavorRepo.DeleteByDishID(id)
	var flavors []model.DishFlavor
	for _, f := range dto.Flavors {
		valBytes, _ := json.Marshal(f.Value)
		flavors = append(flavors, model.DishFlavor{
			DishID: id,
			Name:   f.Name,
			Value:  string(valBytes),
		})
	}
	if len(flavors) > 0 {
		if err := s.flavorRepo.BatchCreate(flavors); err != nil {
			return err
		}
	}
	s.invalidateCache(oldCatID)
	s.invalidateCache(dto.CategoryID)
	return nil
}

func (s *DishService) Delete(id int64) error {
	d, err := s.dishRepo.FindByID(id)
	if err != nil {
		return err
	}
	if d.Status == 1 {
		return errors.New("起售中的菜品不能删除")
	}
	s.flavorRepo.DeleteByDishID(id)
	if err := s.dishRepo.Delete(id); err != nil {
		return err
	}
	s.invalidateCache(d.CategoryID)
	return nil
}

func (s *DishService) UpdateStatus(id int64, status int, updateUserID int64) error {
	d, err := s.dishRepo.FindByID(id)
	if err != nil {
		return err
	}
	if err := s.dishRepo.UpdateStatus(id, status); err != nil {
		return err
	}
	s.invalidateCache(d.CategoryID)
	return nil
}

func (s *DishService) ListByCategoryID(categoryID int64) ([]model.DishVO, error) {
	ctx := context.Background()
	key := fmt.Sprintf("dish:list:%d", categoryID)
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		var vos []model.DishVO
		if json.Unmarshal([]byte(val), &vos) == nil {
			return vos, nil
		}
	}
	dishes, err := s.dishRepo.ListByCategoryID(categoryID)
	if err != nil {
		return nil, err
	}
	var dishIDs []int64
	for _, d := range dishes {
		dishIDs = append(dishIDs, d.ID)
	}
	allFlavors, _ := s.flavorRepo.FindByDishIDs(dishIDs)
	flavorMap := make(map[int64][]model.DishFlavor)
	for _, f := range allFlavors {
		flavorMap[f.DishID] = append(flavorMap[f.DishID], f)
	}
	var vos []model.DishVO
	for _, d := range dishes {
		vos = append(vos, model.DishVO{Dish: d, Flavors: toFlavorVOs(flavorMap[d.ID])})
	}
	if data, e := json.Marshal(vos); e == nil {
		s.rdb.Set(ctx, key, string(data), 30*time.Minute)
	}
	return vos, nil
}

func (s *DishService) invalidateCache(categoryID int64) {
	ctx := context.Background()
	s.rdb.Del(ctx, fmt.Sprintf("dish:list:%d", categoryID))
}

func toFlavorVOs(flavors []model.DishFlavor) []model.DishFlavorVO {
	var vos []model.DishFlavorVO
	for _, f := range flavors {
		vos = append(vos, model.DishFlavorVO{ID: f.ID, DishID: f.DishID, Name: f.Name, Value: f.Value})
	}
	return vos
}
