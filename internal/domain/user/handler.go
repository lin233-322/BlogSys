package user

import (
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
