package response

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"super_admin/internal/platform/apperror"
	"super_admin/internal/platform/logging"
	"super_admin/internal/platform/timefmt"
)

// Envelope 是所有 API 的统一响应包裹结构。
type Envelope struct {
	// Code 表示统一业务响应码，成功固定为 200，失败时返回约定错误码。
	Code int `json:"code"`
	// Message 表示当前请求处理结果的中文说明。
	Message string `json:"message"`
	// Data 表示业务数据载荷，无数据时统一返回 null。
	Data any `json:"data"`
	// Timestamp 表示响应生成时的 Unix 毫秒时间戳。
	Timestamp int64 `json:"timestamp"`
}

// PageData 是后台分页列表场景下的统一数据结构。
type PageData struct {
	// List 表示当前页的数据列表。
	List any `json:"list"`
	// Total 表示满足查询条件的总记录数。
	Total int `json:"total"`
	// PageNum 表示当前页码，从 1 开始计数。
	PageNum int `json:"pageNum"`
	// PageSize 表示当前页返回的记录条数。
	PageSize int `json:"pageSize"`
	// Pages 表示按照当前分页大小计算得到的总页数。
	Pages int `json:"pages"`
}

// OK 返回统一成功响应，列表数据会自动包装为分页结构。
func OK(c *gin.Context, data any) {
	if isListPayload(data) {
		listSize := listLength(data)
		Page(c, data, listSize, 1, listSize)
		return
	}

	write(c, http.StatusOK, apperror.CodeSuccess, "请求成功", normalizeData(data))
}

// Created 返回创建成功响应，响应协议仍统一为通用成功结构。
func Created(c *gin.Context, data any) {
	write(c, http.StatusOK, apperror.CodeSuccess, "请求成功", normalizeData(data))
}

// Page 返回统一分页响应，适用于后台管理高频列表接口。
func Page(c *gin.Context, list any, total, pageNum, pageSize int) {
	write(c, http.StatusOK, apperror.CodeSuccess, "查询成功", PageData{
		List:     normalizeData(list),
		Total:    total,
		PageNum:  normalizePageNum(pageNum),
		PageSize: normalizePageSize(pageSize, total),
		Pages:    calcPages(total, pageSize),
	})
}

// Fail 统一序列化业务错误，保证错误格式稳定。
func Fail(c *gin.Context, err error) {
	appErr, ok := err.(*apperror.AppError)
	if !ok {
		appErr = apperror.Internal().WithCause(err)
	}

	logger := logging.FromContext(c)
	if appErr.HTTPStatus >= http.StatusInternalServerError {
		fields := []zap.Field{
			zap.Int("status", appErr.HTTPStatus),
			zap.Int("code", appErr.Code),
			zap.String("message", appErr.Message),
		}
		if appErr.Cause != nil {
			fields = append(fields, zap.Error(appErr.Cause))
		}
		logger.Error("http request failed", fields...)
	} else {
		logger.Warn(
			"http request rejected",
			zap.Int("status", appErr.HTTPStatus),
			zap.Int("code", appErr.Code),
			zap.String("message", appErr.Message),
		)
	}

	write(c, appErr.HTTPStatus, appErr.Code, appErr.Message, nil)
}

// write 负责输出统一协议的 JSON 响应体。
func write(c *gin.Context, httpStatus, code int, message string, data any) {
	c.JSON(httpStatus, Envelope{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: timefmt.NowMilli(),
	})
}

// normalizeData 统一把 map 类型的返回字段转换为小驼峰风格。
func normalizeData(data any) any {
	return normalizeValue(reflect.ValueOf(data))
}

// normalizeValue 递归处理 map、切片与指针，保证输出字段风格统一。
func normalizeValue(value reflect.Value) any {
	if !value.IsValid() {
		return nil
	}

	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		if value.IsNil() {
			return nil
		}
		return normalizeValue(value.Elem())
	case reflect.Map:
		if value.Type().Key().Kind() != reflect.String {
			return value.Interface()
		}

		result := make(map[string]any, value.Len())
		iter := value.MapRange()
		for iter.Next() {
			result[toLowerCamel(iter.Key().String())] = normalizeValue(iter.Value())
		}
		return result
	case reflect.Slice, reflect.Array:
		if value.Kind() == reflect.Slice && value.Type().Elem().Kind() == reflect.Uint8 {
			return value.Interface()
		}

		result := make([]any, 0, value.Len())
		for index := 0; index < value.Len(); index++ {
			result = append(result, normalizeValue(value.Index(index)))
		}
		return result
	default:
		return value.Interface()
	}
}

// isListPayload 判断当前数据是否属于列表响应。
func isListPayload(data any) bool {
	value := reflect.ValueOf(data)
	if !value.IsValid() {
		return false
	}

	for value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return false
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return false
	}

	return !(value.Kind() == reflect.Slice && value.Type().Elem().Kind() == reflect.Uint8)
}

// listLength 返回列表数据的元素个数。
func listLength(data any) int {
	value := reflect.ValueOf(data)
	for value.IsValid() && (value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer) {
		if value.IsNil() {
			return 0
		}
		value = value.Elem()
	}

	if !value.IsValid() {
		return 0
	}

	return value.Len()
}

// normalizePageNum 确保页码最小为 1。
func normalizePageNum(pageNum int) int {
	if pageNum <= 0 {
		return 1
	}

	return pageNum
}

// normalizePageSize 确保分页大小在自动分页场景下仍然可读。
func normalizePageSize(pageSize, total int) int {
	if pageSize > 0 {
		return pageSize
	}
	if total > 0 {
		return total
	}

	return 0
}

// calcPages 根据总记录数与分页大小计算总页数。
func calcPages(total, pageSize int) int {
	if total <= 0 {
		return 0
	}

	normalizedPageSize := normalizePageSize(pageSize, total)
	if normalizedPageSize <= 0 {
		return 0
	}

	return (total + normalizedPageSize - 1) / normalizedPageSize
}

// toLowerCamel 把下划线命名转换为小驼峰命名。
func toLowerCamel(value string) string {
	if !strings.Contains(value, "_") {
		return value
	}

	parts := strings.Split(value, "_")
	result := ""
	for index, part := range parts {
		if part == "" {
			continue
		}

		lower := strings.ToLower(part)
		if index == 0 {
			result += lower
			continue
		}

		result += strings.ToUpper(lower[:1]) + lower[1:]
	}

	return result
}
