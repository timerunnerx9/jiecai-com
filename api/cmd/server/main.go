package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/google/uuid"

	"jiecai.com/api/internal/auth"
	"jiecai.com/api/internal/help"
	"jiecai.com/api/internal/store"
	"jiecai.com/api/internal/validate"
	"jiecai.com/api/internal/volunteer"
)

type server struct {
	auth      *auth.Service
	wechat    *auth.WeChatOAuth
	help      *help.Service
	volunteer *volunteer.Service
	store     *store.Store
	admins    map[string]struct{}
}

func main() {
	if err := requirePostgresOnRender(); err != nil {
		log.Fatal(err)
	}

	st, err := store.OpenFromEnv(filepath.Join(".", "jiecai.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()
	log.Printf("db driver=%s", st.Driver())

	wechatCfg := auth.LoadWeChatConfig()
	s := newServer(st, wechatCfg)
	if wechatCfg.Enabled() {
		log.Printf("wechat oauth enabled (appid=%s)", wechatCfg.AppID)
	} else {
		log.Printf("wechat oauth disabled — set WECHAT_APP_ID and WECHAT_APP_SECRET")
	}
	if len(s.admins) > 0 {
		log.Printf("admin emails configured (%d)", len(s.admins))
	}

	r := s.routes()
	addr := listenAddr()
	log.Printf("jiecai api listening on %s (driver=%s)", addr, st.Driver())
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func newServer(st *store.Store, wechatCfg auth.WeChatConfig) *server {
	return &server{
		auth:      auth.NewService(st),
		wechat:    auth.NewWeChatOAuth(wechatCfg),
		help:      help.NewService(st),
		volunteer: volunteer.NewService(st),
		store:     st,
		admins:    loadAdminEmails(),
	}
}

func loadAdminEmails() map[string]struct{} {
	raw := strings.TrimSpace(os.Getenv("JIECAI_ADMIN_EMAILS"))
	out := make(map[string]struct{})
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		email := strings.ToLower(strings.TrimSpace(part))
		if email == "" {
			continue
		}
		out[email] = struct{}{}
	}
	return out
}

func (s *server) isAdminEmail(email string) bool {
	if len(s.admins) == 0 {
		return false
	}
	_, ok := s.admins[strings.ToLower(strings.TrimSpace(email))]
	return ok
}

func (s *server) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	// RealIP rewrites RemoteAddr when X-Forwarded-For / X-Real-IP is present
	// (Render / Next proxy). ClientIPFromRemoteAddr then stores that peer for
	// httprate keys. IPv6 clients are bucketed by /64 via CanonicalizeIP.
	r.Use(chimw.ClientIPFromRemoteAddr)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	origins := allowedOrigins()
	log.Printf("cors origins=%s", strings.Join(origins, ","))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/health/ready", func(w http.ResponseWriter, _ *http.Request) {
		if err := s.store.Ping(); err != nil {
			log.Printf("health ready: %v", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "unavailable",
				"db":     s.store.Driver(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"db":     s.store.Driver(),
		})
	})

	r.Route("/api", func(api chi.Router) {
		// Per-route limiters (separate counters). Auth is stricter than form posts.
		api.With(limitByClientIP(10, time.Minute)).Post("/auth/register", s.handleRegister)
		api.With(limitByClientIP(10, time.Minute)).Post("/auth/login", s.handleLogin)
		api.Get("/auth/demo-status", s.handleDemoStatus)
		api.Post("/auth/google", s.handleGoogle)
		api.Get("/auth/wechat/status", s.handleWeChatStatus)
		api.Get("/auth/wechat/start", s.handleWeChatStart)
		api.Get("/auth/wechat/callback", s.handleWeChatCallback)
		api.Post("/auth/wechat", s.handleWeChatDemo)
		api.With(limitByClientIP(10, time.Minute)).Post("/help-requests", s.handleCreateHelp)
		api.Get("/feature-requests", s.handleListFeatureRequests)
		api.With(limitByClientIP(20, time.Minute)).Post("/feature-requests", s.handleCreateFeatureRequest)

		api.Group(func(priv chi.Router) {
			priv.Use(s.requireAuth)
			priv.Get("/me", s.handleMe)
			priv.Patch("/me", s.handleUpdateMe)
			priv.Post("/me/password", s.handleChangePassword)
			priv.Get("/me/help-requests", s.handleListMyHelp)
			priv.Post("/volunteer/signup", s.handleVolunteerSignup)
			priv.Get("/volunteer/me", s.handleVolunteerMe)
			priv.Patch("/volunteer/me", s.handleVolunteerUpdateLanguages)
			priv.Post("/volunteer/me/confidentiality", s.handleAcceptConfidentiality)

			priv.Group(func(vol chi.Router) {
				vol.Use(s.requireApprovedVolunteer)
				vol.Get("/help-requests", s.handleListHelp)
				vol.Get("/help-requests/{id}", s.handleGetHelp)
				vol.Patch("/help-requests/{id}", s.handleUpdateHelp)
				vol.Patch("/help-requests/{id}/stage", s.handleUpdateHelpStage)
				vol.Post("/help-requests/{id}/notes", s.handleAddNote)
				vol.Post("/help-requests/{id}/join", s.handleJoinHelp)
				vol.Get("/volunteer/stats", s.handleVolunteerStats)
			})

			priv.Group(func(adm chi.Router) {
				adm.Use(s.requireAdmin)
				adm.Get("/admin/volunteers", s.handleAdminListVolunteers)
				adm.Post("/admin/volunteers/{id}/approve", s.handleAdminApproveVolunteer)
				adm.Post("/admin/volunteers/{id}/reject", s.handleAdminRejectVolunteer)

			})
		})
	})

	return r
}

