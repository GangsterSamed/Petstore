package controller

import (
	"database/sql"
	"encoding/json"
	"github.com/go-chi/chi"
	"net/http"
	"strconv"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

type StoreService interface {
	GetPetInventoryByStatus() (map[string]int, error)
	CreateOrder(order models.Order) error
	GetOrderByID(id int64) (models.Order, error)
	DeleteOrderByID(id int64) error
}

type PetStoreController struct {
	responder       Responder
	petStoreService StoreService
}

func NewPetStoreController(responder Responder, petStoreService StoreService) *PetStoreController {
	return &PetStoreController{
		responder:       responder,
		petStoreService: petStoreService,
	}
}

// @Tags store
// @Security ApiKeyAuth
// @Summary Get pet inventory by status
// @Description Returns a map of pet statuses to their quantities in the inventory
// @Produce  json
// @Success 200 {object} map[string]int "Map of status codes to quantities"
// @x-order 1
// @Router /store/inventory [get]
func (c *PetStoreController) GetPetInventoryByStatus(w http.ResponseWriter, r *http.Request) {
	inventory, err := c.petStoreService.GetPetInventoryByStatus()
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, inventory)
}

// @Tags store
// @Summary Create a new order for a pet
// @Description Places a new order for purchasing a pet
// @Accept  json
// @Produce  json
// @Param body body models.Order true "Order details"
// @Success 200 {object} models.Order "Order created successfully"
// @x-order 2
// @Router /store/order [post]
func (c *PetStoreController) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		c.responder.RespondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if err := c.petStoreService.CreateOrder(order); err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, order)
}

// @Tags store
// @Summary Get an order by its ID
// @Description Fetches an order based on the provided order ID (valid IDs: 1-10)
// @Produce  json
// @Param orderId path int64 true "ID of pet order to fetch"
// @Success 200 {object} models.Order "Order retrieved successfully"
// @x-order 3
// @Router /store/order/{orderId} [get]
func (c *PetStoreController) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	orderIDParam := chi.URLParam(r, "orderId")
	orderID, err := strconv.ParseInt(orderIDParam, 10, 64)
	if err != nil || orderID < 1 || orderID > 10 {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid ID supplied")
		return
	}

	order, err := c.petStoreService.GetOrderByID(orderID)
	if err != nil {
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if order.ID == 0 {
		c.responder.RespondError(w, http.StatusNotFound, "Order not found")
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, order)
}

// @Tags store
// @Summary Delete an order by its ID
// @Description Deletes an order based on the provided order ID (positive integers only)
// @Produce  json
// @Param orderId path int64 true "ID of the order to delete"
// @Success 200 {object} map[string]string "Order deleted successfully"
// @x-order 4
// @Router /store/order/{orderId} [delete]
func (c *PetStoreController) DeleteOrderByID(w http.ResponseWriter, r *http.Request) {
	orderIDParam := chi.URLParam(r, "orderId")
	orderID, err := strconv.ParseInt(orderIDParam, 10, 64)
	if err != nil || orderID <= 0 {
		c.responder.RespondError(w, http.StatusBadRequest, "Invalid ID supplied")
		return
	}

	err = c.petStoreService.DeleteOrderByID(orderID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.responder.RespondError(w, http.StatusNotFound, "Order not found")
			return
		}
		c.responder.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.responder.RespondJSON(w, http.StatusOK, map[string]string{"message": "Order deleted"})
}
