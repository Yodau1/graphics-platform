package core_http_session

import (
	"net/http"
	"time"
)

const CookieName = "session_token"

func NewCookie(token string, expiresAt time.Time, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",       // Cookie подходит для всех путей на этом хосте
		Expires:  expiresAt, // Берём срок из той же сессии, которую создал сервис
		HttpOnly: true,
		Secure:   secure,               // При true cookie предназначена для HTTPS
		SameSite: http.SameSiteLaxMode, // Ограничивает отправку cookie с запросами с других сайтов
	}
}