// listenAddr uses JIECAI_ADDR when it is set, so a local override stays on
// :8080 even if PORT is present. Render does not set JIECAI_ADDR; it injects
// PORT, and that becomes the bind address. With neither variable, the process
// listens on :8080.
func listenAddr() string {
	if addr := strings.TrimSpace(os.Getenv("JIECAI_ADDR")); addr != "" {
		return addr
	}
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		return ":8080"
	}
	if strings.Contains(port, ":") {
		return port
	}
	return ":" + port
}

// demoAuthEnabled gates unverified Google/WeChat demo sign-in.
// Default off. Enable only for local/dev with JIECAI_ENABLE_DEMO_AUTH=1|true|yes|on.
func demoAuthEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("JIECAI_ENABLE_DEMO_AUTH")))
	switch v {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// allowedOrigins reads JIECAI_CORS_ORIGINS (comma-separated). When unset, the
// browser may call the API from local Next and from the Vercel site. The
// same-origin Next rewrite does not need CORS.
func allowedOrigins() []string {
	const fallback = "http://localhost:3000,http://127.0.0.1:3000,https://jiecai-com.vercel.app"
	raw := strings.TrimSpace(os.Getenv("JIECAI_CORS_ORIGINS"))
	if raw == "" {
		raw = fallback
	}
	var out []string
	seen := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimRight(strings.TrimSpace(part), "/")
		if origin == "" {
			continue
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		out = append(out, origin)
	}
	if len(out) == 0 {
		return []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
			"https://jiecai-com.vercel.app",
		}
	}
	return out
}

