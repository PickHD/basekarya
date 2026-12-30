package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/utils"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	otpLifetime      = 5 * time.Minute
	otpMaxAttempts   = 5
	otpResendDelay   = time.Minute
	otpMaxRequests   = 5
	otpRequestWindow = time.Hour

	otpCodeKey     = "otp:code:%s"
	otpAttemptsKey = "otp:attempts:%s"
	otpDelayKey    = "otp:delay:%s"
	otpRequestsKey = "otp:requests:%s"
)

// ErrTooManyOTPRequests means a new code cannot be requested for this email yet.
var ErrTooManyOTPRequests = apperror.TooManyRequests("Terlalu banyak permintaan OTP. Coba lagi nanti.")

var errInvalidOTP = apperror.BadRequest("Kode OTP salah atau sudah kedaluwarsa")

// normalizeEmail keeps variants of one address from getting limits of their own.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// SendOrResendOTP does not report whether the email belongs to an account.
func (s *service) SendOrResendOTP(ctx context.Context, req *SendOrResendOTPRequest) error {
	email := normalizeEmail(req.Email)

	// The limits come before the lookup, so they apply to unknown emails as well.
	if err := s.limitOTPRequests(ctx, email); err != nil {
		return err
	}

	account, err := s.findResettableAccount(ctx, email)
	if err != nil || account == nil {
		return err
	}

	code := utils.GenerateRandomNumber(6)
	if err := s.cache.Set(ctx, fmt.Sprintf(otpCodeKey, email), code, otpLifetime); err != nil {
		return fmt.Errorf("failed to store OTP: %w", err)
	}
	if err := s.cache.Del(ctx, fmt.Sprintf(otpAttemptsKey, email)); err != nil {
		return fmt.Errorf("failed to reset OTP attempts: %w", err)
	}

	// Sending takes long enough to reveal that the account exists, so do not wait for it.
	go func() {
		if err := s.sendOTPEmail(account, code); err != nil {
			logger.Errorw("failed to send OTP email: ", err)
		}
	}()

	return nil
}

func (s *service) sendOTPEmail(account *user.User, code string) error {
	name := account.Username
	if account.Employee != nil && account.Employee.FullName != "" {
		name = account.Employee.FullName
	}

	body, err := utils.RenderEmail(constants.OTPEmailTemplate, map[string]any{
		"Name":         name,
		"Username":     account.Username,
		"Code":         code,
		"ValidMinutes": int(otpLifetime.Minutes()),
	})
	if err != nil {
		return err
	}
	return s.email.Send(account.ContactEmail(), "Basekarya - Kode OTP", body)
}

// findResettableAccount returns nil if no active account has the email.
func (s *service) findResettableAccount(ctx context.Context, email string) (*user.User, error) {
	account, err := s.user.FindByEmail(ctx, email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find account: %w", err)
	}
	// The database ignores accents, so it also finds the employee for a lookalike address.
	if normalizeEmail(account.ContactEmail()) != email || !account.IsActive {
		return nil, nil
	}
	return account, nil
}

func (s *service) limitOTPRequests(ctx context.Context, email string) error {
	limits := []struct {
		key    string
		max    int64
		window time.Duration
	}{
		{otpDelayKey, 1, otpResendDelay},
		{otpRequestsKey, otpMaxRequests, otpRequestWindow},
	}
	for _, limit := range limits {
		count, err := s.cache.Incr(ctx, fmt.Sprintf(limit.key, email), limit.window)
		if err != nil {
			return fmt.Errorf("failed to count OTP requests: %w", err)
		}
		if count > limit.max {
			return ErrTooManyOTPRequests
		}
	}
	return nil
}

func (s *service) VerifyOTP(ctx context.Context, req *VerifyOTPRequest) (*VerifyOTPResponse, error) {
	valid, err := s.checkOTP(ctx, normalizeEmail(req.Email), req.Code)
	if err != nil {
		return nil, err
	}
	return &VerifyOTPResponse{IsValid: valid}, nil
}

func (s *service) ResetPassword(ctx context.Context, req *ResetPasswordRequest) error {
	email := normalizeEmail(req.Email)

	valid, err := s.checkOTP(ctx, email, req.Code)
	if err != nil {
		return err
	}
	if !valid {
		return errInvalidOTP
	}

	account, err := s.findResettableAccount(ctx, email)
	if err != nil {
		return err
	}
	if account == nil {
		return errInvalidOTP
	}

	passwordHash, err := s.hasher.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// Use up the code first: if that fails, it must not stay valid after the reset.
	if err := s.cache.Del(ctx, fmt.Sprintf(otpCodeKey, email)); err != nil {
		return fmt.Errorf("failed to use up OTP: %w", err)
	}

	return s.user.UpdatePassword(ctx, account.ID, passwordHash)
}

// checkOTP compares the code with the one sent to the email. Too many wrong codes end it.
func (s *service) checkOTP(ctx context.Context, email, code string) (bool, error) {
	codeKey, attemptsKey := fmt.Sprintf(otpCodeKey, email), fmt.Sprintf(otpAttemptsKey, email)

	stored, err := s.cache.Get(ctx, codeKey)
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to read OTP: %w", err)
	}

	// Count before comparing, so that simultaneous guesses cannot exceed the limit.
	attempts, err := s.cache.Incr(ctx, attemptsKey, otpLifetime)
	if err != nil {
		return false, fmt.Errorf("failed to count OTP attempts: %w", err)
	}

	if attempts <= otpMaxAttempts && subtle.ConstantTimeCompare([]byte(stored), []byte(code)) == 1 {
		// The code is checked again when the password is reset.
		if err := s.cache.Del(ctx, attemptsKey); err != nil {
			return false, fmt.Errorf("failed to reset OTP attempts: %w", err)
		}
		return true, nil
	}

	if attempts >= otpMaxAttempts {
		if err := s.cache.Del(ctx, codeKey); err != nil {
			return false, fmt.Errorf("failed to end OTP: %w", err)
		}
	}
	return false, nil
}
