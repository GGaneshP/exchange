package account

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestIdentityFlow(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: key}, new(jose.SignerOptions).WithHeader("kid", "test"))
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{site: "https://example.invalid", key: "test"}
	issue := func(issuer, aud string, ttl time.Duration) string {
		raw, e := jwt.Signed(signer).Claims(map[string]any{"sub": "10000000-0000-4000-8000-000000000001", "session_id": "20000000-0000-4000-8000-000000000001", "role": "authenticated", "aal": "aal1", "iss": issuer, "aud": aud, "exp": time.Now().Add(ttl).Unix()}).Serialize()
		if e != nil {
			panic(e)
		}
		return raw
	}
	used := map[string]bool{}
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data := object{}
		_ = json.NewDecoder(r.Body).Decode(&data)
		switch r.URL.Path {
		case "/auth/v1/.well-known/jwks.json":
			_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test"}}})
			return
		case "/auth/v1/signup":
			if data.str("email") != "dev@example.invalid" {
				t.Error("normalization")
			}
			send(w, 200, object{})
			return
		case "/auth/v1/verify":
			h := data.str("token_hash")
			if used[h] || h == "expired" {
				w.WriteHeader(403)
				return
			}
			used[h] = true
		case "/auth/v1/token":
			if data.str("password") == "wrong" {
				w.WriteHeader(400)
				return
			}
		case "/rest/v1/rpc/qbit_account":
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				t.Error("missing JWT")
			}
			send(w, 200, object{"status": "active"})
			return
		case "/auth/v1/user":
			send(w, 200, object{})
			return
		case "/auth/v1/logout":
			w.WriteHeader(204)
			return
		default:
			t.Error("unexpected provider endpoint")
			w.WriteHeader(404)
			return
		}
		send(w, 200, object{"access_token": issue(s.base+"/auth/v1", "authenticated", time.Minute), "refresh_token": "private-refresh"})
	}))
	defer mock.Close()
	s.client = mock.Client()
	s.base = mock.URL
	valid := issue(s.base+"/auth/v1", "authenticated", time.Minute)
	for _, v := range []string{valid + "x", issue("wrong", "authenticated", time.Minute), issue(s.base+"/auth/v1", "wrong", time.Minute), issue(s.base+"/auth/v1", "authenticated", -time.Second)} {
		if _, ok := s.validate(t.Context(), v); ok {
			t.Fatal("invalid JWT accepted")
		}
	}
	call := func(path, body string, csrf bool, want int) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/v1/auth/"+path, strings.NewReader(body))
		req.Header.Set("Origin", s.site)
		if csrf {
			req.Header.Set("X-Qbit", "1")
		}
		if path == "logout-all" {
			req.AddCookie(&http.Cookie{Name: "__Host-qbit-access", Value: valid})
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("%s returned %d, want %d", path, w.Code, want)
		}
		if strings.Contains(w.Body.String(), "private-refresh") || strings.Contains(w.Body.String(), "eyJ") {
			t.Fatal("credential in response")
		}
		return w
	}
	signup := `{"name":"Dev","email":" Dev@EXAMPLE.INVALID ","password":"Example!12345","confirm":"Example!12345","country":"IN","terms":true,"privacy":true}`
	call("register", signup, false, 403)
	call("register", strings.ReplaceAll(signup, "Example!12345", "weak"), true, 400)
	call("register", strings.ReplaceAll(signup, "Dev@EXAMPLE.INVALID", "bad"), true, 400)
	call("register", signup, true, 202)
	call("register", signup, true, 202)
	link := `{"type":"signup","token_hash":"once"}`
	call("verify", link, true, 200)
	call("verify", link, true, 400)
	call("verify", strings.Replace(link, "once", "expired", 1), true, 400)
	reset := `{"password":"Example!12345","confirm":"Example!12345","token_hash":"recover"}`
	call("reset", reset, true, 200)
	call("reset", strings.Replace(reset, "recover", "expired", 1), true, 400)
	call("callback", `{"code":"a","state":"b"}`, true, 401)
	call("login", `{"email":"dev@example.invalid","password":"wrong"}`, true, 401)
	resp := call("login", signup, true, 200)
	if len(resp.Result().Cookies()) != 3 {
		t.Fatal("cookies missing")
	}
	for _, c := range resp.Result().Cookies() {
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Domain != "" {
			t.Fatal("insecure cookie")
		}
	}
	call("logout-all", "{}", true, 200)
	for i := 0; i < 4; i++ {
		call("login", signup, true, 200)
	}
	call("login", signup, true, 429)
}

func TestRejectUntrustedContent(t *testing.T) {
	for _, data := range []string{"", "bad!", "PHN2Zy8+"} {
		if _, err := avatar(data); err == nil {
			t.Fatal("non-image accepted")
		}
	}
	if op, _ := route("PATCH", "admin/users/1%20OR%20true/status"); op != "" {
		t.Fatal("non-UUID accepted")
	}
	if op, _ := route("POST", "wallet/provisioning-status"); op != "" {
		t.Fatal("wallet write accepted")
	}
}
