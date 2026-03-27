package errors

import stderrors "errors"

var ErrOrderAlreadyCompleted = stderrors.New("order already completed")
