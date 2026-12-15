package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mrbayss/Go-Commerce/infrastructure/pkg/mailer"
	apperrors "github.com/mrbayss/Go-Commerce/internal/domain"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"github.com/mrbayss/Go-Commerce/internal/model"
	"github.com/mrbayss/Go-Commerce/internal/pkg/cache"
	"github.com/mrbayss/Go-Commerce/internal/pkg/jwt"
	"github.com/mrbayss/Go-Commerce/internal/pkg/otp"
	"github.com/mrbayss/Go-Commerce/internal/repository"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	SignUp(ctx context.Context, request model.SignUpReq) (*model.SignUpRes, error)
	VerifyOTP(ctx context.Context, request model.VerifyOTP) (*model.TokenPairRes, error)
	ResendOTP(ctx context.Context, request model.ResendOTPReq) (*model.ResendOTPRes, error)
	Login(ctx context.Context, request model.LoginReq) (*model.TokenPairRes, error)
	RefreshToken(ctx context.Context, request model.RefreshTokenReq) (*model.TokenPairRes, error)
	Logout(ctx context.Context, userID uuid.UUID, sessionID string, exp *jwt.NumericDate) error
	ChangePassword(ctx context.Context, userID uuid.UUID, sessionID string, request model.ChangePasswordReq) error
}

type authService struct {
	AuthRepo            repository.AuthRepository
	Log                 *logrus.Logger
	Redis               *redis.Client
	Validation          *validator.Validate
	Mail                *mailer.Client
	OTPTtl              time.Duration
	MaxResendPerSession int
	OTPSecret           string
	Tokenizer           jwt.Tokenizer
}

type signupPending struct {
	Email        string  `json:"email"`
	PasswordHash string  `json:"password_hash"`
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	Phone        *string `json:"phone,omitempty"`
}

func NewAuthService(
	authRepo repository.AuthRepository,
	log *logrus.Logger,
	redis *redis.Client,
	validation *validator.Validate,
	mail *mailer.Client,
	otpttl time.Duration,
	maxresendpersession int,
	otpSecret string,
	tokenizer jwt.Tokenizer,
) AuthService {
	if maxresendpersession <= 0 {
		maxresendpersession = 3
	}
	return &authService{
		AuthRepo:            authRepo,
		Log:                 log,
		Redis:               redis,
		Validation:          validation,
		Mail:                mail,
		OTPTtl:              otpttl,
		MaxResendPerSession: maxresendpersession,
		OTPSecret:           otpSecret,
		Tokenizer:           tokenizer,
	}
}

func (as *authService) SignUp(ctx context.Context, request model.SignUpReq) (*model.SignUpRes, error) {
	email := strings.ToLower(strings.TrimSpace(request.Email))
	log := serviceLogger(ctx, as.Log, "SignUp").WithField("email", email)

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	exists, err := as.AuthRepo.Exists(ctx, "email", email)
	if err != nil {
		log.WithError(err).Error("failed to lookup user")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to lookup user")
	}
	if exists {
		log.Error("email already registered")
		return nil, apperrors.Wrap(nil, http.StatusConflict, "email already registered")
	}

	if request.Phone != "" {
		phoneExists, err := as.AuthRepo.Exists(ctx, "phone", request.Phone)
		if err != nil {
			log.WithError(err).Error("failed to lookup phone")
			return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to lookup user")
		}
		if phoneExists {
			log.Error("phone number already registered")
			return nil, apperrors.Wrap(nil, http.StatusConflict, "phone number already registered")
		}
	}

	keys := signupKeysFor(email)
	pendingExists, err := as.Redis.Exists(ctx, keys.Pending).Result()
	if err != nil {
		log.WithError(err).Error("failed to check pending signup in redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to check signup session")
	}
	if pendingExists > 0 {
		log.Warn("pending signup session already exists")
		return nil, apperrors.Wrap(nil, http.StatusConflict, "registration is already in progress for this email, please verify your OTP")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		log.WithError(err).Error("failed to hash password")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to hashing password")
	}
	hashedPassword := string(hash)

	var phone *string
	if request.Phone != "" {
		phone = &request.Phone
	}

	pending := signupPending{
		Email:        email,
		PasswordHash: hashedPassword,
		FirstName:    request.FirstName,
		LastName:     request.LastName,
		Phone:        phone,
	}

	codeOTP, err := otp.Generate()
	if err != nil {
		log.WithError(err).Error("failed to generate otp")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed generated otp")
	}

	hashOTP := otp.Hash(codeOTP, as.OTPSecret, email)

	if err := cache.Set(ctx, as.Redis, keys.Pending, pending, as.OTPTtl); err != nil {
		log.WithError(err).Error("failed to store pending signup in redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to store signup session")
	}
	if err := as.Redis.Set(ctx, keys.OTP, hashOTP, as.OTPTtl).Err(); err != nil {
		log.WithError(err).Error("failed to store otp in redis")
		_ = as.Redis.Del(ctx, keys.Pending).Err()
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to store otp")
	}
	_ = as.Redis.Del(ctx, keys.Attempts, keys.ResendCount).Err()

	go func() {
		mailCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := as.Mail.SendTemplate(mailCtx, []string{email}, "GoCommerce OTP Verify", "otp_signup.html", mailer.OtpData{
			Code:    codeOTP,
			Expired: int(as.OTPTtl.Minutes()),
		}); err != nil {
			log.WithError(err).Error("failed to send otp email (async)")
		}
	}()

	res := model.SignUpRes{
		Email:     email,
		ExpiredAt: time.Now().Add(as.OTPTtl),
	}

	return &res, nil
}

