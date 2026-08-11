package logout

import (
	"net/http"
	"time"
)

// ClearSessionCookie clears the session cookie from the browser.
func ClearSessionCookie(w http.ResponseWriter, cookieName, path, domain string, secure bool, sameSite http.SameSite) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     path,
		Domain:   domain,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	})
}

// LogoutHandler logic would call ClearSessionCookie here.