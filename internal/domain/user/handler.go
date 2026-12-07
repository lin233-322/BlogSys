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

// GetProfile 获取用户id
func (h *Handler) GetProfile(c *gin.Context) {
	// 获取jwt中的用户id
	uid, ok := middleware.GetCurrentUserID(c)

	if !ok {
		response.Fail(
			c,
			http.StatusUnauthorized,
			response.CodeUnauthorized,
			response.CodeMsg[response.CodeUnauthorized],
		)
		return
	}
	// 调用service
	result, err := h.src.GetProfile(uid)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.Fail(
				c,
				http.StatusNotFound,
				response.CodeNotFound,
				response.CodeMsg[response.CodeNotFound],
			)
			return
		}
		slog.Error("get profile failed", "error", err)
		response.Fail(
			c,
			http.StatusInternalServerError,
			response.CodeInternalError,
			response.CodeMsg[response.CodeInternalError],
		)
		return
	}

	// 返回结果
	response.Success(c, result)
}

// UpdateProfile 更新用户信息
func (h *Handler) UpdateProfile(c *gin.Context) {
	// 获取当前用户id
	uid, ok := middleware.GetCurrentUserID(c)

	if !ok {
		response.Fail(
			c,
			http.StatusUnauthorized,
			response.CodeUnauthorized,
			response.CodeMsg[response.CodeUnauthorized],
		)
		return
	}

	// 获取传入的参数
	var req UpdateProfilrRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c,
			http.StatusBadRequest,
			response.CodeBindFailed,
			response.CodeMsg[response.CodeBindFailed],
		)
		return
	}
	// 调用service
	result, err := h.src.UpdateProfile(uid, req)

	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, response.CodeMsg[response.CodeNotFound])
		case errors.Is(err, ErrUsernameTaken):
			response.Fail(c, http.StatusConflict, response.CodeNameExists, response.CodeMsg[response.CodeNameExists])
		case errors.Is(err, ErrEmailTaken):
			response.Fail(c, http.StatusConflict, response.CodeEmailExists, response.CodeMsg[response.CodeEmailExists])
		case errors.Is(err, ErrNoUpdates):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, response.CodeMsg[response.CodeInvalidParam])
		case errors.Is(err, ErrNoUpdates):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, response.CodeMsg[response.CodeInvalidParam])
		default:
			slog.Error("update profile failed", "error", err)
			response.Fail(c, http.StatusInternalServerError, response.CodeInternalError, response.CodeMsg[response.CodeInternalError])
		}
		return
	}
	// 返回信息
	response.Success(c, result)
}
