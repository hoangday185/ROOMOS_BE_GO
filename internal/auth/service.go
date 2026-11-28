package auth

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/roomos/api/config"
	"github.com/roomos/api/pkg/apperror"
	"github.com/roomos/api/pkg/middleware"
)

const defaultDeviceID = "web"

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Register(ctx context.Context, req RegisterReq) (*AccountResp, error) {
	existing, err := s.repo.FindAccountByPhone(ctx, req.Phone)
	if err == nil && existing != nil {
		return nil, apperror.New(apperror.ErrConflict, "Số điện thoại đã được đăng ký")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi xử lý mật khẩu")
	}

	account, err := s.repo.CreateAccount(ctx, req.Phone, string(hash), req.FullName, "LANDLORD")
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Không thể tạo tài khoản")
	}

	return toAccountResp(account), nil
}

func (s *Service) Login(ctx context.Context, req LoginReq) (*TokenPair, error) {
	account, err := s.repo.FindAccountByPhone(ctx, req.Phone)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperror.New(apperror.ErrUnauthorized, "Số điện thoại hoặc mật khẩu không đúng")
		}
		return nil, apperror.New(apperror.ErrInternal, "Lỗi hệ thống")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperror.New(apperror.ErrUnauthorized, "Số điện thoại hoặc mật khẩu không đúng")
	}

	accountIDStr := uuidToString(account.ID.Bytes)
	return s.issueTokenPair(ctx, accountIDStr, account.Role)
}

func (s *Service) Refresh(ctx context.Context, req RefreshReq) (*TokenPair, error) {
	hash := hashToken(req.RefreshToken)
	rt, err := s.repo.FindRefreshToken(ctx, hash)
	if err != nil {
		return nil, apperror.New(apperror.ErrUnauthorized, "Refresh token không hợp lệ hoặc đã hết hạn")
	}

	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi hệ thống")
	}

	accountIDStr := uuidToString(rt.AccountID.Bytes)
	account, err := s.repo.GetAccountByID(ctx, accountIDStr)
	if err != nil {
		return nil, apperror.New(apperror.ErrUnauthorized, "Tài khoản không tồn tại")
	}

	return s.issueTokenPair(ctx, accountIDStr, account.Role)
}

func (s *Service) Logout(ctx context.Context, req LogoutReq) error {
	hash := hashToken(req.RefreshToken)
	return s.repo.RevokeRefreshToken(ctx, hash)
}

func (s *Service) issueTokenPair(ctx context.Context, accountID, role string) (*TokenPair, error) {
	now := time.Now()

	claims := middleware.Claims{
		AccountID: accountID,
		Role:      role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   accountID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.JWTAccessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi tạo token")
	}

	refreshRaw := fmt.Sprintf("%s-%d", accountID, now.UnixNano())
	refreshHash := hashToken(refreshRaw)
	expiresAt := now.Add(s.cfg.JWTRefreshTTL)

	if err := s.repo.CreateRefreshToken(ctx, refreshHash, defaultDeviceID, accountID, expiresAt); err != nil {
		return nil, apperror.New(apperror.ErrInternal, "Lỗi lưu refresh token")
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshRaw,
	}, nil
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", h)
}

func toAccountResp(a *Account) *AccountResp {
	fullName := ""
	if a.FullName != nil {
		fullName = *a.FullName
	}
	return &AccountResp{
		ID:       uuidToString(a.ID.Bytes),
		Phone:    a.Phone,
		FullName: fullName,
		Role:     a.Role,
	}
}

func uuidToString(b [16]byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
