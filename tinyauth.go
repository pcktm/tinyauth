package main

import (
	"crypto/subtle"
	"embed"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/securecookie"
	"github.com/spf13/viper"
)

//go:embed templates/*
var embeddedTemplates embed.FS

func main() {
	viper.SetEnvPrefix("tinyauth")
	viper.BindEnv("port")
	viper.BindEnv("password")
	viper.BindEnv("secret")
	viper.BindEnv("cookie_name")

	viper.SetDefault("port", "3000")
	viper.SetDefault("cookie_name", "tinyauth")

	if viper.GetString("password") == "" || viper.GetString("secret") == "" {
		log.Fatal("Required environment variables are not set: TINYAUTH_PASSWORD, TINYAUTH_SECRET")
	}

	templ, err := loadLoginTemplate()
	if err != nil {
		log.Fatalf("Error loading login template: %v", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/verify", verifyCookieHandler)
	r.Post("/login", loginHandler)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(templ)
	})

	log.Printf("Starting server on port %s", viper.GetString("port"))
	http.ListenAndServe(":"+viper.GetString("port"), r)
}

func verifyCookieHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(viper.GetString("cookie_name")); err == nil {
		var value string
		secret := []byte(viper.GetString("secret"))
		sc := securecookie.New(secret, nil) // nil for block key uses hash-only mode
		if err = sc.Decode("auth", cookie.Value, &value); err == nil {
			w.Write([]byte("Authenticated"))
			return
		} else {
			log.Printf("Error decoding cookie: %v", err)
		}
	}

	http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	providedPassword := r.FormValue("password")
	expectedPassword := viper.GetString("password")

	if subtle.ConstantTimeCompare([]byte(providedPassword), []byte(expectedPassword)) == 1 {
		secret := []byte(viper.GetString("secret"))
		sc := securecookie.New(secret, nil)
		value := "authenticated"
		if encoded, err := sc.Encode("auth", value); err == nil {
			cookie := &http.Cookie{
				Name:     viper.GetString("cookie_name"),
				Value:    encoded,
				Path:     "/",
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			}
			http.SetCookie(w, cookie)
			w.Write([]byte("Authenticated"))
			return
		} else {
			log.Printf("Error encoding cookie: %v", err)
		}
	}
	http.Error(w, "Invalid password", http.StatusUnauthorized)
}

func loadLoginTemplate() ([]byte, error) {
	// First try to load from filesystem
	fsPath := "templates/login.html"
	if _, err := os.Stat(fsPath); err == nil {
		log.Printf("Loading login template from filesystem: %s", fsPath)
		return os.ReadFile(fsPath)
	}

	// Fallback to embedded template
	log.Printf("Loading login template from embedded files")
	return embeddedTemplates.ReadFile("templates/login.html")
}
