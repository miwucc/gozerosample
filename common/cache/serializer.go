package cache

import (
	"encoding/json"
	"errors"
)

var (
	// ErrNotFound 缓存未命中错误
	ErrNotFound = errors.New("cache: key not found")

	// ErrNullValue 空值标记错误
	ErrNullValue = errors.New("cache: null value")
)

// 空值标记（用于防止缓存穿透）
const nullValue = "<<NULL>>"

// Serializer 序列化器接口
type Serializer interface {
	// Marshal 序列化对象为字节数组
	Marshal(v interface{}) ([]byte, error)

	// Unmarshal 反序列化字节数组为对象
	Unmarshal(data []byte, v interface{}) error
}

// JSONSerializer JSON 序列化器（默认实现）
type JSONSerializer struct{}

// NewJSONSerializer 创建 JSON 序列化器
func NewJSONSerializer() Serializer {
	return &JSONSerializer{}
}

// Marshal 序列化为 JSON
func (s *JSONSerializer) Marshal(v interface{}) ([]byte, error) {
	// 处理空值标记
	if v == nil {
		return []byte(nullValue), nil
	}
	return json.Marshal(v)
}

// Unmarshal 从 JSON 反序列化
func (s *JSONSerializer) Unmarshal(data []byte, v interface{}) error {
	// 检查是否为空值标记
	if string(data) == nullValue {
		return ErrNullValue
	}
	return json.Unmarshal(data, v)
}

// IsNullValue 判断是否为空值标记
func IsNullValue(data []byte) bool {
	return string(data) == nullValue
}
