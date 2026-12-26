package account

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

var routes = map[string]string{
	"GET auth/me": "me", "GET profile": "profile", "PATCH profile": "profile.update",
	"GET profile/settings": "settings", "PATCH profile/settings": "settings.update",
	"GET security/sessions": "sessions", "GET security/login-history": "history",
	"GET kyc/status": "kyc", "POST kyc/sandbox": "submit", "GET wallet/provisioning-status": "wallet",
	"GET admin/users": "directory", "GET admin/audit-logs": "audit",
	"POST auth/logout": "logout", "POST auth/logout-all": "logout_all",
}

func route(method, path string) (string, string) {
	if op := routes[method+" "+path]; op != "" {
		return op, ""
	}
	parts := strings.Split(path, "/")
	if len(parts) < 3 || !uuid.MatchString(parts[2]) {
		return "", ""
	}
	id := parts[2]
	if len(parts) == 3 && method == "DELETE" && strings.HasPrefix(path, "security/sessions/") {
		return "revoke", id
	}
	if strings.HasPrefix(path, "admin/users/") {
		if len(parts) == 3 && method == "GET" {
			return "detail", id
		}
		if len(parts) == 4 {
			return map[string]string{"PATCH status": "status", "POST revoke": "admin_revoke", "PATCH kyc": "review"}[method+" "+parts[3]], id
		}
	}
	return "", ""
}
func avatar(v string) (string, error) {
	data, e := base64.StdEncoding.DecodeString(v)
	if e != nil || len(data) > 512*1024 {
		return "", invalid
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(data))
	if e != nil || cfg.Width > 512 || cfg.Height > 512 {
		return "", invalid
	}
	img, _, e := image.Decode(bytes.NewReader(data))
	if e != nil {
		return "", invalid
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil || buf.Len() > 130000 {
		return "", invalid
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
func device(r *http.Request) string {
	ua := r.UserAgent()
	os, browser := "Other", "Client"
	for _, name := range []string{"Android", "iPhone", "iPad", "Windows", "Macintosh", "Linux"} {
		if strings.Contains(ua, name) {
			os = name
			break
		}
	}
	for _, name := range []string{"Edg", "Firefox", "Chrome", "Safari", "Dart"} {
		if strings.Contains(ua, name) {
			browser = name
			break
		}
	}
	return os + " · " + browser
}
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	op, id := route(r.Method, path)
	if op == "" && !strings.HasPrefix(path, "auth/") {
		fail(w, 405, "method_not_allowed")
		return
	}
	if s == nil {
		fail(w, 503, "auth_unconfigured")
		return
	}
	ctx := r.Context()
	p := object{}
	if r.Method != "GET" {
		// Browser mutations require an allowlisted Origin (checked by the gateway)
		// and a non-simple header. Only bearer clients may omit Origin.
		if r.Header.Get("X-Qbit") != "1" || (r.Header.Get("Origin") == "" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")) {
			fail(w, 403, "csrf")
			return
		}
		if r.Body != nil && r.ContentLength != 0 {
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 750000))
			if dec.Decode(&p) != nil || p == nil || dec.Decode(new(any)) != io.EOF {
				fail(w, 400, "invalid_request")
				return
			}
		}
	}
	p["device"] = device(r)
	delete(p, "id")
	if id != "" {
		p["id"] = id
	}
	if op == "" {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if r.Method != "POST" {
			fail(w, 405, "method_not_allowed")
			return
		}
		if !s.allow("auth:"+path+":"+host, 10) {
			fail(w, 429, "rate_limited")
			return
		}
		s.auth(w, r, path, p)
		return
	}
	raw := token(r)
	claims, ok := s.validate(ctx, raw)
	if !ok {
		if op == "logout" && cookie(r, "refresh") == "" {
			clear(w)
		}
		fail(w, 401, "sign_in_required")
		return
	}
	if strings.HasPrefix(path, "admin/") && claims.AAL != "aal2" {
		fail(w, 403, "mfa_required")
		return
	}
	if op == "profile.update" {
		if _, has := p["email"]; has {
			fail(w, 400, "reauthentication_required")
			return
		}
		if v, has := p["avatar"]; has {
			data, _ := v.(string)
			pic, e := avatar(data)
			if e != nil {
				fail(w, 400, "invalid_picture")
				return
			}
			p["avatar"] = pic
		}
		if zone := p.str("timezone"); zone != "" {
			if _, e := time.LoadLocation(zone); e != nil {
				fail(w, 400, "invalid_timezone")
				return
			}
		}
	}
	if op == "submit" && (len(p) != 2 || (p.str("fixture") != "demo-pass" && p.str("fixture") != "demo-review")) {
		fail(w, 400, "synthetic_only")
		return
	}
	out, status := s.rpc(ctx, raw, op, p)
	if op == "logout" || op == "logout_all" {
		clear(w)
		scope := "local"
		if op == "logout_all" {
			scope = "global"
		}
		if _, code := s.call(ctx, "POST", "/auth/v1/logout?scope="+scope, raw, nil); code != 200 {
			fail(w, 502, "signout_incomplete")
			return
		}
	}
	if status != 200 {
		if status == 400 {
			fail(w, 400, "invalid_request")
		} else if status >= 500 {
			fail(w, 503, "service_unavailable")
		} else {
			fail(w, 403, "access_denied")
		}
		return
	}
	send(w, 200, out)
}
