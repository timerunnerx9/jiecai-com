package auth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/validate"
)

type ctxKey int

const userKey ctxKey = 1

func WithUser(ctx context.Context, u *store.User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func UserFromContext(ctx context.Context) *store.User {
	u, _ := ctx.Value(userKey).(*store.User)
	return u
}

var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrEmailOrPhoneRequired = errors.New("email or phone required")
	ErrPasswordRequired     = errors.New("password required")
	ErrWeChatOpenIDRequired = errors.New("wechat open id required")
	ErrConflict             = errors.New("account already exists")
	ErrPasswordNotAllowed   = errors.New("password change not allowed")
	ErrWeakPassword         = errors.New("password too short")
	ErrNameRequired         = errors.New("name required")
	ErrInvalidLocale        = errors.New("invalid locale")
)

type Service struct {
	store  *store.Store
	secret []byte
}

type Claims struct {
	UserID string `json:"uid"`
	jwt.RegisteredClaims
}

type PublicUser struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	AuthProvider string    `json:"authProvider"`
	IsVolunteer  bool      `json:"isVolunteer"`
	Locale       string    `json:"locale,omitempty"`
	CreatedAt    time.Time `json:"createdAt,omitempty"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty"`
}

type AuthResponse struct {
	Token string     `json:"token"`
	User  PublicUser `json:"user"`
}

func NewService(s *store.Store) *Service {
	secret := os.Getenv("JIECAI_JWT_SECRET")
	if secret == "" {
		secret = "jiecai-dev-secret-change-me"
	}
	return &Service{store: s, secret: []byte(secret)}
}

func toPublic(u *store.User) PublicUser {
	locale := u.Locale
	if locale == "" {
		locale = "zh"
	}
	return PublicUser{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		Phone:        u.Phone,
		AuthProvider: u.AuthProvider,
		IsVolunteer:  u.IsVolunteer,
		Locale:       locale,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeLocale(locale string) (string, error) {
	locale = strings.ToLower(strings.TrimSpace(locale))
	if locale == "" {
		return "zh", nil
	}
	if locale != "zh" && locale != "en" {
		return "", ErrInvalidLocale
	}
	return locale, nil
}

func (s *Service) issueToken(userID string) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "jiecai.com",
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.secret)
}

func (s *Service) ParseToken(token string) (string, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return "", ErrInvalidCredentials
	}
	return claims.UserID, nil
}