// Render's disk is wiped on restart and on idle spin-down. SQLite would drop
// help requests. The process must have DATABASE_URL there.
func requirePostgresOnRender() error {
	onRender := strings.EqualFold(strings.TrimSpace(os.Getenv("RENDER")), "true")
	if onRender && strings.TrimSpace(os.Getenv("DATABASE_URL")) == "" {
		return errors.New("DATABASE_URL is required on Render; the disk is ephemeral, so do not use SQLite")
	}
	return nil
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

func (s *server) requireApprovedVolunteer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		if u == nil {
			writeError(w, http.StatusForbidden, "仅志愿者可访问")
			return
		}
		if s.isAdminEmail(u.Email) {
			next.ServeHTTP(w, r)
			return
		}
		if !u.IsVolunteer {
			writeError(w, http.StatusForbidden, "仅志愿者可访问")
			return
		}
		v, err := s.store.GetVolunteer(u.ID)
		if err != nil {
			writeError(w, http.StatusForbidden, "仅志愿者可访问")
			return
		}
		switch v.Status {
		case store.VolunteerStatusApproved:
			next.ServeHTTP(w, r)
		case store.VolunteerStatusPending:
			writeError(w, http.StatusForbidden, "志愿者资格待审核，通过后方可访问求助信息")
		case store.VolunteerStatusRejected:
			writeError(w, http.StatusForbidden, "志愿者申请未通过，无法访问求助信息")
		default:
			writeError(w, http.StatusForbidden, "志愿者资格待审核，通过后方可访问求助信息")
		}
	})
}

func (s *server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := auth.UserFromContext(r.Context())
		if u == nil || !s.isAdminEmail(u.Email) {
			writeError(w, http.StatusForbidden, "仅管理员可访问")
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

func (s *server) handleDemoStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": demoAuthEnabled(),
	})
}

func (s *server) handleGoogle(w http.ResponseWriter, r *http.Request) {
	if !demoAuthEnabled() {
		writeError(w, http.StatusForbidden, "演示登录已关闭")
		return
	}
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
	if s.wechat.Config().Enabled() {
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled": true,
			"mode":    "oauth",
		})
		return
	}
	if !demoAuthEnabled() {
		writeJSON(w, http.StatusOK, map[string]any{
			"enabled": false,
			"mode":    "demo",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": true,
		"mode":    "demo",
	})
}

func (s *server) handleWeChatDemo(w http.ResponseWriter, r *http.Request) {
	if s.wechat.Config().Enabled() {
		writeError(w, http.StatusBadRequest, "已配置正式微信登录，请使用扫码授权")
		return
	}
	if !demoAuthEnabled() {
		writeError(w, http.StatusForbidden, "演示登录已关闭")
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
	locale := u.Locale
	if locale == "" {
		locale = "zh"
	}
	volunteerStatus := ""
	if v, err := s.store.GetVolunteer(u.ID); err == nil && v != nil {
		volunteerStatus = v.Status
	}
	isAdmin := s.isAdminEmail(u.Email)
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":           u.ID,
			"name":         u.Name,
			"email":        u.Email,
			"phone":        u.Phone,
			"authProvider": u.AuthProvider,
			"isVolunteer":  u.IsVolunteer,
			"isAdmin":      s.isAdminEmail(u.Email),
			"locale":       locale,
			"createdAt":    u.CreatedAt,
			"updatedAt":    u.UpdatedAt,
		},
		"volunteerStatus": volunteerStatus,
		"isAdmin":         isAdmin,
	})
}

