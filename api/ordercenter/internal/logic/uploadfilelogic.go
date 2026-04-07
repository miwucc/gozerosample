// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gozerosample/api/ordercenter/internal/svc"
	"gozerosample/api/ordercenter/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadFileLogic {
	return &UploadFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadFileLogic) UploadFile(file multipart.File, header *multipart.FileHeader) (resp *types.UploadFileResp, err error) {
	if header == nil {
		return nil, fmt.Errorf("empty upload file")
	}

	// ✅ 双重检查文件大小（Handler 已用 http.MaxBytesReader 限制，这里再验证一次
	maxSize := l.svcCtx.Config.Upload.MaxSizeMB * 1024 * 1024
	if header.Size > maxSize {
		return nil, fmt.Errorf("file too large: %d bytes, max allowed: %d bytes", header.Size, maxSize)
	}

	if err := os.MkdirAll(l.svcCtx.Config.Upload.Dir, 0o755); err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeFilename(header.Filename))
	savePath := filepath.Join(l.svcCtx.Config.Upload.Dir, filename)

	dst, err := os.Create(savePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		return nil, err
	}

	return &types.UploadFileResp{
		FileName: header.Filename,
		SavePath: savePath,
		Size:     size,
	}, nil
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "." || base == "" {
		return "upload.bin"
	}
	return base
}
