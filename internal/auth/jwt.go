package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Manager 负责管理jwt配置和密钥
type Manager struct {
	secret []byte        // 签发密钥
	issuer string        // 签发者
	ttl    time.Duration // token有效期
}

// Claims jwt中存储的信息
type Claims struct {
	jwt.RegisteredClaims
}

// NewManager 构造函数
func NewManager(
	secret string,
	issuer string,
	ttl time.Duration,
) (*Manager, error) {
	// 检验密钥长度
	if len([]byte(secret)) < 32 {
		return nil, errors.New("jwt secret must be least 32 bytes")
	}
	// 检查签发者
	if issuer == "" {
		return nil, errors.New("jwt issure cannot be empty")
	}
	// 检查有效时间
	if ttl <= 0 {
		return nil, errors.New("jwt expiration must be positive")
	}
	// 返回结果
	return &Manager{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    ttl,
	}, nil

}

// GenerateToken生成token
func (m *Manager) GenerateToken(userID uint64) (string, error) {
	now := time.Now()
	// 给claim赋值
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(userID, 10),
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	// 生成token
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)
	// 生成签名，即生成真正的jwt字符串
	tokenString, err := token.SignedString(m.secret)
	if err != nil {
		return "", err
	}
	return tokenString, nil

}

// ParseToken 验证token
func (m *Manager) ParseToken(tokenString string) (uint64, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			// 限制签名算法
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			// 返回密钥
			return m.secret, nil
		},
		// 验证签发者
		jwt.WithIssuer(m.issuer),
		// 要求过期时间声明
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid token")
	}
	// 解析用户id
	userID, err := strconv.ParseUint(
		claims.Subject,
		10,
		64,
	)
	if err != nil || userID == 0 {
		return 0, errors.New("invalid user ID")
	}
	return userID, nil
}

// TTL 返回持续时间
func (m *Manager) TTL() time.Duration {
	return m.ttl
}
