package service

import (
	"errors"
	"log"
	"net/http"
	"projectexpensive4/internal/config"
	"projectexpensive4/internal/models"
	"projectexpensive4/internal/repository"
	"projectexpensive4/pkg/auth"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type ExpenseService struct {
	repo *repository.ExpenseRepository
}

func NewExpenseService(repo *repository.ExpenseRepository) *ExpenseService {
	return &ExpenseService{repo: repo}
}

func (s *ExpenseService) CreateUser(user models.CreateUserReq) models.Response {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	user.Password = string(hashedPassword)
	err = s.repo.CreateUser(user)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}
	return models.Response{
		Status: 200,
		Data:   models.SuccessfulyCreated,
	}
}

func (s *ExpenseService) CreateLogin(req models.LoginUser) *models.Response {
	user, err := s.repo.LoginUser(req.Name)

	if err != nil {
		return &models.Response{
			Error:  err,
			Status: 500,
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))

	if err != nil {
		return &models.Response{
			Error:  err,
			Status: http.StatusUnauthorized,
		}
	}

	accessToken, refreshToken := auth.CreateRefreshAccessToken(user.Id, "user")

	return &models.Response{
		Data: models.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}
}

func (s *ExpenseService) UserRefreshToken(authorization string) *models.Response {
	if authorization == "" {
		return &models.Response{
			Error:  errors.New("refresh token not found"),
			Status: http.StatusNotFound,
		}
	}

	bearer := strings.Split(authorization, "Bearer")

	if len(bearer) < 2 {
		return &models.Response{
			Error:  errors.New("refresh token not found"),
			Status: http.StatusNotFound,
		}
	}

	token := bearer[1]
	claims := jwt.MapClaims{}

	_, err := jwt.ParseWithClaims(
		token, claims,
		func(t *jwt.Token) (any, error) {
			return []byte(config.Cfg.REFRESH_KEY), nil
		},
	)

	if err != nil {
		log.Println("Error:=", err.Error())
		return &models.Response{
			Error:  err,
			Status: http.StatusUnauthorized,
		}
	}

	accessToken, refreshToken := auth.CreateRefreshAccessToken(int(claims["id"].(float64)), "user")

	return &models.Response{
		Data: models.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
		},
	}
}

func (s *ExpenseService) GetUsers() models.Response {
	data, err := s.repo.GetUsers()

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Error:  err,
		Status: 200,
		Data:   data,
	}
}

func (s *ExpenseService) UpdateUsers(user models.User) models.Response {
	err := s.repo.UpdateUsers(user)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Error:  nil,
		Status: 200,
		Data:   user,
	}
}

func (s *ExpenseService) DeleteUsers(id int) models.Response {
	err := s.repo.DeleteUsers(id)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Error:  nil,
		Status: 200,
		Data:   id,
	}
}

func (s *ExpenseService) GetCategories() models.Response {
	data, err := s.repo.GetCategories()

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Error:  nil,
		Status: 200,
		Data:   data,
	}
}

func (s *ExpenseService) GetCategoriesById(id int) models.Response {
	data, err := s.repo.GetCategoriesById(id)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Error:  nil,
		Status: 200,
		Data:   data,
	}
}

func (s *ExpenseService) CreateCategories(category models.CreateCategoriesReq) models.Response {
	err := s.repo.CreateCategories(category)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Status: 200,
		Data:   models.SuccessfulyCreated,
	}
}

func (s *ExpenseService) UpdateCategories(category models.Category) models.Response {
	err := s.repo.UpdateCategories(category)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Status: 200,
		Data:   category,
	}
}

func (s *ExpenseService) DeleteCategories(id int) models.Response {
	err := s.repo.DeleteCategories(id)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Status: 200,
		Data:   id,
	}
}

func (s *ExpenseService) GetReports(CategoryName string) models.Response {
	category, err := s.repo.GetReports(CategoryName)

	if err != nil {
		return models.Response{
			Error:  err,
			Status: 500,
		}
	}

	return models.Response{
		Status: 200,
		Data:   category,
	}
}
