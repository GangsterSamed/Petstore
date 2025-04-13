package controller

import (
	"encoding/json"
	"github.com/go-chi/chi"
	"net/http"
	"strconv"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

type PetService interface {
	UploadPetImage(petID int64, additionalMetadata string) (*models.ApiResponse, error)
	CreatePet(pet models.Pet) error
	UpdatePet(user models.Pet) error
	GetPetByStatus(status string) ([]models.Pet, error)
	GetPetByTags(tags []models.Tag) ([]models.Pet, error)
	GetPetByID(id int64) (models.Pet, error)
	UpdatePetWithFormData(id int64, name, status string) error
	DeletePet(id int64) error
}

type PetController struct {
	responder  Responder
	petService PetService
}

func NewPetController(responder Responder, petService PetService) *PetController {
	return &PetController{
		responder:  responder,
		petService: petService,
	}
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Upload an image for a pet
// @Description This endpoint allows you to upload an image for a pet by its ID.
// @Accept multipart/form-data
// @Produce json
// @Param petID path integer true "Pet ID"
// @Param additionalMetadata formData string false "Additional data for the server"
// @Param file formData file true "Image file to upload"
// @Success 200 {object} models.ApiResponse "Image uploaded successfully"
// @x-order 1
// @Router /pet/{petId}/uploadImage [post]
func (c *PetController) UploadImage(w http.ResponseWriter, r *http.Request) {
	petIDStr := chi.URLParam(r, "petId")
	if petIDStr == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid id supplied")
		return
	}

	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "ID must be an integer")
		return
	}

	// Здесь не загружаем файл, просто имитируем этот процесс
	// Просто возвращаем фиктивный успешный ответ
	response, err := c.petService.UploadPetImage(petID, "some-data")
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, response)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Add a new pet to the store
// @Description This endpoint allows you to create a new pet in the system.
// @Accept json
// @Produce json
// @Param body body models.Pet true "Pet object that needs to be added to the store"
// @Success 201 {object} models.Pet "Pet successfully created"
// @x-order 2
// @Router /pet [post]
func (c *PetController) CreatePet(w http.ResponseWriter, r *http.Request) {
	var pet models.Pet
	if err := json.NewDecoder(r.Body).Decode(&pet); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid input data")
		return
	}

	if err := c.petService.CreatePet(pet); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusCreated, pet)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Update an existing pet
// @Description This endpoint allows you to update a pet's information.
// @Accept json
// @Produce json
// @Param body body models.Pet true "Pet object with updated information"
// @Success 200 {object} models.Pet "Pet successfully updated"
// @x-order 3
// @Router /pet [put]
func (c *PetController) UpdatePet(w http.ResponseWriter, r *http.Request) {
	var pet models.Pet
	if err := json.NewDecoder(r.Body).Decode(&pet); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid input data")
		return
	}

	if err := c.petService.UpdatePet(pet); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, pet)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Get pets by status
// @Description Retrieves a list of pets filtered by their status. Multiple status values can be provided as a comma-separated string.
// @Accept  json
// @Produce  json
// @Param status query string true "Status values to filter pets"
// @Success 200 {array} models.Pet "List of pets filtered by status"
// @x-order 4
// @Router /pet/findByStatus [get]
func (c *PetController) GetPetByStatus(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid status supplied")
		return
	}
	pets, err := c.petService.GetPetByStatus(status)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, pets)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Get pets by tags
// @Description Retrieves a list of pets filtered by tags. Multiple tags can be provided as a comma-separated string.
// @Accept  json
// @Produce  json
// @Param tags query string true "Tags to filter pets by"
// @Success 200 {array} models.Pet "List of pets filtered by tags"
// @x-order 5
// @Deprecated
// @Router /pet/findByTags [get]
func (c *PetController) GetPetByTags(w http.ResponseWriter, r *http.Request) {
	var tags []models.Tag
	if err := json.NewDecoder(r.Body).Decode(&tags); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid tags format")
		return
	}

	pets, err := c.petService.GetPetByTags(tags)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, pets)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Get pet by ID
// @Description Returns a single pet by its ID
// @Accept  json
// @Produce  json
// @Param petId path int64 true "ID of pet to return"
// @Success 200 {object} models.Pet "Pet object"
// @x-order 6
// @Router /pet/{petId} [get]
func (c *PetController) GetPetByID(w http.ResponseWriter, r *http.Request) {
	petIDStr := chi.URLParam(r, "petId")
	if petIDStr == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid id supplied")
		return
	}

	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "ID must be an integer")
		return
	}

	pet, err := c.petService.GetPetByID(petID)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, pet)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Update pet details with form data
// @Description Updates the details of a pet using form data (name and status)
// @Accept  multipart/form-data
// @Produce  json
// @Param petId path int64 true "ID of pet to update"
// @Param name formData string true "Updated name of the pet"
// @Param status formData string true "Updated status of the pet"
// @Success 200 {object} models.Pet "Pet object updated successfully"
// @x-order 7
// @Router /pet/{petId} [post]
func (c *PetController) UpdatePetWithFormData(w http.ResponseWriter, r *http.Request) {
	petIDStr := chi.URLParam(r, "petId")
	if petIDStr == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid id supplied")
		return
	}

	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "ID must be an integer")
		return
	}

	name := r.FormValue("name")
	status := r.FormValue("status")

	if err := c.petService.UpdatePetWithFormData(petID, name, status); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, nil)
}

// @Tags pet
// @Security ApiKeyAuth
// @Summary Delete a pet
// @Description Deletes a pet by its ID
// @Produce  json
// @Param petId path int64 true "Pet ID to delete"
// @Success 200 {object} models.Pet "Pet deleted successfully"
// @x-order 8
// @Router /pet/{petId} [delete]
func (c *PetController) DeletePet(w http.ResponseWriter, r *http.Request) {
	petIDStr := chi.URLParam(r, "petId")
	if petIDStr == "" {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid id supplied")
		return
	}

	petID, err := strconv.ParseInt(petIDStr, 10, 64)
	if err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "ID must be an integer")
		return
	}

	if err := c.petService.DeletePet(petID); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusNoContent, nil)
}
