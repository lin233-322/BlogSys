package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 自定义状态码 int
const (
	// 成功
	CodeSuccess = 0
	CodeCreate  = 1
	// 客户端错误
	CodeInvalidParam    = 10001
	CodeBindFailed      = 10002
	CodeDuplicateSubmit = 10003
	CodeNameExists      = 10004
	CodeEmailExists     = 10005

	// 认证与权限类
	CodeUnauthorized     = 20001
	CodeInvalidToken     = 20002
	CodePermissionDenied = 20003
	// 业务与资源类
	CodeNotFound      = 30001
	CodeStateConflict = 30002
	// 服务端与第三方依赖
	CodeInternalError   = 50001
	CodeUpstreamError   = 50002
	CodeTooManyRequests = 50003
)

// 自定义状态码的message
var CodeMsg = map[int]string{
	CodeSuccess:         "success",
	CodeCreate:          "created",
	CodeInvalidParam:    "invalid parameters",
	CodeBindFailed:      "malformed request body",
	CodeDuplicateSubmit: "duplicate request",
	CodeNameExists:      "username already exists",
	CodeEmailExists:     "email already exists",

	CodeUnauthorized:     "unauthorized",
	CodeInvalidToken:     "token is invalid or expired",
	CodePermissionDenied: "permission denied",
	CodeNotFound:         "resource not found",
	CodeStateConflict:    "resource state conflict",
	CodeInternalError:    "internal server error",
	CodeUpstreamError:    "upstream service error",
	CodeTooManyRequests:  "too many requests",
}

// 统一响应，负责响应内容的统一

// Response 统一响应结构体，返回状态码，信息以及数据
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: CodeMsg[CodeSuccess],
		Data:    data,
	})
}

// Fail 失败响应
func Fail(c *gin.Context, status int, code int, data interface{}) {
	c.JSON(status, Response{
		Code:    code,
		Message: CodeMsg[code],
		Data:    data,
	})
}

// Created 创建...成功响应
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Code: CodeCreate,
		Data: data,
	})
}

// unauthorized 未认证的响应
func Unauthorized(c *gin.Context, data interface{}) {
	c.JSON(http.StatusUnauthorized, Response{
		Code: CodeUnauthorized,
		Data: data,
	})
}