func (as *authService) VerifyOTP(ctx context.Context, request model.VerifyOTP) (*model.TokenPairRes, error) {
	email := strings.ToLower(strings.TrimSpace(request.Email))
	log := serviceLogger(ctx, as.Log, "VerifyOTP").WithField("email", email)

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	keys := signupKeysFor(email)

	storedHash, err := as.Redis.Get(ctx, keys.OTP).Result()
	if err == redis.Nil {
		log.Error("otp expired or not found")
		return nil, apperrors.Wrap(nil, http.StatusBadRequest, "OTP expired or invalid")
	}
	if err != nil {
		log.WithError(err).Error("failed to get otp from redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to verify otp")
	}

	if !otp.Verify(request.CodeOTP, storedHash, as.OTPSecret, email) {
		attempts, incrErr := as.Redis.Incr(ctx, keys.Attempts).Result()
		if incrErr != nil {
			log.WithError(incrErr).Error("failed to increment otp attempt counter")
			return nil, apperrors.Wrap(incrErr, http.StatusBadGateway, "failed to verify otp")
		}
		if attempts == 1 {
			_ = as.Redis.Expire(ctx, keys.Attempts, as.OTPTtl).Err()
		}
		if attempts >= 5 {
			log.Error("otp attempt limit exceeded")
			_ = as.Redis.Del(ctx, keys.Pending, keys.OTP, keys.Attempts, keys.ResendCount).Err()
			return nil, apperrors.Wrap(nil, http.StatusTooManyRequests, "too many invalid OTP attempts")
		}

		log.Error("invalid otp code")
		return nil, apperrors.Wrap(nil, http.StatusBadRequest, "invalid OTP code")
	}

	consumedHash, err := as.Redis.GetDel(ctx, keys.OTP).Result()
	if err == redis.Nil || consumedHash != storedHash {
		log.Error("otp already used or expired")
		return nil, apperrors.Wrap(nil, http.StatusBadRequest, "OTP expired or invalid")
	}
	if err != nil {
		log.WithError(err).Error("failed to consume otp")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to verify otp")
	}

	pending, err := cache.Get[signupPending](ctx, as.Redis, keys.Pending)
	if errors.Is(err, cache.ErrNotFound) {
		log.Error("pending signup expired or not found")
		return nil, apperrors.Wrap(nil, http.StatusBadRequest, "signup session expired")
	}
	if err != nil {
		log.WithError(err).Error("failed to get pending signup from cache")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to verify otp")
	}

	user := &entity.User{
		Email:        pending.Email,
		PasswordHash: &pending.PasswordHash,
		FirstName:    pending.FirstName,
		LastName:     pending.LastName,
		Phone:        pending.Phone,
		Role:         entity.UserRoleBuyer,
		IsActive:     true,
	}

	User, err := as.AuthRepo.Create(ctx, user)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			_ = as.Redis.Del(ctx, keys.Pending, keys.OTP, keys.Attempts, keys.ResendCount).Err()

			var pgErr *pgconn.PgError
			msg := "duplicate entry"
			if errors.As(err, &pgErr) {
				log.WithError(err).WithField("constraint", pgErr.ConstraintName).Error("duplicate key violation")
				switch {
				case strings.Contains(pgErr.ConstraintName, "phone"):
					msg = "phone number already registered"
				case strings.Contains(pgErr.ConstraintName, "email"):
					msg = "email already registered"
				default:
					msg = "duplicate entry"
				}
			} else {
				log.WithError(err).Error("duplicate key violation")
			}

			return nil, apperrors.Wrap(err, http.StatusConflict, msg)
		}
		log.WithError(err).Error("failed to create user")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to create user")
	}

	_ = as.Redis.Del(ctx, keys.Pending, keys.OTP, keys.Attempts, keys.ResendCount).Err()

	return as.createSession(ctx, log, User.ID.String(), User.Email, string(User.Role))
}

