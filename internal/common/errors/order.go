package errors

import stderrors "errors"

var (
	ErrOrderNotFound   = stderrors.New("order not found")
	ErrOrderCompleted  = stderrors.New("order already completed")
	ErrProductNotFound = stderrors.New("product not found")
)
