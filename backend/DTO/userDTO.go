package DTO

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type MinimalUser struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"min=8"`
}
type MinimalCaptcha struct {
	Id     string `json:"captcha_id"`
	Answer string `json:"captcha_answer"`
}

type UserRegisterDTO struct {
	MinimalUser
	MinimalCaptcha
}
type UserLoginDTO struct {
	MinimalUser
	MinimalCaptcha
}

var (
	authSessName = "auth"
)

type UserAuthSessionDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func GetAuthSession(c *gin.Context) (auth *UserAuthSessionDTO) {
	s := sessions.Default(c)
	rawSess := s.Get(authSessName)

	if rawSess == nil {
		return nil
	}

	if auth, ok := rawSess.(UserAuthSessionDTO); ok {
		return &auth
	} else {
		return nil
	}
}
func (u *UserAuthSessionDTO) SetSession(c *gin.Context) (err error) {
	s := sessions.Default(c)
	s.Set(authSessName, *u)
	return s.Save()
}
