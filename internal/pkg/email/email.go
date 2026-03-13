package email

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"time"

	"gopkg.in/gomail.v2"
)

// Config 邮件服务器配置
type Config struct {
	SMTPHost     string        // SMTP 服务器地址
	SMTPPort     int           // SMTP 端口（通常是 25, 465, 587）
	SMTPUser     string        // 发件人邮箱
	SMTPPassword string        // 授权码/密码
	FromName     string        // 发件人显示名称
	FromEmail    string        // 发件人邮箱地址
	EnableTLS    bool          // 是否启用 TLS
	Timeout      time.Duration // 发送超时时间
}

// DefaultConfig 默认邮件配置（生产环境应从环境变量读取）
var DefaultConfig = &Config{
	SMTPHost:     "smtp.qq.com",      // 示例：QQ 邮箱
	SMTPPort:     587,                // 587 端口使用 STARTTLS
	SMTPUser:     "your_email@qq.com",
	SMTPPassword: "your_auth_code",   // 邮箱授权码，不是登录密码
	FromName:     "约稿平台",
	FromEmail:    "your_email@qq.com",
	EnableTLS:    true,
	Timeout:      10 * time.Second,
}

// globalConfig 全局邮件配置
var globalConfig *Config

// SetConfig 设置邮件配置
func SetConfig(cfg *Config) {
	globalConfig = cfg
	log.Printf("📧 邮件配置已初始化: %s:%d", cfg.SMTPHost, cfg.SMTPPort)
}

// GetConfig 获取邮件配置
func GetConfig() *Config {
	if globalConfig == nil {
		return DefaultConfig
	}
	return globalConfig
}

// SendEmail 发送纯文本邮件
func SendEmail(to, subject, body string) error {
	return SendEmailWithHTML(to, subject, body, false)
}

// SendHTMLEmail 发送 HTML 邮件
func SendHTMLEmail(to, subject, htmlBody string) error {
	return SendEmailWithHTML(to, subject, htmlBody, true)
}

// SendEmailWithHTML 发送邮件（可指定是否为 HTML）
func SendEmailWithHTML(to, subject, body string, isHTML bool) error {
	cfg := GetConfig()

	m := gomail.NewMessage()
	
	// 设置发件人
	m.SetHeader("From", m.FormatAddress(cfg.FromEmail, cfg.FromName))
	
	// 设置收件人
	m.SetHeader("To", to)
	
	// 设置主题
	m.SetHeader("Subject", subject)
	
	// 设置正文
	if isHTML {
		m.SetBody("text/html", body)
	} else {
		m.SetBody("text/plain", body)
	}

	// 创建 dialer
	d := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword)
	
	// 配置 TLS
	// 587 端口使用 STARTTLS (SSL=false)
	// 465 端口使用 SSL/TLS (SSL=true)
	if cfg.SMTPPort == 465 {
		d.SSL = true
	} else {
		d.SSL = false
	}

	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}

	log.Printf("📧 邮件已发送至: %s, 主题: %s", to, subject)
	return nil
}

// SendVerificationCode 发送验证码邮件（使用 HTML 模板）
func SendVerificationCode(to, code string, expiryMinutes int) error {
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

// TestConnection 测试邮件服务器连接
func TestConnection() error {
	cfg := GetConfig()
	
	d := gomail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword)
	
	if cfg.SMTPPort == 465 {
		d.SSL = true
	} else {
		d.SSL = false
	}
	
	conn, err := d.Dial()
	if err != nil {
		return fmt.Errorf("邮件服务器连接测试失败: %w", err)
	}
	defer conn.Close()
	
	log.Println("✅ 邮件服务器连接测试通过")
	return nil
}
