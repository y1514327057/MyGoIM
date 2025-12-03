package dto

// 登录请求体
type LoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 指定表名
func (LoginRequest) TableName() string {
	return "userInfo"
}

// 注册请求体
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterResponse struct {
	Account  string `json:"account"`
	Username string `json:"username"`
}
