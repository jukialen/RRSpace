package helpers

const sessionCookieName = "appwrite_session"

func SetSessionCookie(w http.ResponseWriter, secret string, isProd bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    secret,
		Path:     "/",
		HttpOnly: true,
		Secure:   isProd, // true na HTTPS (produkcja), false na lokalnym HTTP
		SameSite: http.SameSiteLaxMode, // lub SameSiteNoneMode przy cross-site HTTPS
		MaxAge:   60 * 60 * 24 * 7, // np. 7 dni w sekundach
	})
}

func ClearSessionCookie(w http.ResponseWriter, isProd bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}