package dto

// Login Request
type LoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 指定表名
func (LoginRequest) TableName() string {
	return "userInfo"
}

// Register Request
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register Response
type RegisterResponse struct {
	Account  string `json:"account"`
	Username string `json:"username"`
}
