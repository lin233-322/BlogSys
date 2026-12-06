package user

import (
	"blogsys/internal/middleware"
	"blogsys/internal/response"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 负责http请求处理和响应

// Handler Handler结构体
type Handler struct {
	src *Service
}

// NewHandler 构造函数
func NewHandler(src *Service) *Handler {
	return &Handler{src: src}
}

// Register 注册用户
func (h *Handler) Register(c *gin.Context) {
	// 定义请求对象
	var req RegisterRequest

	// 参数解析校验
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("register shouldbindjson failed", "error:", err)
		response.Fail(
			c,
			http.StatusBadRequest,
			response.CodeBindFailed,
			response.CodeMsg[response.CodeBindFailed],
		)
		return
	}
	// 实现注册业务
	result, err := h.src.Register(req)
	// 错误处理
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			response.Fail(c, 400, response.CodeInvalidParam, response.CodeMsg[response.CodeInvalidParam])
		case errors.Is(err, ErrUsernameTaken):
			response.Fail(c, 400, response.CodeNameExists, response.CodeMsg[response.CodeNameExists])
		case errors.Is(err, ErrEmailTaken):
			response.Fail(c, 400, response.CodeEmailExists, response.CodeMsg[response.CodeEmailExists])
		default:
			slog.Error("register failed", "error:", err)
			response.Fail(c, 500, response.CodeInternalError, response.CodeMsg[response.CodeInternalError])
		}
		return

	}
	// 返回结果
	response.Created(c, result)

}

// Login 登录业务
func (h *Handler) Login(c *gin.Context) {
	// 定义请求对象
	var req LoginRequest
	// 参数校验
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("Login shouldbindjson failed", "error", err)
		response.Fail(
			c,
			http.StatusBadRequest,
			response.CodeBindFailed,
			response.CodeMsg[response.CodeBindFailed],
		)
		return
	}
	// 实现登录业务
	resp, err := h.src.Login(req)
	// 错误处理
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			response.Fail(
				c,
				http.StatusUnauthorized,
				response.CodeUnauthorized,
				"邮箱或密码错误",
			)
		default:
			slog.Error("login failed", "error", err)
			response.Fail(
				c,
				http.StatusInternalServerError,
				response.CodeInternalError,
				response.CodeMsg[response.CodeInternalError],
			)
		}
		return
	}
	// 返回结果
	response.Success(c, resp)
}

// UpdateProfile 更新用户信息
func (h *Handler) UpdateProfile(c *gin.Context) {
	// 声明结构体
	var upreq UpdateRequest

	// 参数获取
	if err := c.ShouldBindJSON(&upreq); err != nil {
		slog.Error("update shouidbind failed", "error", err)
		response.Fail(
			c,
			http.StatusBadRequest,
			response.CodeBindFailed,
			response.CodeMsg[response.CodeBindFailed],
		)
		return
	}

	// uid获取
	uid, ok := middleware.GetCurrentUserID(c)
	if !ok {
		slog.Error("get current userid failed")
		response.Fail(
			c,
			http.StatusBadRequest,
			response.CodeInvalidParam,
			response.CodeMsg[response.CodeInvalidParam],
		)
		return
	}

	// 调用业务处理
	err := h.src.UpdateProfile(uint(uid), upreq.ID, upreq.Username, upreq.Email, upreq.Phone, upreq.Gender)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRequest):
			slog.Error("permission denied", "error", err)
			response.Fail(
				c,
				http.StatusForbidden,
				response.CodePermissionDenied,
				response.CodeMsg[response.CodePermissionDenied],
			)
			return
		default:
			slog.Error("updateprofile failed", "error", err)
			response.Fail(
				c,
				http.StatusInternalServerError,
				response.CodeInternalError,
				response.CodeMsg[response.CodeInternalError],
			)
			return
		}

	}
	// 成功响应
	resp := UpdateResponse{
		ID:       upreq.ID,
		Username: upreq.Username,
		Email:    upreq.Email,
		Phone:    upreq.Phone,
		Gender:   upreq.Gender,
	}
	response.Success(c, resp)
}
