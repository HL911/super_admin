package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"super_admin/internal/config"
	"super_admin/internal/platform/apperror"
	"super_admin/internal/platform/timefmt"
)

const (
	// accessTokenBytes 表示访问令牌使用的随机字节长度。
	accessTokenBytes = 32
	// userStatusActive 表示账号处于可登录状态。
	userStatusActive = "active"
	// userStatusDisabled 表示账号已被管理员禁用。
	userStatusDisabled = "disabled"
	// verifySceneResetPassword 表示找回密码验证码场景。
	verifySceneResetPassword = "reset_password"
	// verifySceneStepUp 表示高风险操作二次校验验证码场景。
	verifySceneStepUp = "step_up"
	// loginTypePassword 表示账号密码登录来源。
	loginTypePassword = "password"
)

// Service 负责后台账号认证、会话和验证码业务编排。
type Service struct {
	// repo 表示认证域的数据库访问入口。
	repo *Repository
	// logger 表示认证模块使用的结构化日志实例。
	logger *zap.Logger
	// cfg 表示当前认证能力的运行配置。
	cfg config.AuthConfig
}

// New 构造认证服务实例。
func New(db *gorm.DB, logger *zap.Logger, cfg config.AuthConfig) *Service {
	return &Service{
		repo:   NewRepository(db),
		logger: logger,
		cfg:    cfg,
	}
}

// Login 校验账号密码并创建新的 Bearer 会话。
func (s *Service) Login(ctx context.Context, input LoginInput) (LoginOutput, error) {
	if err := s.ensureReady(); err != nil {
		return LoginOutput{}, err
	}

	account := strings.TrimSpace(input.Account)
	password := strings.TrimSpace(input.Password)
	if account == "" || password == "" {
		return LoginOutput{}, apperror.Validation("参数校验失败：账号和密码不能为空")
	}

	candidate, err := s.repo.FindUserByAccount(ctx, account)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return LoginOutput{}, apperror.Business("账号或密码错误")
		}
		return LoginOutput{}, apperror.Internal().WithCause(err)
	}

	if candidate.User.Status == userStatusDisabled {
		return LoginOutput{}, apperror.Business("账号已被禁用")
	}

	now := time.Now()
	if candidate.User.LockUntil != nil && candidate.User.LockUntil.After(now) {
		return LoginOutput{}, apperror.Business("账号已被临时锁定，请稍后重试")
	}

	if err := verifyPassword(candidate.User.PasswordHash, password); err != nil {
		failedCount := candidate.User.FailedLoginCount + 1
		var lockUntil *time.Time
		if failedCount >= maxInt(s.cfg.LoginFailureThreshold, 1) {
			lockedUntil := now.Add(defaultDuration(s.cfg.LoginLockDuration, 15*time.Minute))
			lockUntil = &lockedUntil
		}
		if recordErr := s.repo.RecordFailedLogin(ctx, candidate.User.ID, failedCount, lockUntil, now); recordErr != nil {
			return LoginOutput{}, apperror.Internal().WithCause(recordErr)
		}
		if lockUntil != nil {
			return LoginOutput{}, apperror.Business("账号已被临时锁定，请稍后重试")
		}
		return LoginOutput{}, apperror.Business("账号或密码错误")
	}

	accessToken, err := generateToken(accessTokenBytes)
	if err != nil {
		return LoginOutput{}, apperror.Internal().WithCause(err)
	}

	expiresAt := now.Add(defaultDuration(s.cfg.SessionTTL, 12*time.Hour))
	if _, err := s.repo.CreateSessionAfterLogin(ctx, candidate.User.ID, digestString(accessToken), input.RequestIP, input.UserAgent, expiresAt, now); err != nil {
		return LoginOutput{}, apperror.Internal().WithCause(err)
	}

	return LoginOutput{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		User:        mapUser(candidate.User),
	}, nil
}

// SendPasswordResetCode 校验邮箱并持久化新的找回密码验证码。
func (s *Service) SendPasswordResetCode(ctx context.Context, input SendPasswordResetCodeInput) (SendCodeOutput, error) {
	if err := s.ensureReady(); err != nil {
		return SendCodeOutput{}, err
	}

	user, err := s.repo.FindActiveUserByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return SendCodeOutput{}, apperror.Business("当前邮箱未开通后台权限")
		}
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	code, err := generateNumericCode(maxInt(s.cfg.VerifyCodeLength, 6))
	if err != nil {
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	expiresAt := time.Now().Add(defaultDuration(s.cfg.PasswordResetCodeTTL, 5*time.Minute))
	if err := s.repo.CreateVerifyCode(ctx, user.ID, user.Email, verifySceneResetPassword, digestString(code), input.RequestIP, expiresAt); err != nil {
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	s.logVerifyCode(user.Email, verifySceneResetPassword, code, expiresAt)

	return SendCodeOutput{
		Email:     user.Email,
		Scene:     verifySceneResetPassword,
		ExpiresIn: int(defaultDuration(s.cfg.PasswordResetCodeTTL, 5*time.Minute).Seconds()),
		Channel:   "email",
	}, nil
}

// ResetPassword 校验验证码后更新密码，并撤销该账号所有有效会话。
func (s *Service) ResetPassword(ctx context.Context, input ResetPasswordInput) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	email := strings.TrimSpace(input.Email)
	code := strings.TrimSpace(input.Code)
	newPassword := strings.TrimSpace(input.NewPassword)
	if email == "" || code == "" || newPassword == "" {
		return apperror.Validation("参数校验失败：邮箱、验证码和新密码不能为空")
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return apperror.Internal().WithCause(err)
	}

	if err := s.repo.ResetPasswordWithCode(ctx, email, digestString(code), passwordHash, time.Now()); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.Business("验证码错误或已过期")
		}
		return apperror.Internal().WithCause(err)
	}

	return nil
}

