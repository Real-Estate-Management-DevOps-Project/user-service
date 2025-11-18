package dto

type UserClaims struct {
	Sub      string `json:"sub"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Name     string `json:"name"`
}
