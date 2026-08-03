package email

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"time"

	"github.com/resend/resend-go/v2"
)

// Config Resend 邮件服务配置
type Config struct {
	APIKey    string        // Resend API Key (re_xxxxxxxx)
	FromEmail string        // 发件人邮箱，如 onboarding@resend.dev 或已验证域名
	FromName  string        // 发件人显示名称
	Timeout   time.Duration // 发送超时时间
}

// DefaultConfig 默认邮件配置（仅用于本地开发占位，生产环境应从环境变量读取）
var DefaultConfig = &Config{
	APIKey:    "",
	FromEmail: "onboarding@resend.dev",
	FromName:  "约稿平台",
	Timeout:   10 * time.Second,
}

// globalConfig 全局邮件配置
var globalConfig *Config
var consoleMode bool

// SetConfig 设置邮件配置
func SetConfig(cfg *Config) {
	globalConfig = cfg
	consoleMode = false
	log.Printf("📧 Resend 邮件配置已初始化，发件人: %s", cfg.FromEmail)
}

// SetConsoleMode 在本地开发未配置 SMTP 时将验证码写入服务日志。
func SetConsoleMode(enabled bool) {
	consoleMode = enabled
}

// IsConsoleMode 返回验证码是否仅写入开发日志。
func IsConsoleMode() bool {
	return consoleMode
}

// GetConfig 获取邮件配置
func GetConfig() *Config {
	if globalConfig == nil {
		return DefaultConfig
	}
	return globalConfig
}

// newClient 创建带超时上下文的 Resend 客户端
func newClient() *resend.Client {
	cfg := GetConfig()
	return resend.NewClient(cfg.APIKey)
}

// formatFrom 格式化发件人名称+地址
func formatFrom() string {
	cfg := GetConfig()
	if cfg.FromName == "" {
		return cfg.FromEmail
	}
	return fmt.Sprintf("%s <%s>", cfg.FromName, cfg.FromEmail)
}

// SendEmail 发送纯文本邮件
func SendEmail(to, subject, body string) error {
	return sendEmail(to, subject, body, false)
}

// SendHTMLEmail 发送 HTML 邮件
func SendHTMLEmail(to, subject, htmlBody string) error {
	return sendEmail(to, subject, htmlBody, true)
}

// sendEmail 底层发送邮件（可指定是否为 HTML）
func sendEmail(to, subject, body string, isHTML bool) error {
	cfg := GetConfig()

	if cfg.APIKey == "" {
		return fmt.Errorf("Resend API Key 未配置")
	}
	if cfg.FromEmail == "" {
		return fmt.Errorf("发件人邮箱未配置")
	}

	client := newClient()
	params := &resend.SendEmailRequest{
		From:    formatFrom(),
		To:      []string{to},
		Subject: subject,
		Text:    "",
		Html:    "",
	}
	if isHTML {
		params.Html = body
	} else {
		params.Text = body
	}

	sent, err := client.Emails.Send(params)
	if err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	log.Printf("📧 邮件已发送至: %s, 主题: %s, Resend ID: %s", to, subject, sent.Id)
	return nil
}

// SendVerificationCode 发送验证码邮件（使用 HTML 模板）
func SendVerificationCode(to, code string, expiryMinutes int) error {
	if consoleMode {
		log.Printf("[DEV EMAIL CODE] recipient=%s code=%s expires_in=%dm", to, code, expiryMinutes)
		return nil
	}

	// HTML 邮件模板
	const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #1890ff; color: white; padding: 20px; text-align: center; border-radius: 5px 5px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border: 1px solid #e0e0e0; }
        .code { font-size: 32px; font-weight: bold; color: #1890ff; text-align: center; padding: 20px; background: white; border-radius: 5px; margin: 20px 0; letter-spacing: 5px; }
        .footer { text-align: center; color: #999; font-size: 12px; margin-top: 20px; }
        .warning { color: #ff4d4f; font-size: 14px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h2>约稿平台 - 验证码</h2>
        </div>
        <div class="content">
            <p>您好，</p>
            <p>您正在进行邮箱验证，请在 {{ .Expiry }} 分钟内输入以下验证码：</p>
            <div class="code">{{ .Code }}</div>
            <p class="warning">如非本人操作，请忽略此邮件。</p>
        </div>
        <div class="footer">
            <p>此邮件由系统自动发送，请勿回复</p>
            <p>约稿平台 © 2024</p>
        </div>
    </div>
</body>
</html>
`

	type templateData struct {
		Code   string
		Expiry int
	}

	tmpl, err := template.New("verification").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("解析邮件模板失败: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, templateData{Code: code, Expiry: expiryMinutes}); err != nil {
		return fmt.Errorf("渲染邮件模板失败: %w", err)
	}

	subject := "约稿平台 - 邮箱验证码"
	return SendHTMLEmail(to, subject, buf.String())
}

// SendOrderReminder 发送订单提醒邮件
func SendOrderReminder(to, orderNo, status, reminderType string) error {
	subject := fmt.Sprintf("约稿平台 - 订单 %s 提醒", orderNo)

	body := fmt.Sprintf(`
您好，

您的订单 %s 当前状态为：%s

%s

请及时处理，避免订单超时。

点击以下链接查看订单详情：
[订单链接]

如有疑问，请联系客服。

约稿平台
`, orderNo, status, reminderType)

	return SendEmail(to, subject, body)
}

// TestConnection 测试 Resend API 连接
func TestConnection() error {
	cfg := GetConfig()
	if cfg.APIKey == "" {
		return fmt.Errorf("Resend API Key 未配置")
	}

	client := newClient()
	// 调用 Domains.List 做连通性探测
	_, err := client.Domains.List()
	if err != nil {
		return fmt.Errorf("Resend API 连接测试失败: %w", err)
	}

	log.Println("✅ Resend API 连接测试通过")
	return nil
}
