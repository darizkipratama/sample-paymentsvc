package dto

type NewMootaPoolRequest struct {
	Date         string `json:"date" validate:"required"`
	MutationId   string `json:"mutation_id"`
	Amount       uint   `json:"amount"`
	Types        string `json:"type"`
	Token        string `json:"token"`
	Descriptions string `json:"description"`
}
