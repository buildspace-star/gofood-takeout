package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/mail"
	"strings"
	"time"

	"gofood-takeout/internal/config"
	"gofood-takeout/internal/model"
	"gofood-takeout/internal/repository"
	"gofood-takeout/pkg/jwt"

	"github.com/redis/go-redis/v9"
)

type UserService struct {
	repo   *repository.UserRepo
	rdb    *redis.Client
	mailer *MailService
}

func NewUserService(repo *repository.UserRepo, rdb *redis.Client, mailer *MailService) *UserService {
	return &UserService{repo: repo, rdb: rdb, mailer: mailer}
}

func (s *UserService) SendLoginCode(email string) error {
	ctx := context.Background()
	email = strings.ToLower(strings.TrimSpace(email))
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("邮箱格式不正确")
	}
	rateKey := fmt.Sprintf("user:login:rate:%s", email)
	if s.rdb.Exists(ctx, rateKey).Val() > 0 {
		return errors.New("发送过于频繁，请稍后重试")
	}
	code := fmt.Sprintf("%06d", rand.New(rand.NewSource(time.Now().UnixNano())).Intn(1000000))
	codeKey := s.loginCodeKey(email)
	if err := s.rdb.Set(ctx, codeKey, code, time.Duration(config.C.Mail.CodeTTL)*time.Second).Err(); err != nil {
		return err
	}
	if err := s.rdb.Set(ctx, rateKey, "1", time.Duration(config.C.Mail.RateLimit)*time.Second).Err(); err != nil {
		return err
	}
	if err := s.mailer.SendLoginCode(email, code); err != nil {
		_ = s.rdb.Del(ctx, codeKey, rateKey).Err()
		return err
	}
	return nil
}

func (s *UserService) Login(dto model.UserLoginDTO) (*model.UserLoginVO, error) {
	ctx := context.Background()
	email := strings.ToLower(strings.TrimSpace(dto.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, errors.New("邮箱格式不正确")
	}
	codeKey := s.loginCodeKey(email)
	cachedCode, err := s.rdb.Get(ctx, codeKey).Result()
	if err != nil || cachedCode != dto.Code {
		return nil, errors.New("验证码错误或已过期")
	}
	u, err := s.repo.FindByEmail(email)
	if err != nil {
		u = &model.User{
			Email: email,
			Name:  strings.Split(email, "@")[0],
		}
		if createErr := s.repo.Create(u); createErr != nil {
			return nil, createErr
		}
	}
	_ = s.rdb.Del(ctx, codeKey).Err()
	token, err := jwt.GenerateToken(config.C.JWT.UserSecretKey, config.C.JWT.UserTTL, map[string]interface{}{
		"userId": fmt.Sprintf("%d", u.ID),
	})
	if err != nil {
		return nil, err
	}
	return &model.UserLoginVO{
		ID:    u.ID,
		Email: u.Email,
		Name:  u.Name,
		Token: token,
	}, nil
}

func (s *UserService) loginCodeKey(email string) string {
	return fmt.Sprintf("user:login:code:%s", email)
}
