package person

import (
	"fmt"
	"time"
)

type CreatePersonReq struct {
	PropertyID       string  `json:"propertyId" binding:"required"`
	FullName         string  `json:"fullName" binding:"required"`
	DateOfBirth      *string `json:"dateOfBirth"`
	Gender           string  `json:"gender" binding:"required"`
	IDCardNumber     *string `json:"idCardNumber"`
	Phone            *string `json:"phone"`
	IDCardIssueDate  *string `json:"idCardIssueDate"`
	IDCardIssuePlace *string `json:"idCardIssuePlace"`
	PermanentAddress *string `json:"permanentAddress"`
	Hometown         *string `json:"hometown"`
	Nationality      *string `json:"nationality"`
	Ethnicity        *string `json:"ethnicity"`
	Occupation       *string `json:"occupation"`
	Workplace        *string `json:"workplace"`
	IDCardFrontImage *string `json:"idCardFrontImage"`
	IDCardBackImage  *string `json:"idCardBackImage"`
	Note             *string `json:"note"`
}

type UpdatePersonReq struct {
	FullName         *string `json:"fullName"`
	DateOfBirth      *string `json:"dateOfBirth"`
	Gender           *string `json:"gender"`
	IDCardNumber     *string `json:"idCardNumber"`
	Phone            *string `json:"phone"`
	IDCardIssueDate  *string `json:"idCardIssueDate"`
	IDCardIssuePlace *string `json:"idCardIssuePlace"`
	PermanentAddress *string `json:"permanentAddress"`
	Hometown         *string `json:"hometown"`
	Nationality      *string `json:"nationality"`
	Ethnicity        *string `json:"ethnicity"`
	Occupation       *string `json:"occupation"`
	Workplace        *string `json:"workplace"`
	IDCardFrontImage *string `json:"idCardFrontImage"`
	IDCardBackImage  *string `json:"idCardBackImage"`
	Note             *string `json:"note"`
}

type PersonResp struct {
	ID               string  `json:"id"`
	PropertyID       string  `json:"propertyId"`
	FullName         string  `json:"fullName"`
	DateOfBirth      *string `json:"dateOfBirth"`
	Gender           string  `json:"gender"`
	IDCardNumber     *string `json:"idCardNumber"`
	Phone            *string `json:"phone"`
	IDCardIssueDate  *string `json:"idCardIssueDate"`
	IDCardIssuePlace *string `json:"idCardIssuePlace"`
	PermanentAddress *string `json:"permanentAddress"`
	Hometown         *string `json:"hometown"`
	Nationality      *string `json:"nationality"`
	Ethnicity        *string `json:"ethnicity"`
	Occupation       *string `json:"occupation"`
	Workplace        *string `json:"workplace"`
	IDCardFrontImage *string `json:"idCardFrontImage"`
	IDCardBackImage  *string `json:"idCardBackImage"`
	Note             *string `json:"note"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        string  `json:"updatedAt"`
}

var hcmZone = time.FixedZone("Asia/Ho_Chi_Minh", 7*3600)

func toResp(p Person) PersonResp {
	return PersonResp{
		ID:               uuidStr(p.ID.Bytes),
		PropertyID:       uuidStr(p.PropertyID.Bytes),
		FullName:         p.FullName,
		DateOfBirth:      p.DateOfBirth,
		Gender:           p.Gender,
		IDCardNumber:     p.IDCardNumber,
		Phone:            p.Phone,
		IDCardIssueDate:  p.IDCardIssueDate,
		IDCardIssuePlace: p.IDCardIssuePlace,
		PermanentAddress: p.PermanentAddress,
		Hometown:         p.Hometown,
		Nationality:      p.Nationality,
		Ethnicity:        p.Ethnicity,
		Occupation:       p.Occupation,
		Workplace:        p.Workplace,
		IDCardFrontImage: p.IDCardFrontImage,
		IDCardBackImage:  p.IDCardBackImage,
		Note:             p.Note,
		CreatedAt:        p.CreatedAt.Time.In(hcmZone).Format(time.RFC3339),
		UpdatedAt:        p.UpdatedAt.Time.In(hcmZone).Format(time.RFC3339),
	}
}

func uuidStr(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