func (s *server) handleListMyHelp(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	q := r.URL.Query()
	page := 1
	pageSize := 20
	if v := q.Get("page"); v != "" {
		fmt.Sscanf(v, "%d", &page)
	}
	if v := q.Get("pageSize"); v != "" {
		fmt.Sscanf(v, "%d", &pageSize)
	}
	res, err := s.help.ListMine(u.ID, page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载失败")
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	var in auth.UpdateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	out, err := s.auth.UpdateProfile(u.ID, in)
	if err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": out})
}

func (s *server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	var in auth.ChangePasswordInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	if err := s.auth.ChangePassword(u.ID, in); err != nil {
		mapAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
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
		case errors.Is(err, help.ErrConsentRequired):
			writeError(w, http.StatusBadRequest, "请勾选全部同意项后再提交")
		case errors.Is(err, help.ErrSubmitterRoleRequired):
			writeError(w, http.StatusBadRequest, "请选择你是受害人本人还是已获授权")
		case errors.Is(err, validate.ErrInvalidState):
			writeError(w, http.StatusBadRequest, "请选择有效的州")
		case errors.Is(err, validate.ErrInvalidEmail), errors.Is(err, validate.ErrEmailTooLong):
			writeError(w, http.StatusBadRequest, "邮箱格式不正确")
		case errors.Is(err, validate.ErrPhoneTooLong):
			writeError(w, http.StatusBadRequest, "电话号码过长")
		case errors.Is(err, validate.ErrNameTooLong):
			writeError(w, http.StatusBadRequest, "姓名过长")
		case errors.Is(err, validate.ErrCityTooLong):
			writeError(w, http.StatusBadRequest, "城市名过长")
		default:
			writeError(w, http.StatusInternalServerError, "提交失败")
		}
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

func (s *server) handleListHelp(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	q := r.URL.Query()
	page := 1
	pageSize := 10
	if v := q.Get("page"); v != "" {
		fmt.Sscanf(v, "%d", &page)
	}
	if v := q.Get("pageSize"); v != "" {
		fmt.Sscanf(v, "%d", &pageSize)
	}
	res, err := s.help.List(store.HelpListFilter{
		Query:    q.Get("q"),
		Status:   q.Get("status"),
		State:    q.Get("state"),
		Sort:     q.Get("sort"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载失败")
		return
	}
	writeJSON(w, http.StatusOK, s.presentHelpList(res, u))
}

func (s *server) handleGetHelp(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	id := chi.URLParam(r, "id")
	item, err := s.help.GetDetail(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "未找到请求")
		return
	}
	writeJSON(w, http.StatusOK, s.presentHelpDetail(item, u))
}

func (s *server) handleUpdateHelp(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	id := chi.URLParam(r, "id")
	var in help.UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	item, err := s.help.UpdateStatus(id, u.ID, in, s.isAdminUser(u))
	if err != nil {
		if errors.Is(err, help.ErrInvalidStatus) {
			writeError(w, http.StatusBadRequest, "无效状态")
			return
		}
		if errors.Is(err, help.ErrNotAssignee) {
			writeError(w, http.StatusForbidden, "仅已参与的志愿者可更新状态")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "未找到请求")
			return
		}
		writeError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	// Status updates must not silently join the volunteer; use POST .../join.
	writeJSON(w, http.StatusOK, s.presentHelpDetail(item, u))
}

func (s *server) handleUpdateHelpStage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	var in help.StageInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	item, err := s.help.UpdateStage(id, u.ID, s.volunteerDisplayName(u), in, s.isAdminUser(u))
	if err != nil {
		switch {
		case errors.Is(err, help.ErrInvalidStage):
			writeError(w, http.StatusBadRequest, "无效进度阶段")
		case errors.Is(err, help.ErrFilingNoteRequired):
			writeError(w, http.StatusBadRequest, "请确认报案由受害人本人提交或签字，并填写说明")
		case errors.Is(err, help.ErrNotAssignee):
			writeError(w, http.StatusForbidden, "仅已参与的志愿者可更新进度")
		case errors.Is(err, help.ErrNotVolunteer):
			writeError(w, http.StatusForbidden, "仅志愿者可访问")
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "未找到请求")
		default:
			writeError(w, http.StatusInternalServerError, "更新进度失败")
		}
		return
	}
	writeJSON(w, http.StatusOK, s.presentHelpDetail(item, u))
}

func (s *server) handleAddNote(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	var in help.NoteInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	item, err := s.help.AddNote(id, u.ID, s.volunteerDisplayName(u), in)
	if err != nil {
		if errors.Is(err, help.ErrNoteRequired) {
			writeError(w, http.StatusBadRequest, "请填写备注")
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "未找到请求")
			return
		}
		writeError(w, http.StatusInternalServerError, "添加备注失败")
		return
	}
	writeJSON(w, http.StatusCreated, s.presentHelpDetail(item, u))
}

