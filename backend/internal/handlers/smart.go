package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"radiofreq/backend/internal/models"
)

func (h *Handler) SmartQuery(c *gin.Context) {
	var request models.SmartQueryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		badRequest(c, "invalid request body")
		return
	}

	prompt := strings.TrimSpace(request.Prompt)
	if prompt == "" {
		badRequest(c, "prompt is required")
		return
	}

	answer := "已收到你的检索请求。我可以继续按“法规条款 + 频率范围 + 业务类别”三维度做结构化解析。"

	if regexp.MustCompile(`2\\.4|2400|2483`).MatchString(prompt) {
		answer = "2.4 GHz 段通常对应无线电定位和 ISM/移动相关业务。建议在频率检索页选择目标法规版本后，输入 2400-2483.5 MHz 做精确比对。"
	} else if regexp.MustCompile(`航空|108|137`).MatchString(prompt) {
		answer = "108-137 MHz 常见于航空移动(R)和航空导航业务，建议同步查看相关脚注以确认保护条件和干扰约束。"
	} else if regexp.MustCompile(`(?i)脚注|footnote`).MatchString(prompt) {
		answer = "脚注常用于描述共享条件、保护限制和地区附加条款。点击频率结果中的脚注编号可查看详细内容。"
	}

	c.JSON(http.StatusOK, models.SmartQueryResponse{Answer: answer})
}
