package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/help"
	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/volunteer"
)

type server struct {
	auth      *auth.Service
	wechat    *auth.WeChatOAuth
	help      *help.Service
	volunteer *volunteer.Service
	store     *store.Store
}

func main() {
	dbPath := os.Getenv("JIECAI_DB")
	if dbPath == "" {
		dbPath = filepath.Join(".", "jiecai.db")
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()

	wechatCfg := auth.LoadWeChatConfig()
	s := &server{
		auth:      auth.NewService(st),
		wechat:    auth.NewWeChatOAuth(wechatCfg),
		help:      help.NewService(st),
		volunteer: volunteer.NewService(st),
		store:     st,
	}
	if wechatCfg.Enabled() {
		log.Printf("wechat oauth enabled (appid=%s)", wechatCfg.AppID)
	} else {
		log.Printf("wechat oauth disabled — set WECHAT_APP_ID and WECHAT_APP_SECRET")
	}

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api", func(api chi.Router) {
		api.Post("/auth/register", s.handleRegister)
		api.Post("/auth/login", s.handleLogin)
		api.Post("/auth/google", s.handleGoogle)
		api.Get("/auth/wechat/status", s.handleWeChatStatus)
		api.Get("/auth/wechat/start", s.handleWeChatStart)
		api.Get("/auth/wechat/callback", s.handleWeChatCallback)
		api.Post("/auth/wechat", s.handleWeChatDemo)
		api.Post("/help-requests", s.handleCreateHelp)

		api.Group(func(priv chi.Router) {
			priv.Use(s.requireAuth)
			priv.Get("/me", s.handleMe)
			priv.Post("/volunteer/signup", s.handleVolunteerSignup)
			priv.Get("/volunteer/me", s.handleVolunteerMe)

			priv.Group(func(vol chi.Router) {
				vol.Use(s.requireVolunteer)
				vol.Get("/help-requests", s.handleListHelp)
				vol.Get("/help-requests/{id}", s.handleGetHelp)
				vol.Patch("/help-requests/{id}", s.handleUpdateHelp)
			})
		})
	})

	addr := os.Getenv("JIECAI_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("jiecai api listening on %s (db=%s)", addr, dbPath)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func (s *server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.auth.UserFromRequest(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "请先登录")
			return
		}
		ctx := auth.WithUser(r.Context(), u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *server) requireVolunteer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		if u == nil || !u.IsVolunteer {
			writeError(w, http.StatusForbidden, "仅志愿者可访问")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in auth.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	out, err := s.auth.Register(in)
	if err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in auth.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	out, err := s.auth.Login(in)
	if err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) handleGoogle(w http.ResponseWriter, r *http.Request) {
	var in auth.GoogleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	out, err := s.auth.GoogleSignIn(in)
	if err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) handleWeChatStatus(w http.ResponseWriter, r *http.Request) {
	mode := "demo"
	if s.wechat.Config().Enabled() {
		mode = "oauth"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": true,
		"mode":    mode,
	})
}

func (s *server) handleWeChatDemo(w http.ResponseWriter, r *http.Request) {
	if s.wechat.Config().Enabled() {
		writeError(w, http.StatusBadRequest, "已配置正式微信登录，请使用扫码授权")
		return
	}
	var in auth.WeChatInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	out, err := s.auth.WeChatSignIn(in)
	if err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) handleWeChatStart(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")
	authURL, err := s.wechat.AuthURL(next)
	if err != nil {
		if errors.Is(err, auth.ErrWeChatNotConfigured) {
			writeError(w, http.StatusServiceUnavailable, "尚未配置微信登录（需要 WECHAT_APP_ID / WECHAT_APP_SECRET）")
			return
		}
		writeError(w, http.StatusInternalServerError, "无法发起微信登录")
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (s *server) handleWeChatCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	if code == "" {
		http.Redirect(w, r, s.wechat.FrontendErrorURL("微信授权已取消"), http.StatusFound)
		return
	}
	next, err := s.wechat.ConsumeState(state)
	if err != nil {
		http.Redirect(w, r, s.wechat.FrontendErrorURL("登录状态已失效，请重试"), http.StatusFound)
		return
	}
	openID, nickname, err := s.wechat.ExchangeCode(code)
	if err != nil {
		http.Redirect(w, r, s.wechat.FrontendErrorURL("微信登录失败，请重试"), http.StatusFound)
		return
	}
	out, err := s.auth.WeChatSignIn(auth.WeChatInput{Name: nickname, OpenID: openID})
	if err != nil {
		http.Redirect(w, r, s.wechat.FrontendErrorURL("创建会话失败"), http.StatusFound)
		return
	}
	http.Redirect(w, r, s.wechat.FrontendCallbackURL(out.Token, next), http.StatusFound)
}

func (s *server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"user": auth.PublicUser{
			ID:           u.ID,
			Name:         u.Name,
			Email:        u.Email,
			Phone:        u.Phone,
			AuthProvider: u.AuthProvider,
			IsVolunteer:  u.IsVolunteer,
		},
	})
}

func (s *server) handleCreateHelp(w http.ResponseWriter, r *http.Request) {
	userID := ""
	if u, err := s.auth.UserFromRequest(r); err == nil && u != nil {
		userID = u.ID
	}
	var in help.CreateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	req, err := s.help.Create(userID, in)
	if err != nil {
		switch {
		case errors.Is(err, help.ErrStoryRequired):
			writeError(w, http.StatusBadRequest, "请描述发生了什么")
		case errors.Is(err, help.ErrPhoneRequired):
			writeError(w, http.StatusBadRequest, "请填写电话号码")
		default:
			writeError(w, http.StatusInternalServerError, "提交失败")
		}
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (s *server) handleListHelp(w http.ResponseWriter, r *http.Request) {
	items, err := s.help.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *server) handleGetHelp(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, err := s.help.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "未找到请求")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *server) handleUpdateHelp(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in help.UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	item, err := s.help.Update(id, in)
	if err != nil {
		if errors.Is(err, help.ErrInvalidStatus) {
			writeError(w, http.StatusBadRequest, "无效状态")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "未找到请求")
			return
		}
		writeError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *server) handleVolunteerSignup(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	var in volunteer.SignupInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	v, err := s.volunteer.Signup(u.ID, in)
	if err != nil {
		switch {
		case errors.Is(err, volunteer.ErrNameRequired):
			writeError(w, http.StatusBadRequest, "请填写姓名")
		case errors.Is(err, volunteer.ErrPhoneRequired):
			writeError(w, http.StatusBadRequest, "请填写电话")
		default:
			writeError(w, http.StatusInternalServerError, "注册失败")
		}
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (s *server) handleVolunteerMe(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	v, err := s.volunteer.Get(u.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "尚未完成志愿者注册")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func mapAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrEmailOrPhoneRequired):
		writeError(w, http.StatusBadRequest, "请填写邮箱或电话")
	case errors.Is(err, auth.ErrPasswordRequired):
		writeError(w, http.StatusBadRequest, "请填写密码")
	case errors.Is(err, auth.ErrWeChatOpenIDRequired):
		writeError(w, http.StatusBadRequest, "请完成微信登录")
	case errors.Is(err, auth.ErrConflict):
		writeError(w, http.StatusConflict, "账号已存在")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "账号或密码错误")
	default:
		writeError(w, http.StatusInternalServerError, "服务器错误")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
