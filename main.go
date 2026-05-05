package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	StudentName  = "Vlasenko Artem"
	StudentGroud = "KP-31"
	ClientID     = "7ec65c4ea96111c9c15c"
	ClientSecret = "3e36dcb301109b32b3deac06c132e4fac314532f"
	CallbackURI  = "https://localhost:8443/callback"
)

var (
	authURL     = getEnv("AUTH_URL", "http://localhost:8000/login/oauth/authorize")
	tokenURL    = getEnv("TOKEN_URL", "http://localhost:8000/api/login/oauth/access_token")
	userInfoURL = getEnv("USERINFO_URL", "http://localhost:8000/api/userinfo")
)

var httpClient = func() *http.Client {
	pem, err := os.ReadFile("cert.pem")
	if err != nil {
		log.Fatalf("read cert.pem: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		log.Fatal("failed to parse cert.pem")
	}
	tlsCfg := &tls.Config{RootCAs: pool}
	if path := os.Getenv("SSLKEYLOGFILE"); path != "" {
		if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600); err == nil {
			tlsCfg.KeyLogWriter = f
		}
	}
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsCfg,
		},
	}
}()

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, frontendHTML)
	})

	r.GET("/hello", func(c *gin.Context) {
		c.String(200, fmt.Sprintf("Hello from %s %s", StudentName, StudentGroud))
	})

	r.GET("/login", func(c *gin.Context) {
		target := authURL +
			"?client_id=" + ClientID +
			"&redirect_uri=" + url.QueryEscape(CallbackURI) +
			"&response_type=code"
		c.Redirect(302, target)
	})

	r.GET("/callback", func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			c.Status(400)
			return
		}

		form := url.Values{}
		form.Set("grant_type", "authorization_code")
		form.Set("code", code)
		form.Set("redirect_uri", CallbackURI)
		form.Set("client_id", ClientID)
		form.Set("client_secret", ClientSecret)

		resp, err := httpClient.Post(tokenURL, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
		if err != nil {
			c.String(500, "token request failed: %v", err)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.String(500, "failed to read token response: %v", err)
			return
		}

		var tokenResp struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.AccessToken == "" {
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
			return
		}

		c.SetCookie("token", tokenResp.AccessToken, 3600, "/", "", true, true)
		c.Redirect(302, "/")
	})

	r.GET("/logout", func(c *gin.Context) {
		c.SetCookie("token", "", -1, "/", "", true, true)
		c.Redirect(302, "/")
	})

	r.GET("/user-info", func(c *gin.Context) {
		tokenStr, err := c.Cookie("token")
		if err != nil || tokenStr == "" {
			c.JSON(401, gin.H{"error": "missing token cookie"})
			return
		}

		req, _ := http.NewRequest("GET", userInfoURL, nil)
		req.Header.Set("Authorization", "Bearer "+tokenStr)
		resp, err := httpClient.Do(req)
		if err != nil {
			c.JSON(502, gin.H{"error": "userinfo request failed"})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			c.JSON(401, gin.H{"error": "invalid or expired token"})
			return
		}

		body, _ := io.ReadAll(resp.Body)
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
	})

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	
	if path := os.Getenv("SSLKEYLOGFILE"); path != "" {
		if f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600); err == nil {
			tlsCfg.KeyLogWriter = f
		}
	}

	srv := &http.Server{
		Addr:      ":8443",
		Handler:   r,
		TLSConfig: tlsCfg,
	}

	log.Fatal(srv.ListenAndServeTLS("cert.pem", "key.pem"))
}

const frontendHTML = `<!DOCTYPE html>
<html>
<head><meta charset="UTF-8"><title>Lab 3</title></head>
<body>
<h2>Lab 3</h2>
<p>Vlasenko Artem, KP-31</p>
<p>
  <a href="/login">Login</a> |
  <button onclick="getUserInfo()">User Info</button> |
  <a href="/logout">Logout</a>
</p>
<pre id="result"></pre>
<script>
async function getUserInfo() {
  const resp = await fetch('/user-info', { credentials: 'include' });
  const text = await resp.text();
  try { document.getElementById('result').textContent = JSON.stringify(JSON.parse(text), null, 2); }
  catch { document.getElementById('result').textContent = text; }
}
</script>
</body>
</html>`
