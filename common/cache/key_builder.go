package cache

import (
	"fmt"
	"strings"
)

// KeyBuilder 缓存键生成器
// 用于生成规范化的缓存键，支持前缀和分隔符配置
type KeyBuilder struct {
	prefix    string // 键前缀（如 "ordercenter"）
	separator string // 分隔符（默认为 ":"）
}

// NewKeyBuilder 创建键生成器
// prefix: 键前缀，用于命名空间隔离
func NewKeyBuilder(prefix string) *KeyBuilder {
	return &KeyBuilder{
		prefix:    prefix,
		separator: ":",
	}
}

// Build 生成缓存键
// parts: 键的各个部分，会自动转换为字符串并用分隔符连接
// 示例: Build("order", "detail", 123) -> "ordercenter:order:detail:123"
func (kb *KeyBuilder) Build(parts ...interface{}) string {
	var builder strings.Builder

	// 添加前缀
	if kb.prefix != "" {
		builder.WriteString(kb.prefix)
		builder.WriteString(kb.separator)
	}

	// 拼接各部分
	for i, part := range parts {
		if i > 0 {
			builder.WriteString(kb.separator)
		}
		builder.WriteString(fmt.Sprintf("%v", part))
	}

	return builder.String()
}

// BuildWithPrefix 使用自定义前缀生成键
// customPrefix: 自定义前缀（会覆盖默认前缀）
// parts: 键的各个部分
func (kb *KeyBuilder) BuildWithPrefix(customPrefix string, parts ...interface{}) string {
	var builder strings.Builder

	builder.WriteString(customPrefix)
	builder.WriteString(kb.separator)

	for i, part := range parts {
		if i > 0 {
			builder.WriteString(kb.separator)
		}
		builder.WriteString(fmt.Sprintf("%v", part))
	}

	return builder.String()
}

// GetPrefix 获取当前前缀
func (kb *KeyBuilder) GetPrefix() string {
	return kb.prefix
}

// SetSeparator 设置分隔符
func (kb *KeyBuilder) SetSeparator(sep string) {
	kb.separator = sep
}
