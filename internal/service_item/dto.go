package service_item

import "fmt"

type CreateServiceItemReq struct {
	PropertyID   string `json:"propertyId" binding:"required"`
	Name         string `json:"name" binding:"required"`
	DefaultPrice int    `json:"defaultPrice" binding:"min=0"`
	ChargeType   string `json:"chargeType" binding:"required"`
}

type UpdateServiceItemReq struct {
	Name         *string `json:"name"`
	DefaultPrice *int    `json:"defaultPrice"`
	ChargeType   *string `json:"chargeType"`
	IsActive     *bool   `json:"isActive"`
}

type ServiceItemResp struct {
	ID           string `json:"id"`
	PropertyID   string `json:"propertyId"`
	Name         string `json:"name"`
	DefaultPrice int    `json:"defaultPrice"`
	ChargeType   string `json:"chargeType"`
	IsActive     bool   `json:"isActive"`
}

func toResp(si ServiceItem) ServiceItemResp {
	return ServiceItemResp{
		ID:           uuidStr(si.ID.Bytes),
		PropertyID:   uuidStr(si.PropertyID.Bytes),
		Name:         si.Name,
		DefaultPrice: si.DefaultPrice,
		ChargeType:   si.ChargeType,
		IsActive:     si.IsActive,
	}
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
