package handler

import (
	"context"

	equivalentexchangev1 "github.com/koba-masa/equivalent_exchange_v2/api/gen/equivalentexchange/v1"
)

type HealthService struct{}

func (HealthService) Check(context.Context, *equivalentexchangev1.CheckRequest) (*equivalentexchangev1.CheckResponse, error) {
	return &equivalentexchangev1.CheckResponse{Status: "ok"}, nil
}