func (s *server) handleJoinHelp(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	u := auth.UserFromContext(r.Context())
	if !s.hasConfidentiality(u) {
		writeError(w, http.StatusForbidden, "请先同意志愿者保密协议")
		return
	}
	item, err := s.help.Join(id, u.ID, s.volunteerDisplayName(u))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "未找到请求")
			return
		}
		writeError(w, http.StatusInternalServerError, "加入失败")
		return
	}
	writeJSON(w, http.StatusOK, s.presentHelpDetail(item, u))
}

func (s *server) handleVolunteerStats(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	stats, err := s.help.Stats(u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "统计加载失败")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *server) volunteerDisplayName(u *store.User) string {
	if v, err := s.volunteer.Get(u.ID); err == nil && strings.TrimSpace(v.FullName) != "" {
		return v.FullName
	}
	if strings.TrimSpace(u.Name) != "" {
		return u.Name
	}
	return "志愿者"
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
		if writeVolunteerLanguageError(w, err) {
			return
		}
		switch {
		case errors.Is(err, volunteer.ErrConfidentialityRequired):
			writeError(w, http.StatusBadRequest, "请先阅读并同意志愿者保密协议")
		case errors.Is(err, volunteer.ErrNameRequired):
			writeError(w, http.StatusBadRequest, "请填写姓名")
		case errors.Is(err, volunteer.ErrPhoneRequired):
			writeError(w, http.StatusBadRequest, "请填写电话")
		case errors.Is(err, volunteer.ErrStateRequired), errors.Is(err, validate.ErrInvalidState):
			writeError(w, http.StatusBadRequest, "请选择有效的州")
		case errors.Is(err, validate.ErrInvalidEmail), errors.Is(err, validate.ErrEmailTooLong):
			writeError(w, http.StatusBadRequest, "邮箱格式不正确")
		case errors.Is(err, validate.ErrPhoneTooLong):
			writeError(w, http.StatusBadRequest, "电话号码过长")
		case errors.Is(err, validate.ErrNameTooLong):
			writeError(w, http.StatusBadRequest, "姓名过长")
		case errors.Is(err, validate.ErrCityTooLong):
			writeError(w, http.StatusBadRequest, "城市名过长")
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

func (s *server) handleVolunteerUpdateLanguages(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFromContext(r.Context())
	var in volunteer.UpdateLanguagesInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	v, err := s.volunteer.UpdateLanguages(u.ID, in)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "尚未完成志愿者注册")
			return
		}
		if writeVolunteerLanguageError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *server) handleAdminListVolunteers(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := s.volunteer.List(status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载失败")
		return
	}
	if items == nil {
		items = []store.Volunteer{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *server) handleAdminApproveVolunteer(w http.ResponseWriter, r *http.Request) {
	s.handleAdminSetVolunteerStatus(w, r, store.VolunteerStatusApproved)
}

func (s *server) handleAdminRejectVolunteer(w http.ResponseWriter, r *http.Request) {
	s.handleAdminSetVolunteerStatus(w, r, store.VolunteerStatusRejected)
}

func (s *server) handleAdminSetVolunteerStatus(w http.ResponseWriter, r *http.Request, status string) {
	id := chi.URLParam(r, "id")
	v, err := s.volunteer.SetStatus(id, status)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "未找到志愿者")
			return
		}
		writeError(w, http.StatusInternalServerError, "更新失败")
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func writeVolunteerLanguageError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, volunteer.ErrLanguagesRequired):
		writeError(w, http.StatusBadRequest, "请至少选择一种语言")
	case errors.Is(err, volunteer.ErrLanguageInvalid):
		writeError(w, http.StatusBadRequest, "语言选项无效")
	case errors.Is(err, volunteer.ErrDialectsRequired):
		writeError(w, http.StatusBadRequest, "选择中文时请至少选择一种方言")
	case errors.Is(err, volunteer.ErrDialectInvalid):
		writeError(w, http.StatusBadRequest, "方言选项无效")
	case errors.Is(err, volunteer.ErrDialectOtherRequired):
		writeError(w, http.StatusBadRequest, "请填写其他方言说明")
	case errors.Is(err, volunteer.ErrDialectOtherLength):
		writeError(w, http.StatusBadRequest, "其他方言说明请控制在 40 字以内")
	default:
		return false
	}
	return true
}

