package persistence

import (
	"github.com/samuelmarcos/scheduled-stock-purchase-system/internal/domain/models"
	"gorm.io/gorm"
)

type ClientRepository struct {
	db *gorm.DB
}

func NewClientRepository(db *gorm.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

func (r *ClientRepository) Create(cliente *models.Cliente) error {
	return r.db.Create(cliente).Error
}

func (r *ClientRepository) FindByID(id int64) (*models.Cliente, error) {
	var c models.Cliente
	err := r.db.Preload("ContaGrafica.Custodias").First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepository) FindByCPF(cpf string) (*models.Cliente, error) {
	var c models.Cliente
	err := r.db.Where("cpf = ?", cpf).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ClientRepository) FindActiveClients() ([]models.Cliente, error) {
	var clientes []models.Cliente
	err := r.db.Where("ativo = ?", true).Preload("ContaGrafica").Find(&clientes).Error
	return clientes, err
}

func (r *ClientRepository) Update(cliente *models.Cliente) error {
	return r.db.Save(cliente).Error
}
