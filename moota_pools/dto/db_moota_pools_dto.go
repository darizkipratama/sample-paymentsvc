package dto

type NewMootaPoolRequest struct {
	Date         string `json:"date" validate:"required"`
	MutationId   string `json:"mutasi_id"`
	Amount       string `json:"amount"`
	Types        string `json:"type"`
	Token        string `json:"module"`
	Descriptions string `json:"description"`
}
