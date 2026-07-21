package errorx

import "fmt"

// 错误码定义（对齐Java项目的错误体系）
const (
	CodeSuccess     = 200  // 成功
	CodeFailed      = 0    // 通用失败
	CodeBadRequest  = 400  // 请求参数错误
	CodeUnauthorized = 401 // 未认证
	CodeForbidden   = 403  // 无权限
	CodeNotFound    = 404  // 资源不存在
	CodeInternal    = 500  // 服务器内部错误
)

// CommonError 通用业务错误
type CommonError struct {
	Code    int
	Message string
}

func (e *CommonError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func NewCommonError(code int, msg string) *CommonError {
	return &CommonError{Code: code, Message: msg}
}

// BadRequestError 请求参数错误
type BadRequestError struct {
	Message string
}

func (e *BadRequestError) Error() string {
	return e.Message
}

func NewBadRequestError(msg string) *BadRequestError {
	return &BadRequestError{Message: msg}
}

// UnauthorizedError 未认证错误
type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string {
	return e.Message
}

func NewUnauthorizedError(msg string) *UnauthorizedError {
	return &UnauthorizedError{Message: msg}
}

// ForbiddenError 无权限错误
type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return e.Message
}

func NewForbiddenError(msg string) *ForbiddenError {
	return &ForbiddenError{Message: msg}
}

// NotFoundError 资源未找到
type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

func NewNotFoundError(msg string) *NotFoundError {
	return &NotFoundError{Message: msg}
}

// GetErrorCode 获取错误码
func GetErrorCode(err error) int {
	switch err.(type) {
	case *CommonError:
		return err.(*CommonError).Code
	case *BadRequestError:
		return CodeBadRequest
	case *UnauthorizedError:
		return CodeUnauthorized
	case *ForbiddenError:
		return CodeForbidden
	case *NotFoundError:
		return CodeNotFound
	default:
		return CodeInternal
	}
}

// GetErrorMessage 获取错误消息
func GetErrorMessage(err error) string {
	switch e := err.(type) {
	case *CommonError:
		return e.Message
	case *BadRequestError:
		return e.Message
	case *UnauthorizedError:
		return e.Message
	case *ForbiddenError:
		return e.Message
	case *NotFoundError:
		return e.Message
	default:
		return err.Error()
	}
}