// AuthenticateAccessToken 校验 Bearer Token 并返回当前会话与账号信息。
func (s *Service) AuthenticateAccessToken(ctx context.Context, token string) (Session, error) {
	if err := s.ensureReady(); err != nil {
		return Session{}, err
	}

	session, err := s.repo.FindActiveSessionByTokenHash(ctx, digestString(token), time.Now())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Session{}, apperror.Unauthorized()
		}
		return Session{}, apperror.Internal().WithCause(err)
	}

	if err := s.repo.TouchSession(ctx, session.ID, time.Now()); err != nil {
		return Session{}, apperror.Internal().WithCause(err)
	}

	session.Token = token
	return session, nil
}

// LogoutAccessToken 撤销当前访问令牌对应的会话。
func (s *Service) LogoutAccessToken(ctx context.Context, token string) error {
	if err := s.ensureReady(); err != nil {
		return err
	}

	if err := s.repo.RevokeSessionByTokenHash(ctx, digestString(token), time.Now()); err != nil {
		return apperror.Internal().WithCause(err)
	}

	return nil
}

// SendStepUpCode 为当前登录账号发送二次校验验证码。
func (s *Service) SendStepUpCode(ctx context.Context, input SendStepUpCodeInput) (SendCodeOutput, error) {
	if err := s.ensureReady(); err != nil {
		return SendCodeOutput{}, err
	}

	user, err := s.repo.FindActiveUserByID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return SendCodeOutput{}, apperror.Unauthorized()
		}
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	code, err := generateNumericCode(maxInt(s.cfg.VerifyCodeLength, 6))
	if err != nil {
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	expiresAt := time.Now().Add(defaultDuration(s.cfg.StepUpCodeTTL, 5*time.Minute))
	if err := s.repo.CreateVerifyCode(ctx, user.ID, user.Email, verifySceneStepUp, digestString(code), input.RequestIP, expiresAt); err != nil {
		return SendCodeOutput{}, apperror.Internal().WithCause(err)
	}

	s.logVerifyCode(user.Email, verifySceneStepUp, code, expiresAt)

	return SendCodeOutput{
		Email:     user.Email,
		Scene:     verifySceneStepUp,
		ExpiresIn: int(defaultDuration(s.cfg.StepUpCodeTTL, 5*time.Minute).Seconds()),
		Channel:   "email",
	}, nil
}

// VerifyStepUpCode 校验并消费当前账号的二次校验验证码。
func (s *Service) VerifyStepUpCode(ctx context.Context, input VerifyStepUpCodeInput) (StepUpOutput, error) {
	if err := s.ensureReady(); err != nil {
		return StepUpOutput{}, err
	}

	if input.UserID <= 0 || strings.TrimSpace(input.Code) == "" {
		return StepUpOutput{}, apperror.Validation("参数校验失败：验证码不能为空")
	}

	now := time.Now()
	if err := s.repo.ConsumeStepUpCode(ctx, input.UserID, digestString(input.Code), now); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return StepUpOutput{}, apperror.Forbidden("二次校验验证码错误或已过期")
		}
		return StepUpOutput{}, apperror.Internal().WithCause(err)
	}

	return StepUpOutput{
		Verified:   true,
		VerifiedAt: now,
	}, nil
}

// ValidateStepUpCode 用于高风险接口校验当前请求携带的二次验证码。
func (s *Service) ValidateStepUpCode(ctx context.Context, input VerifyStepUpCodeInput) error {
	_, err := s.VerifyStepUpCode(ctx, input)
	return err
}

// ensureReady 确保认证服务已经接入数据库。
func (s *Service) ensureReady() error {
	if s == nil || s.repo == nil || s.repo.db == nil {
		return apperror.Internal().WithCause(errors.New("auth database is not configured"))
	}

	return nil
}

// logVerifyCode 在开发联调时输出验证码明文和过期时间。
func (s *Service) logVerifyCode(email, scene, code string, expiresAt time.Time) {
	if !s.cfg.DebugLogVerifyCode {
		return
	}

	s.logger.Info(
		"verify code generated",
		zap.String("email", email),
		zap.String("scene", scene),
		zap.String("code", code),
		zap.String("expires_at", timefmt.Format(expiresAt)),
	)
}

// generateNumericCode 生成固定长度的数字验证码。
func generateNumericCode(length int) (string, error) {
	if length <= 0 {
		length = 6
	}

	const digits = "0123456789"
	buffer := make([]byte, length)
	randomBytes := make([]byte, length)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate random code bytes: %w", err)
	}

	for index := 0; index < length; index++ {
		buffer[index] = digits[int(randomBytes[index])%len(digits)]
	}

	return string(buffer), nil
}

// generateToken 生成用于会话的随机令牌。
func generateToken(size int) (string, error) {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return hex.EncodeToString(buffer), nil
}

// digestString 对敏感值生成 SHA-256 摘要，避免明文落库。
func digestString(value string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])
}

// hashPassword 生成密码摘要。
func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(password)), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hashed), nil
}

// verifyPassword 校验密码明文和摘要是否匹配。
func verifyPassword(passwordHash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(strings.TrimSpace(password))); err != nil {
		return fmt.Errorf("verify password: %w", err)
	}

	return nil
}

// defaultDuration 返回配置值或给定默认值。
func defaultDuration(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}

	return value
}

// maxInt 返回两个整数中的较大值。
func maxInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}

	return value
}
