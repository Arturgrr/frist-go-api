package api

import (
	"http-go/internal/jsonutils"
	project "http-go/internal/use-case/product"
	"net/http"

	"github.com/google/uuid"
)

func (api *API) handleCreateProducts(w http.ResponseWriter, r *http.Request) {
	data, problems, err := jsonutils.DecodeValidJson[project.CreateProductReq](r)
	if err != nil {
		status := http.StatusUnprocessableEntity
		if problems != nil {
			if _, hasBody := problems["body"]; hasBody {
				status = http.StatusBadRequest
			}
		}
		_ = jsonutils.EncodeJson(w, r, status, problems)
	}

	userID, ok := api.Sessions.Get(r.Context(), "AuthenticatedUserId").(uuid.UUID)
	if !ok {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "unexpected error, try again later",
		})
	}

	id, err := api.ProductService.CreateProduct(r.Context(), userID, data.ProductName, data.Description, data.Baseprice, data.AuctionEnd)
	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "failed to create product auction, try again later",
		})
	}

	jsonutils.EncodeJson(w, r, http.StatusCreated, map[string]any{
		"message": "product created successfully",
		"product_id": id,
	})
}
