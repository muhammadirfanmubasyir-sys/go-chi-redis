package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/muhammadirfanmubasyir-sys/orders-api/model"
	"github.com/muhammadirfanmubasyir-sys/orders-api/repository/order"
)

type Order struct {
	Repo *order.RedisRepo
}

/*
Sample Json  Request Body: POST: http://localhost:3000/orders

	{
	  "customer_id": "f6ba0c21-c799-40d5-ae43-41491a2b8ca7",
	  "line_items": [
	    {
	      "item_id": "382d4687-8005-46e2-99b5-c7d34f134ec8",
	      "quantity": 7,
	      "price": 5000
	    }
	  ]
	}
*/
func (h *Order) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CustomerID uuid.UUID        `json:"customer_id"`
		LineItems  []model.LineItem `json:"line_items"`
	}

	fmt.Println("1")

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fmt.Println("2: err decode = ", err)

		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("3")

		return
	}

	fmt.Println("4")

	now := time.Now().UTC()
	order := model.Order{
		OrderID:    rand.Uint64(),
		CustomerID: body.CustomerID,
		LineItems:  body.LineItems,
		CreatedAt:  &now,
	}

	fmt.Println("5")

	err := h.Repo.Insert(r.Context(), order)
	if err != nil {
		fmt.Println("failed to insert:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	fmt.Println("6")

	res, err := json.Marshal(order)
	if err != nil {
		fmt.Println("failed to marshal:", err)
		w.WriteHeader(http.StatusInternalServerError)
	}

	fmt.Println("7")

	w.Write(res)
	w.WriteHeader(http.StatusCreated)

	fmt.Println("Create an order")
}

/* Sample Response Json List Request Result: GET http://localhost:3000/orders
{
  "items": [
    {
      "order_id": 14619708727295842000,
      "customer_id": "e6ba0c21-c799-40d5-ae43-41491a2b8ca5",
      "line_items": [
        {
          "item_id": "282d4687-8005-46e2-99b5-c7d34f134ec6",
          "quantity": 5,
          "price": 3000
        }
      ],
      "created_at": "2026-02-03T06:48:19.1112083Z",
      "shipped_at": null,
      "completed_id": null
    },

  ]
}
*/

func (h *Order) List(w http.ResponseWriter, r *http.Request) {
	fmt.Println("List all orders")

	cursorStr := r.URL.Query().Get("cursor")
	if cursorStr == "" {
		cursorStr = "0"
	}

	const decimal = 10
	const bitSize = 64
	cursor, err := strconv.ParseUint(cursorStr, 10, bitSize)
	if err != nil {
		fmt.Println("failed to parse cursor", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	const size = 50
	res, err := h.Repo.FindAll(
		r.Context(),
		order.FindAllPage{
			Offset: uint(cursor),
			Size:   size,
		},
	)
	if err != nil {
		fmt.Println("failed to find all", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var response struct {
		Items []model.Order `json:"items"`
		Next  uint64        `json:"next,omitempty"`
	}
	response.Items = res.Orders
	response.Next = res.Cursor

	data, err := json.Marshal(response)
	if err != nil {
		fmt.Println("failed to marshall", err)
	}

	w.Write(data)
}

/*
*

	Get By Id Sample Request: http://<host>:3000/orders/<order-id>
	Response:
	{
	  "order_id": 14619708727295842000,
	  "customer_id": "e6ba0c21-c799-40d5-ae43-41491a2b8ca5",
	  "line_items": [
	    {
	      "item_id": "282d4687-8005-46e2-99b5-c7d34f134ec6",
	      "quantity": 5,
	      "price": 3000
	    }
	  ],
	  "created_at": "2026-02-03T06:48:19.1112083Z",
	  "shipped_at": "2026-02-04T11:08:57.4808575Z",
	  "completed_id": "2026-02-04T11:09:11.2434302Z"
	}
*/
func (h *Order) GetById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get an order by ID")
	idParam := chi.URLParam(r, "id")

	const base = 10
	const bitSize = 64

	orderID, err := strconv.ParseUint(idParam, base, bitSize)
	if err != nil {
		fmt.Println("1, parse int, err = ", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	fmt.Println("<><><><> orderID  ===> ", orderID)

	theOrder, err := h.Repo.FindByID(r.Context(), orderID)
	fmt.Println("2")

	if errors.Is(err, order.ErrNotExisted) {
		fmt.Println("3, err = ", err)
		w.WriteHeader(http.StatusNotFound)
		return

	} else if err != nil {
		fmt.Println("4, failed to end by id, err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(theOrder); err != nil {
		fmt.Println("5, failed to marshal: err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

}

/*
PUT update request sample: http://<host>:3000/orders/<order-id>

	{
		"status"  : "shipped" | "completed"
	}

Response:

	{
	  "order_id": 14619708727295842000,
	  "customer_id": "e6ba0c21-c799-40d5-ae43-41491a2b8ca5",
	  "line_items": [
	    {
	      "item_id": "282d4687-8005-46e2-99b5-c7d34f134ec6",
	      "quantity": 5,
	      "price": 3000
	    }
	  ],
	  "created_at": "2026-02-03T06:48:19.1112083Z",
	  "shipped_at": "2026-02-04T11:08:57.4808575Z",
	  "completed_id": "2026-02-04T11:09:11.2434302Z"
	}
*/
func (h *Order) UpdateById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Update an order by ID")
	var body struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fmt.Println("1, failed to unmarshal: err =", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	idParam := chi.URLParam(r, "id")

	const base = 10
	const bitSize = 64

	orderID, err := strconv.ParseUint(idParam, base, bitSize)
	if err != nil {
		fmt.Println("2, parse int, err = ", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	fmt.Println("<><><><> orderID  ===> ", orderID)

	theOrder, err := h.Repo.FindByID(r.Context(), orderID)
	fmt.Println("3")

	if errors.Is(err, order.ErrNotExisted) {
		fmt.Println("4, order not exist, err = ", err)
		w.WriteHeader(http.StatusNotFound)
		return

	} else if err != nil {
		fmt.Println("5, failed to find by id, err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	const completedStatus = "completed"
	const shippedStatus = "shipped"

	now := time.Now().UTC()

	switch body.Status {
	case shippedStatus:
		if theOrder.ShippedAt != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Println("6")
			return
		}
		theOrder.ShippedAt = &now
		fmt.Println("7")
	case completedStatus:
		if theOrder.CompletedAt != nil || theOrder.ShippedAt == nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Println("8")
			return
		}
		theOrder.CompletedAt = &now
		fmt.Println("9")
	default:
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("10")
	}

	if err := h.Repo.Update(r.Context(), theOrder); err != nil {
		fmt.Println("11, err when update order, err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
	}

	if err := json.NewEncoder(w).Encode(theOrder); err != nil {
		fmt.Println("12, failed to marshal: err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

func (h *Order) DeleteById(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Delete an order by ID")
	idParam := chi.URLParam(r, "id")

	const base = 10
	const bitSize = 64

	orderID, err := strconv.ParseUint(idParam, base, bitSize)
	if err != nil {
		fmt.Println("2, parse int, err = ", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	fmt.Println("<><><><> orderID  ===> ", orderID)

	err = h.Repo.DeleteByID(r.Context(), orderID)
	fmt.Println("3")

	if errors.Is(err, order.ErrNotExisted) {
		fmt.Println("4, order not exist, err = ", err)
		w.WriteHeader(http.StatusNotFound)
		return

	} else if err != nil {
		fmt.Println("5, failed to find by id, err = ", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Println("<><><><> SUCCESS DELETE orderID  ===> ", orderID)
}
