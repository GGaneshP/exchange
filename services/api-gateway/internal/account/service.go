// Package account mediates Supabase Auth and narrowly scoped PostgREST calls.
package account

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

type object map[string]any

func (o object) str(k string) string { v, _ := o[k].(string); return v }

type Service struct {
	base, key, site string
	client          *http.Client
	mu              sync.Mutex
	keys            jose.JSONWebKeySet
	until           time.Time
	hits            map[string]int
	window          time.Time
}

var project = regexp.MustCompile(`^https://[a-z0-9]{20}\.supabase\.co$`)
var siteURL = regexp.MustCompile(`^(https://[a-zA-Z0-9.-]+(:[0-9]+)?|http://localhost:[0-9]+)$`)
var uuid = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func FromEnv() *Service {
	base, key, site := os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_PUBLISHABLE_KEY"), os.Getenv("QBIT_SITE_URL")
	if base == "" && key == "" {
		return nil
	}
	if !project.MatchString(base) || !strings.HasPrefix(key, "sb_publishable_") || !siteURL.MatchString(site) {
		return nil
	}
	return &Service{base: base, key: key, site: site, client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (s *Service) call(ctx context.Context, method, path, token string, body object) (object, int) {
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, bytes.NewReader(data))
	if err != nil {
		return nil, 502
	}
	req.Header.Set("apikey", s.key)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, 502
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, res.StatusCode
	}
	out := object{}
	if res.StatusCode != 204 && json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&out) != nil {
		return nil, 502
	}
	return out, 200
}
func (s *Service) jwks(ctx context.Context) jose.JSONWebKeySet {
	s.mu.Lock()
	if time.Now().Before(s.until) {
		defer s.mu.Unlock()
		return s.keys
	}
	s.mu.Unlock()
	obj, status := s.call(ctx, "GET", "/auth/v1/.well-known/jwks.json", "", nil)
	var keys jose.JSONWebKeySet
	if status == 200 {
		b, _ := json.Marshal(obj)
		if json.Unmarshal(b, &keys) == nil {
			s.mu.Lock()
			s.keys = keys
			s.until = time.Now().Add(5 * time.Minute)
			s.mu.Unlock()
		}
	}
	return keys
}

type identity struct {
	jwt.Claims
	Session string `json:"session_id"`
	AAL     string `json:"aal"`
	Role    string `json:"role"`
}

func (s *Service) validate(ctx context.Context, raw string) (identity, bool) {
	var c identity
	if raw == "" || len(raw) > 8192 {
		return c, false
	}
	t, e := jwt.ParseSigned(raw, []jose.SignatureAlgorithm{jose.ES256, jose.RS256})
	if e != nil || len(t.Headers) != 1 || t.Headers[0].KeyID == "" {
		return c, false
	}
	set := s.jwks(ctx)
	keys := set.Key(t.Headers[0].KeyID)
	if len(keys) != 1 || !keys[0].IsPublic() || t.Claims(keys[0].Key, &c) != nil {
		return c, false
	}
	now := time.Now()
	return c, c.Expiry != nil && c.Expiry.Time().After(now) && uuid.MatchString(c.Subject) && uuid.MatchString(c.Session) && c.Role == "authenticated" && c.ValidateWithLeeway(jwt.Expected{Issuer: s.base + "/auth/v1", AnyAudience: jwt.Audience{"authenticated"}, Time: now}, 0) == nil
}
func (s *Service) allow(k string, n int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.window) >= time.Minute {
		s.window = time.Now()
		s.hits = map[string]int{}
	}
	if len(s.hits) >= 4096 && s.hits[k] == 0 {
		return false
	}
	s.hits[k]++
	return s.hits[k] <= n
}
func send(w http.ResponseWriter, n int, v object) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int, code string) {
	send(w, n, object{"error": code, "request_id": w.Header().Get("X-Request-ID")})
}
func (s *Service) rpc(ctx context.Context, token, op string, p object) (object, int) {
	return s.call(ctx, "POST", "/rest/v1/rpc/qbit_account", token, object{"op": op, "payload": p})
}
func cookie(r *http.Request, name string) string {
	v, e := r.Cookie("__Host-qbit-" + name)
	if e != nil {
		return ""
	}
	return v.Value
}
func set(w http.ResponseWriter, name, v string, age int) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-qbit-" + name, Value: v, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}
func clear(w http.ResponseWriter) {
	for _, name := range []string{"access", "refresh", "remember", "flow", "recovery"} {
		set(w, name, "", -1)
	}
}
func token(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		if strings.HasPrefix(h, "Bearer ") {
			return h[7:]
		}
		return ""
	}
	return cookie(r, "access")
}

var invalid = errors.New("invalid request")