func (s *Service) UserFromRequest(r *http.Request) (*store.User, error) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return nil, ErrInvalidCredentials
	}
	userID, err := s.ParseToken(strings.TrimPrefix(h, "Bearer "))
	if err != nil {
		return nil, err
	}
	return s.store.GetUserByID(userID)
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (s *Service) Register(in RegisterInput) (*AuthResponse, error) {
	email := normalizeEmail(in.Email)
	phone := strings.TrimSpace(in.Phone)
	name := strings.TrimSpace(in.Name)
	if email == "" && phone == "" {
		return nil, ErrEmailOrPhoneRequired
	}
	if strings.TrimSpace(in.Password) == "" {
		return nil, ErrPasswordRequired
	}
	if err := validate.Password(in.Password); err != nil {
		return nil, err
	}
	if err := validate.Email(email); err != nil {
		return nil, err
	}
	if err := validate.Phone(phone); err != nil {
		return nil, err
	}
	if err := validate.Name(name); err != nil {
		return nil, err
	}
	if name == "" {
		name = "用户"
	}

	if email != "" {
		if _, err := s.store.GetUserByEmail(email); err == nil {
			return nil, ErrConflict
		} else if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
	}
	if phone != "" {
		if _, err := s.store.GetUserByPhone(phone); err == nil {
			return nil, ErrConflict
		} else if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	u := &store.User{
		ID:           uuid.NewString(),
		Name:         name,
		Email:        email,
		Phone:        phone,
		AuthProvider: "password",
		PasswordHash: string(hash),
		Locale:       "zh",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreateUser(u); err != nil {
		if store.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, User: toPublic(u)}, nil
}

type LoginInput struct {
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}

func (s *Service) Login(in LoginInput) (*AuthResponse, error) {
	email := normalizeEmail(in.Email)
	phone := strings.TrimSpace(in.Phone)
	if email == "" && phone == "" {
		return nil, ErrEmailOrPhoneRequired
	}
	if strings.TrimSpace(in.Password) == "" {
		return nil, ErrPasswordRequired
	}

	var (
		u   *store.User
		err error
	)
	if email != "" {
		u, err = s.store.GetUserByEmail(email)
	} else {
		u, err = s.store.GetUserByPhone(phone)
	}
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if u.AuthProvider != "password" || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, User: toPublic(u)}, nil
}

type GoogleInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GoogleSignIn is a simplified Google sign-in for local/demo use.
// Production should verify a Google ID token with Google's APIs.
func (s *Service) GoogleSignIn(in GoogleInput) (*AuthResponse, error) {
	email := normalizeEmail(in.Email)
	if email == "" {
		return nil, ErrEmailOrPhoneRequired
	}
	if err := validate.Email(email); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if err := validate.Name(name); err != nil {
		return nil, err
	}
	if name == "" {
		name = "Google 用户"
	}

	u, err := s.store.GetUserByEmail(email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, store.ErrNotFound) {
		now := time.Now().UTC()
		u = &store.User{
			ID:           uuid.NewString(),
			Name:         name,
			Email:        email,
			AuthProvider: "google",
			Locale:       "zh",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.store.CreateUser(u); err != nil {
			if store.IsUniqueViolation(err) {
				return nil, ErrConflict
			}
			return nil, err
		}
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, User: toPublic(u)}, nil
}

type WeChatInput struct {
	Name   string `json:"name"`
	OpenID string `json:"openId"`
}

// WeChatSignIn is a simplified WeChat sign-in for local/demo use.
// Production should exchange a WeChat OAuth code for openid via WeChat Open Platform.
func (s *Service) WeChatSignIn(in WeChatInput) (*AuthResponse, error) {
	openID := strings.TrimSpace(in.OpenID)
	if openID == "" {
		return nil, ErrWeChatOpenIDRequired
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "微信用户"
	}

	u, err := s.store.GetUserByWeChatOpenID(openID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if errors.Is(err, store.ErrNotFound) {
		now := time.Now().UTC()
		u = &store.User{
			ID:           uuid.NewString(),
			Name:         name,
			WeChatOpenID: openID,
			AuthProvider: "wechat",
			Locale:       "zh",
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.store.CreateUser(u); err != nil {
			return nil, err
		}
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: token, User: toPublic(u)}, nil
}

type UpdateProfileInput struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Locale string `json:"locale"`
}

func (s *Service) UpdateProfile(userID string, in UpdateProfileInput) (*PublicUser, error) {
	u, err := s.store.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrNameRequired
	}
	locale, err := normalizeLocale(in.Locale)
	if err != nil {
		return nil, err
	}
	email := normalizeEmail(in.Email)
	phone := strings.TrimSpace(in.Phone)

	if email != "" {
		taken, err := s.store.EmailTakenByOther(email, userID)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, ErrConflict
		}
	}
	if phone != "" {
		taken, err := s.store.PhoneTakenByOther(phone, userID)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, ErrConflict
		}
	}

	u.Name = name
	u.Email = email
	u.Phone = phone
	u.Locale = locale
	if err := s.store.UpdateUserProfile(u); err != nil {
		if store.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	pub := toPublic(u)
	return &pub, nil
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (s *Service) ChangePassword(userID string, in ChangePasswordInput) error {
	u, err := s.store.GetUserByID(userID)
	if err != nil {
		return err
	}
	if u.AuthProvider != "password" || strings.TrimSpace(u.PasswordHash) == "" {
		return ErrPasswordNotAllowed
	}
	if strings.TrimSpace(in.CurrentPassword) == "" || strings.TrimSpace(in.NewPassword) == "" {
		return ErrPasswordRequired
	}
	if len([]rune(strings.TrimSpace(in.NewPassword))) < 6 {
		return ErrWeakPassword
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.CurrentPassword)) != nil {
		return ErrInvalidCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.store.UpdateUserPassword(userID, string(hash))
}
