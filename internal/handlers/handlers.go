package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s Service) SetGoods(c *gin.Context) {

}

func (s Service) SetOrder(c *gin.Context) {
}

func (s Service) GetOrderWithdraw(c *gin.Context) {

}
