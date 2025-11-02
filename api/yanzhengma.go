package api

import (
	"realWorld/utils"

	"github.com/gin-gonic/gin"
)

func Getyanzhengma(c *gin.Context)  {
	createyanzhengma := utils.Createyanzhengma()


	// todo 存储到对应的 resdis

	//q1 如何确定该存储的值或者验证码就是该用户的
	// q2 如何做到一个用户一个验证码


	resp key
}