func (as *authService) ResendOTP(ctx context.Context, request model.ResendOTPReq) (*model.ResendOTPRes, error) {
	email := strings.ToLower(strings.TrimSpace(request.Email))
	log := serviceLogger(ctx, as.Log, "ResendOTP").WithField("email", email)

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	keys := signupKeysFor(email)

	exists, err := as.Redis.Exists(ctx, keys.Pending).Result()
	if err != nil {
		log.WithError(err).Error("failed to check pending signup")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to check signup session")
	}
	if exists == 0 {
		log.Error("no pending signup found")
		return nil, apperrors.Wrap(nil, http.StatusBadRequest, "no pending signup found, please signup first")
	}

	resendCount, err := as.Redis.Get(ctx, keys.ResendCount).Int()
	if err != nil && err != redis.Nil {
		log.WithError(err).Error("failed to check resend count from redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to check resend limit")
	}
	if resendCount >= as.MaxResendPerSession {
		log.Warn("max resend attempts reached for this session")
		_ = as.Redis.Del(ctx, keys.Pending, keys.OTP, keys.Attempts, keys.ResendCount).Err()
		return nil, apperrors.Wrap(nil, http.StatusTooManyRequests, "maximum resend attempts reached for this session, please signup again")
	}

	codeOTP, err := otp.Generate()
	if err != nil {
		log.WithError(err).Error("failed to generate otp")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed generated otp")
	}

	hashOTP := otp.Hash(codeOTP, as.OTPSecret, email)

	pipe := as.Redis.Pipeline()
	pipe.Set(ctx, keys.OTP, hashOTP, as.OTPTtl)
	pipe.Expire(ctx, keys.Pending, as.OTPTtl)
	pipe.Incr(ctx, keys.ResendCount)
	pipe.Expire(ctx, keys.ResendCount, as.OTPTtl)
	pipe.Del(ctx, keys.Attempts)
	if _, err := pipe.Exec(ctx); err != nil {
		log.WithError(err).Error("failed to store otp and update session in redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to store otp")
	}

	go func() {
		mailCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := as.Mail.SendTemplate(mailCtx, []string{email}, "GoCommerce OTP Verify", "otp_signup.html", mailer.OtpData{
			Code:    codeOTP,
			Expired: int(as.OTPTtl.Minutes()),
		}); err != nil {
			log.WithError(err).Error("failed to send otp email (async)")
		}
	}()

	res := model.ResendOTPRes{
		Email:     email,
		ExpiredAt: time.Now().Add(as.OTPTtl),
	}

	return &res, nil
}

func (as *authService) Login(ctx context.Context, request model.LoginReq) (*model.TokenPairRes, error) {
	email := strings.ToLower(strings.TrimSpace(request.Email))
	log := serviceLogger(ctx, as.Log, "Login").WithField("email", email)

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	user, err := as.AuthRepo.GetByColumn(ctx, "email", email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("login failed: user not found")
			return nil, apperrors.Wrap(nil, http.StatusBadRequest, "email or password is wrong")
		}
		log.WithError(err).Error("failed to query user from database")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "internal server error")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(request.Password)); err != nil {
		log.WithError(err).Error("email or password is wrong")
		return nil, apperrors.Wrap(err, http.StatusBadRequest, "email or password is wrong")
	}

	if !user.IsActive {
		return nil, apperrors.Wrap(nil, http.StatusForbidden, "account is inactive")
	}

	return as.createSession(ctx, log, user.ID.String(), user.Email, string(user.Role))
}

