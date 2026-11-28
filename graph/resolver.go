package graph

import (
	"github.com/roomos/api/internal/invoice"
	"github.com/roomos/api/internal/property"
)

type Resolver struct {
	PropertySvc *property.Service
	InvoiceSvc  *invoice.Service
}
