package admin

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"gofood-takeout/pkg/response"

	"github.com/gin-gonic/gin"
)

type CommonHandler struct{}

func NewCommonHandler() *CommonHandler {
	return &CommonHandler{}
}

// Upload godoc
// @Summary      文件上传
// @Description  上传文件到服务器本地
// @Tags         通用接口
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        file  formData  file  true  "上传文件"
// @Success      200  {object}  response.Result
// @Router       /admin/common/upload [post]
func (h *CommonHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, 0, "上传失败")
		return
	}
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	uploadDir := "uploads"
	os.MkdirAll(uploadDir, 0755)
	dst := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		response.Error(c, 0, "保存失败")
		return
	}
	src, _ := file.Open()
	defer src.Close()
	_ = io.Discard
	response.Success(c, "/"+dst)
}