func (as *authService) RefreshToken(ctx context.Context, request model.RefreshTokenReq) (*model.TokenPairRes, error) {
	log := serviceLogger(ctx, as.Log, "RefreshToken")

	if err := validateStruct(log, as.Validation, request); err != nil {
		return nil, err
	}

	claims, err := as.Tokenizer.ValidateRefreshToken(request.RefreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrExpiredToken) {
			log.Warn("refresh token expired")
			return nil, apperrors.Wrap(nil, http.StatusUnauthorized, "refresh token expired")
		}
		log.Warn("invalid refresh token")
		return nil, apperrors.Wrap(nil, http.StatusUnauthorized, "invalid refresh token")
	}

	oldSessionKey := fmt.Sprintf("session:%s:%s", claims.UserID, claims.SessionID)
	storedHash, err := as.Redis.Get(ctx, oldSessionKey).Result()
	if err == redis.Nil {
		log.Warn("session not found or expired")
		return nil, apperrors.Wrap(nil, http.StatusUnauthorized, "session not found or expired")
	}
	if err != nil {
		log.WithError(err).Error("failed to query session from redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to verify session")
	}

	refreshTokenHash := jwt.HashToken(request.RefreshToken)
	if refreshTokenHash != storedHash {
		log.Warn("refresh token hash mismatch - possible token reuse or theft")
		return nil, apperrors.Wrap(nil, http.StatusUnauthorized, "invalid refresh token")
	}

	user, err := as.AuthRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return nil, apperrors.Wrap(nil, http.StatusUnauthorized, "user not found")
		}
		log.WithError(err).Error("failed to lookup user")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to lookup user")
	}

	if !user.IsActive {
		log.Warn("account is inactive")
		return nil, apperrors.Wrap(nil, http.StatusForbidden, "account is inactive")
	}

	tokenPair, err := as.createSession(ctx, log, user.ID.String(), user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}

	if err := as.Redis.Del(ctx, oldSessionKey).Err(); err != nil {
		log.WithError(err).Warn("failed to delete old session from redis, it will expire automatically")
	}

	return tokenPair, nil
}

func (as *authService) Logout(ctx context.Context, userID uuid.UUID, sessionID string, exp *jwt.NumericDate) error {
	log := serviceLogger(ctx, as.Log, "Logout").WithFields(logrus.Fields{
		"user_id":    userID.String(),
		"session_id": sessionID,
	})

	sessionKey := fmt.Sprintf("session:%s:%s", userID.String(), sessionID)
	blacklistKey := fmt.Sprintf("blacklist:session:%s", sessionID)

	pipe := as.Redis.Pipeline()
	pipe.Del(ctx, sessionKey)

	if exp != nil && sessionID != "" {
		ttl := time.Until(exp.Time)
		if ttl > 0 {
			pipe.Set(ctx, blacklistKey, "revoked", ttl)
		}
	}

	if _, err := pipe.Exec(ctx); err != nil {
		log.WithError(err).Warn("failed to revoke session from redis")
	}

	return nil
}

