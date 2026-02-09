package dto
type CreateEnterpriseRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

type EnterpriseResponse struct {
	ID string `json:"id" bson:"_id,omitempty"`
	Email string `json:"email"`
	ActiveMembership bool `json:"active_membership"`
}

type LoginRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}