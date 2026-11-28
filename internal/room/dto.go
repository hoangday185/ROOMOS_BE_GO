package room

import "fmt"

type CreateRoomReq struct {
	PropertyID    string   `json:"propertyId" binding:"required"`
	RoomNumber    string   `json:"roomNumber" binding:"required"`
	Floor         *int     `json:"floor"`
	RoomType      *string  `json:"roomType"`
	BaseRentPrice int      `json:"baseRentPrice" binding:"required,min=0"`
	Area          float64  `json:"area" binding:"required,min=0"`
	MaxOccupants  int      `json:"maxOccupants" binding:"required,min=1"`
}

type UpdateRoomReq struct {
	RoomNumber    *string  `json:"roomNumber"`
	Floor         *int     `json:"floor"`
	RoomType      *string  `json:"roomType"`
	BaseRentPrice *int     `json:"baseRentPrice"`
	Area          *float64 `json:"area"`
	MaxOccupants  *int     `json:"maxOccupants"`
	Note          *string  `json:"note"`
	DisplayOrder  *int     `json:"displayOrder"`
}

type MaintenanceReq struct {
	IsUnderMaintenance bool `json:"isUnderMaintenance"`
}

type RoomResp struct {
	ID                 string   `json:"id"`
	PropertyID         string   `json:"propertyId"`
	RoomNumber         string   `json:"roomNumber"`
	Floor              *int     `json:"floor"`
	RoomType           *string  `json:"roomType"`
	BaseRentPrice      int      `json:"baseRentPrice"`
	Area               float64  `json:"area"`
	MaxOccupants       int      `json:"maxOccupants"`
	RentalStatus       string   `json:"rentalStatus"`
	IsUnderMaintenance bool     `json:"isUnderMaintenance"`
	DisplayOrder       *int     `json:"displayOrder"`
	Note               *string  `json:"note"`
	ActiveContractID   *string  `json:"activeContractId"`
}

func toResp(rm Room) RoomResp {
	return RoomResp{
		ID:                 uuidStr(rm.ID.Bytes),
		PropertyID:         uuidStr(rm.PropertyID.Bytes),
		RoomNumber:         rm.RoomNumber,
		Floor:              rm.Floor,
		RoomType:           rm.RoomType,
		BaseRentPrice:      rm.BaseRentPrice,
		Area:               rm.Area,
		MaxOccupants:       rm.MaxOccupants,
		RentalStatus:       rm.RentalStatus,
		IsUnderMaintenance: rm.IsUnderMaintenance,
		DisplayOrder:       rm.DisplayOrder,
		Note:               rm.Note,
	}
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
