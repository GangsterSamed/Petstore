package service

import (
	"context"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/repository"
)

type PetStore struct {
	petStoreRepo repository.PetStoreRepository
}

func NewPetStore(petRepo repository.PetStoreRepository) *PetStore {
	return &PetStore{
		petStoreRepo: petRepo,
	}
}

func (s *PetStore) GetPetInventoryByStatus() (map[string]int, error) {
	return s.petStoreRepo.GetPetInventoryByStatus(context.Background())
}

func (s *PetStore) CreateOrder(order models.Order) error {
	return s.petStoreRepo.CreateOrder(context.Background(), order)
}

func (s *PetStore) GetOrderByID(id int64) (models.Order, error) {
	return s.petStoreRepo.GetOrderByID(context.Background(), id)
}

func (s *PetStore) DeleteOrderByID(id int64) error {
	return s.petStoreRepo.DeleteOrderByID(context.Background(), id)
}
