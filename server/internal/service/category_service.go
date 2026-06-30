package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"

	"github.com/redis/go-redis/v9"
)

type CategoryService struct {
	repo *repository.CategoryRepo
	rdb  *redis.Client
}

func NewCategoryService(repo *repository.CategoryRepo, rdb *redis.Client) *CategoryService {
	return &CategoryService{repo: repo, rdb: rdb}
}

func (s *CategoryService) Create(dto model.CategoryDTO, createUserID int64) error {
	c := &model.Category{
		Name:       dto.Name,
		Type:       dto.Type,
		Sort:       dto.Sort,
		Status:     1,
		CreateUser: createUserID,
		UpdateUser: createUserID,
	}
	if err := s.repo.Create(c); err != nil {
		return err
	}
	s.invalidateCache()
	return nil
}

func (s *CategoryService) PageQuery(name string, catType, page, pageSize int) (*model.PageResult, error) {
	list, total, err := s.repo.PageQuery(name, catType, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &model.PageResult{Total: total, Records: list}, nil
}

func (s *CategoryService) Delete(id int64) error {
	dishCount, _ := s.repo.CountDishByCategoryID(id)
	if dishCount > 0 {
		return fmt.Errorf("当前分类下存在菜品，无法删除")
	}
	setmealCount, _ := s.repo.CountSetmealByCategoryID(id)
	if setmealCount > 0 {
		return fmt.Errorf("当前分类下存在套餐，无法删除")
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	s.invalidateCache()
	return nil
}

func (s *CategoryService) Update(id int64, dto model.CategoryDTO, updateUserID int64) error {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	c.Name = dto.Name
	c.Type = dto.Type
	c.Sort = dto.Sort
	c.UpdateUser = updateUserID
	if err := s.repo.Update(c); err != nil {
		return err
	}
	s.invalidateCache()
	return nil
}

func (s *CategoryService) UpdateStatus(id int64, status int, updateUserID int64) error {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	c.Status = status
	c.UpdateUser = updateUserID
	if err := s.repo.Update(c); err != nil {
		return err
	}
	s.invalidateCache()
	return nil
}

func (s *CategoryService) ListByType(catType int) ([]model.Category, error) {
	ctx := context.Background()
	key := fmt.Sprintf("category:list:%d", catType)
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		var list []model.Category
		if json.Unmarshal([]byte(val), &list) == nil {
			return list, nil
		}
	}
	list, err := s.repo.ListByType(catType)
	if err != nil {
		return nil, err
	}
	if data, e := json.Marshal(list); e == nil {
		s.rdb.Set(ctx, key, string(data), 30*time.Minute)
	}
	return list, nil
}

func (s *CategoryService) invalidateCache() {
	ctx := context.Background()
	for _, t := range []int{1, 2} {
		s.rdb.Del(ctx, fmt.Sprintf("category:list:%d", t))
	}
}
