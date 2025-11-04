package project

import (
	"context"
	"http-go/internal/validator"
	"time"
)

type CreateProductReq struct {
	ProductName string    `json:"product_name"`
	Description string    `json:"description"`
	Baseprice   float64   `json:"baseprice"`
	AuctionEnd  time.Time `json:"auction_end"`
}

const minAuctionDuration = 2 * time.Hour

func (req CreateProductReq) Valid(ctx context.Context) validator.Evaluator {
	var eval validator.Evaluator

	eval.CheckField(validator.NotBlank(req.ProductName), "product_name", "this field must be not blank")
	eval.CheckField(validator.NotBlank(req.Description), "description", "this field must be not blank")
	eval.CheckField(validator.MinChars(req.Description, 10) && validator.MaxChars(req.Description, 255), "description", "this field must have a lenght between 10 and 255")
	eval.CheckField(req.Baseprice > 0, "base_price", "this field must be greather than 0")
	eval.CheckField(time.Until(req.AuctionEnd)>= minAuctionDuration, "auction_end", "must be at least 2 hours duration")

	return eval
}