package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	AliOSS   AliOSSConfig   `yaml:"ali_oss"`
	Mail     MailConfig     `yaml:"mail"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.DBName)
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	AdminSecretKey string `yaml:"admin_secret_key"`
	AdminTTL       int64  `yaml:"admin_ttl"`
	AdminTokenName string `yaml:"admin_token_name"`
	UserSecretKey  string `yaml:"user_secret_key"`
	UserTTL        int64  `yaml:"user_ttl"`
	UserTokenName  string `yaml:"user_token_name"`
}

type AliOSSConfig struct {
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	BucketName      string `yaml:"bucket_name"`
}

type MailConfig struct {
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	FromName  string `yaml:"from_name"`
	CodeTTL   int    `yaml:"code_ttl"`
	RateLimit int    `yaml:"rate_limit_seconds"`
}

var C Config

func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}
	if err := yaml.Unmarshal(data, &C); err != nil {
		return fmt.Errorf("parse config file: %w", err)
	}
	if C.Mail.Password == "" {
		C.Mail.Password = os.Getenv("SMTP_PASSWORD")
	}
	if C.Mail.Username == "" {
		C.Mail.Username = os.Getenv("SMTP_USERNAME")
	}
	if C.Mail.FromName == "" {
		C.Mail.FromName = "GoFood 外卖"
	}
	if C.Mail.CodeTTL == 0 {
		C.Mail.CodeTTL = 300
	}
	if C.Mail.RateLimit == 0 {
		C.Mail.RateLimit = 60
	}
	return nil
}
