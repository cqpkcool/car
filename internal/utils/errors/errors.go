package errors

import "errors"

// 定义错误类型
var (
    UnauthorizedError = errors.New("未授权的访问")
    ForbiddenError    = errors.New("禁止访问")
    NotFoundError     = errors.New("资源不存在")
    ServerError       = errors.New("服务器内部错误")
) 