func (s *server) handleListFeatureRequests(w http.ResponseWriter, _ *http.Request) {
	items, err := s.store.ListFeatureRequests()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *server) handleCreateFeatureRequest(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body       string `json:"body"`
		AuthorName string `json:"authorName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "无效请求")
		return
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		writeError(w, http.StatusBadRequest, "请写下你想要的功能")
		return
	}
	if len([]rune(body)) > 500 {
		writeError(w, http.StatusBadRequest, "内容太长，请控制在 500 字以内")
		return
	}
	name := strings.TrimSpace(in.AuthorName)
	if name == "" {
		name = "匿名"
	}
	if u, err := s.auth.UserFromRequest(r); err == nil && u != nil && strings.TrimSpace(u.Name) != "" {
		name = u.Name
	}
	item := &store.FeatureRequest{
		ID:         uuid.NewString(),
		Body:       body,
		AuthorName: name,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.store.CreateFeatureRequest(item); err != nil {
		writeError(w, http.StatusInternalServerError, "提交失败")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func mapAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrEmailOrPhoneRequired):
		writeError(w, http.StatusBadRequest, "请填写邮箱或电话")
	case errors.Is(err, auth.ErrPasswordRequired):
		writeError(w, http.StatusBadRequest, "请填写密码")
	case errors.Is(err, validate.ErrPasswordTooShort):
		writeError(w, http.StatusBadRequest, "密码至少 8 位")
	case errors.Is(err, validate.ErrInvalidEmail), errors.Is(err, validate.ErrEmailTooLong):
		writeError(w, http.StatusBadRequest, "邮箱格式不正确")
	case errors.Is(err, validate.ErrPhoneTooLong):
		writeError(w, http.StatusBadRequest, "电话号码过长")
	case errors.Is(err, validate.ErrNameTooLong):
		writeError(w, http.StatusBadRequest, "姓名过长")
	case errors.Is(err, auth.ErrWeChatOpenIDRequired):
		writeError(w, http.StatusBadRequest, "请完成微信登录")
	case errors.Is(err, auth.ErrNameRequired):
		writeError(w, http.StatusBadRequest, "请填写姓名")
	case errors.Is(err, auth.ErrInvalidLocale):
		writeError(w, http.StatusBadRequest, "不支持的语言")
	case errors.Is(err, auth.ErrWeakPassword):
		writeError(w, http.StatusBadRequest, "新密码至少 8 位")
	case errors.Is(err, auth.ErrPasswordNotAllowed):
		writeError(w, http.StatusBadRequest, "当前登录方式不支持修改密码")
	case errors.Is(err, auth.ErrConflict):
		writeError(w, http.StatusConflict, "邮箱或电话已被使用")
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

// limitByClientIP returns middleware that caps requests per client IP.
// Each call builds its own limiter so routes do not share a counter.
func limitByClientIP(requestLimit int, windowLength time.Duration) func(http.Handler) http.Handler {
	return httprate.LimitBy(requestLimit, windowLength, clientIPKey, httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
	}))
}

func clientIPKey(r *http.Request) (string, error) {
	ip := chimw.GetClientIP(r.Context())
	if ip == "" {
		ip = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(ip), nil
}
