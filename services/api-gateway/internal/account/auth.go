package account

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

var country = regexp.MustCompile("^[A-Z]{2}$")
var referral = regexp.MustCompile("^[a-zA-Z0-9_-]{0,32}$")

func strong(p string) bool {
	if len(p) < 12 || len(p) > 72 {
		return false
	}
	for _, pattern := range []string{"[a-z]", "[A-Z]", "[0-9]", "[^A-Za-z0-9]"} {
		if ok, _ := regexp.MatchString(pattern, p); !ok {
			return false
		}
	}
	return true
}
func random() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func (s *Service) auth(w http.ResponseWriter, r *http.Request, path string, p object) {
	ctx := r.Context()
	email := strings.ToLower(strings.TrimSpace(p.str("email")))
	pass := p.str("password")
	bad := func() { fail(w, 400, "invalid_request") }
	denied := func() { fail(w, 401, "authentication_failed") }
	if path == "auth/login" || path == "auth/register" || path == "auth/forgot" || path == "auth/resend" || path == "auth/email" {
		a, e := mail.ParseAddress(email)
		if e != nil || a.Address != email || len(email) > 254 || !strings.Contains(strings.Split(email, "@")[1], ".") {
			bad()
			return
		}
	}
	post := func(path string, data object) (object, int) { return s.call(ctx, "POST", "/auth/v1/"+path, "", data) }
	redirect := "?redirect_to=" + url.QueryEscape(s.site+"/verify-email")
	var result object
	var code int
	remember := p["remember"] == true
	switch path {
	case "auth/register", "auth/resend", "auth/forgot":
		data := object{"email": email}
		endpoint := "recover?redirect_to=" + url.QueryEscape(s.site+"/reset-password")
		if path == "auth/register" {
			name := strings.TrimSpace(p.str("name"))
			if !strong(pass) || pass != p.str("confirm") || len(name) < 2 || len(name) > 120 || !country.MatchString(p.str("country")) || !referral.MatchString(p.str("referral")) || p["terms"] != true || p["privacy"] != true || p.str("website") != "" {
				bad()
				return
			}
			data["password"] = pass
			data["data"] = object{"full_name": name, "country": p["country"], "referral": p.str("referral"), "terms": true, "privacy": true}
			endpoint = "signup" + redirect
		} else if path == "auth/resend" {
			endpoint = "resend" + redirect
			data["type"] = "signup"
		}
		if s.allow(path+email, 1) {
			_, code = post(endpoint, data)
			if code >= 500 {
				fail(w, 503, "service_unavailable")
				return
			}
		}
		send(w, 202, object{"accepted": true})
		return
	case "auth/login", "auth/email":
		if pass == "" || len(pass) > 512 {
			denied()
			return
		}
		current := email
		if path == "auth/email" {
			raw := token(r)
			if _, ok := s.validate(ctx, raw); !ok {
				denied()
				return
			}
			me, status := s.rpc(ctx, raw, "me", object{})
			if status != 200 {
				denied()
				return
			}
			current = me.str("email")
		}
		if !s.allow("password:"+current, 6) {
			fail(w, 429, "rate_limited")
			return
		}
		result, code = post("token?grant_type=password", object{"email": current, "password": pass})
		if code != 200 {
			denied()
			return
		}
		if path == "auth/email" {
			temp := result.str("access_token")
			if _, ok := s.validate(ctx, temp); !ok {
				denied()
				return
			}
			_, code = s.call(ctx, "PUT", "/auth/v1/user"+redirect, temp, object{"email": email})
			s.call(ctx, "POST", "/auth/v1/logout?scope=local", temp, nil)
			if code != 200 {
				denied()
				return
			}
			send(w, 202, object{"accepted": true})
			return
		}
	case "auth/reset", "auth/verify":
		kind := p.str("type")
		if path == "auth/reset" {
			kind = "recovery"
			if !strong(pass) || pass != p.str("confirm") {
				bad()
				return
			}
		} else if kind != "signup" && kind != "email_change" {
			bad()
			return
		}
		if p.str("token_hash") == "" {
			bad()
			return
		}
		result, code = post("verify", object{"type": kind, "token_hash": p.str("token_hash")})
		if code != 200 {
			fail(w, 400, "expired_or_used_link")
			return
		}
		if kind == "email_change" && result.str("access_token") == "" {
			send(w, 200, object{"pending": true})
			return
		}
		if kind == "recovery" {
			raw := result.str("access_token")
			if _, ok := s.validate(ctx, raw); !ok {
				denied()
				return
			}
			_, code = s.call(ctx, "PUT", "/auth/v1/user", raw, object{"password": pass})
			_, logout := s.call(ctx, "POST", "/auth/v1/logout?scope=global", raw, nil)
			clear(w)
			if code != 200 || logout != 200 {
				fail(w, 502, "reset_incomplete")
				return
			}
			send(w, 200, object{"changed": true})
			return
		}
	case "auth/google":
		verifier, state := random(), random()
		hash := sha256.Sum256([]byte(verifier))
		set(w, "flow", state+"."+verifier, 600)
		q := url.Values{"provider": {"google"}, "redirect_to": {s.site + "/auth/callback?state=" + state}, "code_challenge_method": {"s256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(hash[:])}}
		send(w, 200, object{"url": s.base + "/auth/v1/authorize?" + q.Encode()})
		return
	case "auth/callback":
		state, v, ok := strings.Cut(cookie(r, "flow"), ".")
		set(w, "flow", "", -1)
		if !ok || state != p.str("state") || p.str("code") == "" {
			denied()
			return
		}
		result, code = post("token?grant_type=pkce", object{"auth_code": p.str("code"), "code_verifier": v})
	case "auth/refresh":
		remember = cookie(r, "remember") == "yes"
		if cookie(r, "refresh") == "" {
			denied()
			return
		}
		result, code = post("token?grant_type=refresh_token", object{"refresh_token": cookie(r, "refresh")})
	case "auth/mfa":
		raw := token(r)
		if _, ok := s.validate(ctx, raw); !ok || !uuid.MatchString(p.str("factor")) || !uuid.MatchString(p.str("challenge")) {
			denied()
			return
		}
		result, code = s.call(ctx, "POST", "/auth/v1/factors/"+p.str("factor")+"/verify", raw, object{"challenge_id": p.str("challenge"), "code": p.str("code")})
	default:
		fail(w, 404, "not_found")
		return
	}
	raw := result.str("access_token")
	c, ok := s.validate(ctx, raw)
	if code != 200 || !ok || result.str("refresh_token") == "" {
		denied()
		return
	}
	me, status := s.rpc(ctx, raw, "me", object{"device": p["device"]})
	if status != 200 {
		s.call(ctx, "POST", "/auth/v1/logout?scope=local", raw, nil)
		if path == "auth/refresh" {
			clear(w)
		}
		fail(w, 403, "access_denied")
		return
	}
	reply := object{"authenticated": true}
	if path == "auth/mfa" {
		perms, _ := me["permissions"].([]any)
		if c.AAL != "aal2" || len(perms) == 0 {
			denied()
			return
		}
	}
	if path == "auth/login" && p["admin"] == true {
		if me["admin"] != true {
			denied()
			return
		}
		u, _ := s.call(ctx, "GET", "/auth/v1/user", raw, nil)
		factors, _ := u["factors"].([]any)
		for _, v := range factors {
			f, _ := v.(map[string]any)
			id, _ := f["id"].(string)
			if f["status"] == "verified" && f["factor_type"] == "totp" && uuid.MatchString(id) {
				challenge, n := s.call(ctx, "POST", "/auth/v1/factors/"+id+"/challenge", raw, object{})
				if n == 200 && uuid.MatchString(challenge.str("id")) {
					set(w, "access", raw, 300)
					set(w, "refresh", "", -1)
					send(w, 200, object{"challenge": challenge["id"], "factor": id})
					return
				}
			}
		}
		denied()
		return
	}
	age := 0
	flag := "no"
	if remember {
		age = 30 * 86400
		flag = "yes"
	}
	set(w, "remember", flag, age)
	set(w, "access", raw, age)
	set(w, "refresh", result.str("refresh_token"), age)
	send(w, 200, reply)
}
