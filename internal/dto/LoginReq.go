package dto

type LoginReq struct {
	Account  string `json:"name"`
	Password string `json:"password"`
}
