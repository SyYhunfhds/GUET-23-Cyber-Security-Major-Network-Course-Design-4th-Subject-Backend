package v1

import (
	"backend/tools"

	"github.com/mojocn/base64Captcha"
)

// CaptchaService 验证码服务结构体
type CaptchaService struct {
	CaptchaCore *base64Captcha.Captcha
	Driver      base64Captcha.Driver
	Store       base64Captcha.Store
}

// CaptchaConfig 验证码配置参数
type CaptchaConfig struct {
	Width      int
	Height     int
	Length     int
	NoiseCount int
	FontSize   float64
	Source     string
	MaxSkew    float64 // 验证码图片中的最大倾斜角度
}

// DefaultCaptchaConfig 默认验证码配置
func DefaultCaptchaConfig() *CaptchaConfig {
	return &CaptchaConfig{
		Width:      240,
		Height:     80,
		Length:     4,
		NoiseCount: 2,
		FontSize:   30,
		MaxSkew:    0.7,
		Source:     "1234567890qwertyuioplkjhgfdsazxcvbnm",
	}
}

// NewCaptchaService 创建新的验证码服务实例
func NewCaptchaService(appCtx *tools.AppContext) *CaptchaService {
	// 创建默认存储
	store := base64Captcha.DefaultMemStore
	defaultConfig := DefaultCaptchaConfig()

	// 创建默认驱动
	driver := base64Captcha.NewDriverDigit(
		defaultConfig.Height,
		defaultConfig.Width,
		defaultConfig.Length,
		defaultConfig.MaxSkew,
		defaultConfig.NoiseCount,
	)

	// 创建验证码核心
	captcha := base64Captcha.NewCaptcha(driver, store)

	return &CaptchaService{
		CaptchaCore: captcha,
		Driver:      driver,
		Store:       store,
	}
}

// NewCaptchaServiceWithConfig 创建带有自定义配置的验证码服务实例
func NewCaptchaServiceWithConfig(appCtx *tools.AppContext, config *CaptchaConfig) *CaptchaService {
	// 创建默认存储
	store := base64Captcha.DefaultMemStore

	// 创建自定义驱动
	driver := base64Captcha.NewDriverString(
		config.Height,
		config.Width,
		config.NoiseCount,
		base64Captcha.OptionShowHollowLine,
		config.Length,
		config.Source,
		nil,
		nil,
		nil,
	)

	// 创建验证码核心
	captcha := base64Captcha.NewCaptcha(driver, store)

	return &CaptchaService{
		CaptchaCore: captcha,
		Driver:      driver,
		Store:       store,
	}
}

// GenerateCaptcha 生成验证码
func (cs *CaptchaService) GenerateCaptcha() (id string, b64s string, answer string, err error) {
	return cs.CaptchaCore.Generate()

}

// VerifyCaptcha 验证验证码
func (cs *CaptchaService) VerifyCaptcha(id string, answer string, clear bool) bool {
	return cs.CaptchaCore.Store.Verify(id, answer, clear)
}
