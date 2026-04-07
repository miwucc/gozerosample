// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/logx"
	"gozerosample/api/usercenter/internal/svc"
	"gozerosample/api/usercenter/internal/types"
)

type Spec6LogDemoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSpec6LogDemoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Spec6LogDemoLogic {
	return &Spec6LogDemoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/*
*
这段代码演示了多种日志记录功能：
参数处理：设置重复次数默认值和睡眠时长
用户鉴权：从上下文获取用户 ID
数据脱敏：对敏感信息（手机、邮箱、密码）进行掩码处理
日志记录：演示普通日志、结构化日志、错误日志的打印
限流日志：使用 LessLogger 防止日志刷屏
慢调用监控：记录超过阈值的慢请求
*/
func (l *Spec6LogDemoLogic) Spec6LogDemo(req *types.Spec6LogDemoReq) (resp *types.Spec6LogDemoResp, err error) {
	// 处理重复次数参数，设置默认值为 3
	repeat := req.Repeat
	if repeat <= 0 {
		repeat = 3
	}
	// 处理睡眠时长参数，确保非负
	sleepMs := req.SleepMs
	if sleepMs < 0 {
		sleepMs = 0
	}

	// 从上下文获取用户 ID 进行鉴权
	userID, err := jwtUserIDFromContext(l.ctx)
	if err != nil {
		return nil, err
	}

	// 构建用户资料对象并去除首尾空格
	profile := spec6Profile{
		Name:   strings.TrimSpace(req.Name),
		Phone:  strings.TrimSpace(req.Phone),
		Email:  strings.TrimSpace(req.Email),
		Secret: strings.TrimSpace(req.Secret),
	}
	// 对敏感信息（手机、邮箱、密码）进行脱敏处理
	//. (spec6Profile) 用于将接口类型的返回值any “还原”为具体的 spec6Profile 类型，相当于强制转型，以便后续代码能直接访问 masked.Phone 等字段。
	masked := profile.MaskSensitive().(spec6Profile)

	// 给当前上下文添加字段（规格、用户 ID、姓名）的日志上下文
	ctx := logx.ContextWithFields(
		l.ctx,
		logx.Field("spec", "spec6"),
		logx.Field("userId", userID),
		logx.Field("name", profile.Name),
	)
	ctxLogger := logx.WithContext(ctx)

	// 演示普通日志打印 (logx 和 logc)
	ctxLogger.Info("spec6 logx plain message")
	logc.Info(ctx, "spec6 logc plain message")

	// 演示结构化日志打印，包含完整资料和脱敏后的敏感信息
	ctxLogger.Infow("spec6 logx structured payload",
		logx.Field("profile", profile),
		logx.Field("maskedPhone", masked.Phone),
		logx.Field("maskedEmail", masked.Email),
		logx.Field("repeat", repeat),
	)
	logc.Infow(ctx, "spec6 logc structured payload",
		logc.Field("profile", profile),
		logc.Field("maskedPhone", masked.Phone),
		logc.Field("maskedEmail", masked.Email),
		logc.Field("repeat", repeat),
	)

	/*
		虽然 ctxLogger 内部也装载了 context，但 logx 倾向于面向对象风格（先绑定后使用），而 logc 倾向于函数式风格（每次调用显式传参）。在功能上，只要 ctx 相同且配置一致，两者输出的日志内容（字段）通常是一致的。
	*/

	// 如果请求要求触发错误，则演示错误日志打印
	if req.EmitError {
		ctxLogger.Errorw("spec6 logx error sample",
			logx.Field("profile", profile),
			logx.Field("maskedSecret", masked.Secret),
		)
		logc.Errorw(ctx, "spec6 logc error sample",
			logc.Field("profile", profile),
			logc.Field("maskedSecret", masked.Secret),
		)
	}

	// NewLessLogger 限流日志，只会在给定时间窗口内打印一次，适合防止打印刷屏。一般用在循环中
	lessLogger := logx.NewLessLogger(1000)
	for i := int64(0); i < repeat; i++ {
		lessLogger.Errorf("spec6 less logger sample name=%s maskedPhone=%s maskedEmail=%s",
			profile.Name, masked.Phone, masked.Email)
	}

	// 模拟慢调用并记录慢日志
	if sleepMs > 0 {
		time.Sleep(time.Duration(sleepMs) * time.Millisecond)
		//预设耗时阈值打印
		ctxLogger.WithDuration(time.Duration(sleepMs)*time.Millisecond).Slowf(
			"spec6 logx slow path sleepMs=%d", sleepMs,
		)
		logc.Slowf(ctx, "spec6 logc slow path sleepMs=%d", sleepMs)
	}

	// 返回响应结果
	return &types.Spec6LogDemoResp{
		Message:     fmt.Sprintf("spec6 log demo done, repeat=%d", repeat),
		UserId:      userID,
		MaskedPhone: masked.Phone,
		MaskedEmail: masked.Email,
		Repeat:      repeat,
	}, nil
}

type spec6Profile struct {
	Name   string
	Phone  string
	Email  string
	Secret string
}

/*
*
实现 MaskSensitie 接口来脱敏
*/
func (p spec6Profile) MaskSensitive() any {
	return spec6Profile{
		Name:   p.Name,
		Phone:  maskPhone(p.Phone),
		Email:  maskEmail(p.Email),
		Secret: maskSecret(p.Secret),
	}
}

func jwtUserIDFromContext(ctx context.Context) (int64, error) {
	val := ctx.Value("userId")
	if val == nil {
		return 0, fmt.Errorf("jwt userId claim missing")
	}

	switch v := val.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case json.Number:
		id, err := v.Int64()
		if err != nil {
			return 0, fmt.Errorf("invalid jwt userId claim: %w", err)
		}
		return id, nil
	case string:
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid jwt userId claim: %w", err)
		}
		return id, nil
	default:
		return 0, fmt.Errorf("unsupported jwt userId claim type: %T", val)
	}
}

func maskPhone(v string) string {
	if len(v) < 7 {
		if v == "" {
			return ""
		}
		return "***"
	}
	return v[:3] + "****" + v[len(v)-4:]
}

func maskEmail(v string) string {
	if v == "" {
		return ""
	}
	at := strings.IndexByte(v, '@')
	if at <= 1 {
		return "***"
	}
	return v[:1] + "***" + v[at:]
}

func maskSecret(v string) string {
	if v == "" {
		return ""
	}
	return "***"
}