func (as *authService) ChangePassword(ctx context.Context, userID uuid.UUID, sessionID string, request model.ChangePasswordReq) error {
	log := serviceLogger(ctx, as.Log, "ChangePassword").WithField("user_id", userID.String())

	if err := validateStruct(log, as.Validation, request); err != nil {
		return err
	}

	user, err := as.AuthRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return apperrors.Wrap(nil, http.StatusNotFound, "user not found")
		}
		log.WithError(err).Error("failed to retrieve user")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to retrieve user")
	}
	if !user.IsActive {
		log.Warn("user account is inactive")
		return apperrors.Wrap(nil, http.StatusForbidden, "account is inactive")
	}

	// Accounts without a password hash cannot re-authenticate. Answer like a
	// wrong old password so account details are not leaked.
	if user.PasswordHash == nil {
		log.Warn("user has no password hash")
		return apperrors.Wrap(nil, http.StatusUnauthorized, "old password is wrong")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(request.OldPassword)); err != nil {
		log.Warn("old password is wrong")
		return apperrors.Wrap(nil, http.StatusUnauthorized, "old password is wrong")
	}

	// bcrypt salts every hash, so compare the new password against the current
	// hash instead of comparing hashes directly.
	if bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(request.NewPassword)) == nil {
		log.Warn("new password is the same as the old password")
		return apperrors.Wrap(nil, http.StatusUnprocessableEntity, "new password must be different from the old password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.WithError(err).Error("failed to hash password")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to hash password")
	}

	updated, err := as.AuthRepo.UpdatePasswordIfHashMatches(ctx, userID, *user.PasswordHash, string(hash))
	if err != nil {
		log.WithError(err).Error("failed to update password")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to update password")
	}
	if !updated {
		log.Warn("password was changed concurrently")
		return apperrors.Wrap(nil, http.StatusConflict, "password was changed concurrently, please try again")
	}

	if err := cache.Del(ctx, as.Redis, profileCacheKey(userID)); err != nil {
		log.WithError(err).Warn("failed to invalidate user profile cache")
	}

	// The password is already changed, so the notification is still sent even
	// when session revocation below fails.
	go func() {
		mailCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := as.Mail.SendTemplate(mailCtx, []string{user.Email}, "GoCommerce Password Changed", "password_changed.html", mailer.PasswordChangedData{
			ChangedAt: time.Now().Format("02 January 2006 15:04 MST"),
		}); err != nil {
			log.WithError(err).Error("failed to send password changed email (async)")
		}
	}()

	if err := as.revokeUserSessions(ctx, log, userID, sessionID); err != nil {
		log.WithError(err).Error("failed to revoke user sessions after password change")
		return apperrors.Wrap(err, http.StatusServiceUnavailable, "password updated but failed to revoke sessions, please login again")
	}

	log.Info("password changed and all sessions revoked")
	return nil
}

// revokeUserSessions deletes every refresh session of the user and blacklists
// their session IDs, so already-issued access tokens are rejected too. SCAN is
// not atomic: a login that happens concurrently may survive this sweep.
func (as *authService) revokeUserSessions(ctx context.Context, log *logrus.Entry, userID uuid.UUID, currentSessionID string) error {
	prefix := "session:" + userID.String() + ":"

	iter := as.Redis.Scan(ctx, 0, prefix+"*", 100).Iterator()
	sessionIDs := make(map[string]struct{})
	for iter.Next(ctx) {
		sessionIDs[strings.TrimPrefix(iter.Val(), prefix)] = struct{}{}
	}
	if err := iter.Err(); err != nil {
		return err
	}

	// Include the current session explicitly in case it is no longer in Redis.
	if currentSessionID != "" {
		sessionIDs[currentSessionID] = struct{}{}
	}
	if len(sessionIDs) == 0 {
		return nil
	}

	// The blacklist only has to outlive access tokens; refresh tokens die with
	// their session key. One minute covers clock skew.
	ttl := as.Tokenizer.AccessExpiry() + time.Minute

	pipe := as.Redis.Pipeline()
	for sessionID := range sessionIDs {
		pipe.Del(ctx, prefix+sessionID)
		pipe.Set(ctx, "blacklist:session:"+sessionID, "revoked", ttl)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	log.WithField("revoked_sessions", len(sessionIDs)).Info("revoked user sessions")
	return nil
}

func (as *authService) createSession(ctx context.Context, log *logrus.Entry, userID, email, role string) (*model.TokenPairRes, error) {
	sessionID := uuid.New().String()
	tokenPair, err := as.Tokenizer.GenerateTokenPair(jwt.UserClaims{
		SessionID: sessionID,
		UserID:    userID,
		Email:     email,
		Role:      strings.ToLower(role),
	})
	if err != nil {
		log.WithError(err).Error("failed to generate token")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to generate token")
	}

	refreshTokenHash := jwt.HashToken(tokenPair.RefreshToken)
	sessionKey := fmt.Sprintf("session:%s:%s", userID, sessionID)
	if err := as.Redis.Set(ctx, sessionKey, refreshTokenHash, as.Tokenizer.RefreshExpiry()).Err(); err != nil {
		log.WithError(err).Error("failed to store session in redis")
		return nil, apperrors.Wrap(err, http.StatusBadGateway, "failed to store session")
	}

	return &model.TokenPairRes{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
	}, nil
}

type signupKeys struct {
	Pending     string
	OTP         string
	Attempts    string
	ResendCount string
}

func signupKeysFor(email string) signupKeys {
	return signupKeys{
		Pending:     "signup:pending:" + email,
		OTP:         "signup:otp:" + email,
		Attempts:    "signup:attempts:" + email,
		ResendCount: "signup:resend:" + email,
	}
}
