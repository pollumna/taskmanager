package handlers

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/pollumna/taskmanager/internal/services"
)

type UserHandler struct {
	service services.UserService
}

func NewUserHandler(s *services.UserService) *UserHandler {
	return &UserHandler{service: *s}
}

func Register(c *gin.Context) error {
	return errors.New("not implemented")
}

func Get(c *gin.Context) error {
	return errors.New("not implemented")
}
