// Package jwtauth 对齐 Java 原项目的 JWT 方案：
//   - RS256 非对称签名
//   - payload 中使用 "user" 字段保存 LoginUser（userId/roleId/rememberMe）
//   - auth 服务通过 /jwks 暴露公钥（Base64(x509 DER)）
//   - 网关校验 token 后注入 user-info / token-info 请求头
package jwtauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	PayloadUserKey = "user"
	PayloadJtiKey  = "jti"
	Algorithm      = "RS256"

	UserHeader  = "user-info"
	TokenHeader = "token-info"
	AuthHeader  = "authorization"

	RedisJtiKeyPrefix = "jwt:uid:"
)

// LoginUser 对齐 Java 的 LoginUserDTO
type LoginUser struct {
	UserId     int64 `json:"userId"`
	RoleId     int64 `json:"roleId"`
	RememberMe bool  `json:"rememberMe"`
}

// LoadOrCreateKeyPair 从文件加载 RSA 私钥，不存在则生成并持久化
func LoadOrCreateKeyPair(path string) (*rsa.PrivateKey, error) {
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			if block, _ := pem.Decode(data); block != nil {
				if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
					return key, nil
				}
				if keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
					if key, ok := keyAny.(*rsa.PrivateKey); ok {
						return key, nil
					}
				}
			}
		}
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	if path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return key, nil
		}
		der := x509.MarshalPKCS1PrivateKey(key)
		pemData := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der})
		_ = os.WriteFile(path, pemData, 0o600)
	}
	return key, nil
}

// CreateToken 生成 RS256 access token
func CreateToken(key *rsa.PrivateKey, user LoginUser, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		PayloadUserKey: user,
		"exp":          time.Now().Add(ttl).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(key)
}

// PublicKeyBase64 返回 Base64(x509 DER)，与 Java JwkController 一致
func PublicKeyBase64(pub *rsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

// ParsePublicKeyBase64 解析 Base64(x509 DER) 公钥
func ParsePublicKeyBase64(s string) (*rsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	pubAny, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	pub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an rsa public key")
	}
	return pub, nil
}

// ParseToken 校验并解析 token，取出 user payload
func ParseToken(pub *rsa.PublicKey, tokenStr string) (*LoginUser, error) {
	var user *LoginUser
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return pub, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	raw, ok := claims[PayloadUserKey]
	if !ok || raw == nil {
		return nil, errors.New("invalid token payload")
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("invalid token payload")
	}
	return user, nil
}
