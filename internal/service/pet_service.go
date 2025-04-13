package service

import (
	"context"
	"fmt"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/repository"
)

type PetService struct {
	petRepo repository.PetRepository
}

func NewPetService(petRepo repository.PetRepository) *PetService {
	return &PetService{
		petRepo: petRepo,
	}
}

func (s *PetService) UploadPetImage(petID int64, additionalMetadata string) (*models.ApiResponse, error) {
	// Здесь не происходит реальной загрузки, просто возвращаем успешный ответ
	return &models.ApiResponse{
		Code:    0,
		Type:    "string",
		Message: fmt.Sprintf("Image upload for pet %s was successful (no actual upload done)", petID),
	}, nil
}

func (s *PetService) CreatePet(pet models.Pet) error {
	return s.petRepo.CreatePet(context.Background(), pet)
}

func (s *PetService) UpdatePet(pet models.Pet) error {
	return s.petRepo.UpdatePet(context.Background(), pet)
}

func (s *PetService) GetPetByStatus(status string) ([]models.Pet, error) {
	return s.petRepo.GetPetByStatus(context.Background(), status)
}

func (s *PetService) GetPetByTags(tags []models.Tag) ([]models.Pet, error) {
	return s.petRepo.GetPetByTags(context.Background(), tags)
}

func (s *PetService) GetPetByID(id int64) (models.Pet, error) {
	return s.petRepo.GetPetByID(context.Background(), id)
}

func (s *PetService) UpdatePetWithFormData(id int64, name, status string) error {
	// Обновление только имени и статуса питомца
	pet := models.Pet{
		ID:     id,
		Name:   name,
		Status: status,
	}
	return s.petRepo.UpdatePet(context.Background(), pet)
}

func (s *PetService) DeletePet(id int64) error {
	return s.petRepo.DeletePet(context.Background(), id)
}
