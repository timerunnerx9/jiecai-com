package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	ErrWeChatNotConfigured = errors.New("wechat not configured")
	ErrWeChatStateInvalid  = errors.New("invalid wechat state")
	ErrWeChatExchange      = errors.New("wechat token exchange failed")
)

type WeChatConfig struct {
	AppID       string
	AppSecret   string
	RedirectURI string
	WebOrigin   string
}

func LoadWeChatConfig() WeChatConfig {
	redirect := os.Getenv("WECHAT_REDIRECT_URI")
	if redirect == "" {
		redirect = "http://localhost:8080/api/auth/wechat/callback"
	}
	web := os.Getenv("JIECAI_WEB_ORIGIN")
	if web == "" {
		web = "http://localhost:3000"
	}
	return WeChatConfig{
		AppID:       strings.TrimSpace(os.Getenv("WECHAT_APP_ID")),
		AppSecret:   strings.TrimSpace(os.Getenv("WECHAT_APP_SECRET")),
		RedirectURI: redirect,
		WebOrigin:   strings.TrimRight(web, "/"),
	}
}

func (c WeChatConfig) Enabled() bool {
	return c.AppID != "" && c.AppSecret != ""
}

type wechatState struct {
	Next      string
	ExpiresAt time.Time
}

type WeChatOAuth struct {
	cfg    WeChatConfig
	states sync.Map
	client *http.Client
}

func NewWeChatOAuth(cfg WeChatConfig) *WeChatOAuth {
	return &WeChatOAuth{
		cfg: cfg,
		client: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

func (w *WeChatOAuth) Config() WeChatConfig {
	return w.cfg
}

func (w *WeChatOAuth) AuthURL(next string) (string, error) {
	if !w.cfg.Enabled() {
		return "", ErrWeChatNotConfigured
	}
	if next == "" || !strings.HasPrefix(next, "/") {
		next = "/"
	}
	state, err := randomState()
	if err != nil {
		return "", err
	}
	w.states.Store(state, wechatState{
		Next:      next,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	})

	q := url.Values{}
	q.Set("appid", w.cfg.AppID)
	q.Set("redirect_uri", w.cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "snsapi_login")
	q.Set("state", state)
	return "https://open.weixin.qq.com/connect/qrconnect?" + q.Encode() + "#wechat_redirect", nil
}

func (w *WeChatOAuth) ConsumeState(state string) (string, error) {
	v, ok := w.states.Load(state)
	if !ok {
		return "", ErrWeChatStateInvalid
	}
	w.states.Delete(state)
	st := v.(wechatState)
	if time.Now().After(st.ExpiresAt) {
		return "", ErrWeChatStateInvalid
	}
	return st.Next, nil
}

type wechatTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
	UnionID      string `json:"unionid"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

type wechatUserInfo struct {
	OpenID     string `json:"openid"`
	Nickname   string `json:"nickname"`
	HeadImgURL string `json:"headimgurl"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (w *WeChatOAuth) ExchangeCode(code string) (openID, nickname string, err error) {
	if !w.cfg.Enabled() {
		return "", "", ErrWeChatNotConfigured
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", "", ErrWeChatExchange
	}

	tokenURL := "https://api.weixin.qq.com/sns/oauth2/access_token?" + url.Values{
		"appid":      {w.cfg.AppID},
		"secret":     {w.cfg.AppSecret},
		"code":       {code},
		"grant_type": {"authorization_code"},
	}.Encode()

	var token wechatTokenResponse
	if err := w.getJSON(tokenURL, &token); err != nil {
		return "", "", err
	}
	if token.ErrCode != 0 || token.OpenID == "" || token.AccessToken == "" {
		return "", "", fmt.Errorf("%w: %s", ErrWeChatExchange, token.ErrMsg)
	}

	nickname = "微信用户"
	infoURL := "https://api.weixin.qq.com/sns/userinfo?" + url.Values{
		"access_token": {token.AccessToken},
		"openid":       {token.OpenID},
		"lang":         {"zh_CN"},
	}.Encode()
	var info wechatUserInfo
	if err := w.getJSON(infoURL, &info); err == nil && info.ErrCode == 0 {
		if strings.TrimSpace(info.Nickname) != "" {
			nickname = info.Nickname
		}
	}

	return token.OpenID, nickname, nil
}

func (w *WeChatOAuth) FrontendCallbackURL(token, next string) string {
	if next == "" || !strings.HasPrefix(next, "/") {
		next = "/"
	}
	q := url.Values{}
	q.Set("token", token)
	q.Set("next", next)
	return w.cfg.WebOrigin + "/auth/wechat/callback?" + q.Encode()
}

func (w *WeChatOAuth) FrontendErrorURL(message string) string {
	q := url.Values{}
	q.Set("error", message)
	return w.cfg.WebOrigin + "/auth/wechat/callback?" + q.Encode()
}

func (w *WeChatOAuth) getJSON(rawURL string, dest any) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	res, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dest)
}

func randomState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
