package middleware

import (
	"encoding/gob"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/shottah/fiatconnect-go/internal/types"
)

const SessionName = "fiatconnect-session"

var store *sessions.CookieStore

func init() {
	// Register types for gob encoding
	gob.Register(&types.SessionData{})
}

// InitSessionStore initializes the session store with a secret key
func InitSessionStore(secret string) {
	store = sessions.NewCookieStore([]byte(secret))

	// Configure session options
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: 0,     // Adjust based on requirements
	}
}

// SessionMiddleware adds session management to the request context
func SessionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session, err := store.Get(c.Request, SessionName)
		if err != nil {
			// If session cannot be decoded, create a new one
			session, _ = store.New(c.Request, SessionName)
		}

		// Store session in context
		c.Set("session", session)

		c.Next()

		// Save session after request is processed
		if err := session.Save(c.Request, c.Writer); err != nil {
			// Log error but don't fail the request
			c.Error(err)
		}
	}
}

// GetSession retrieves the session from the context
func GetSession(c *gin.Context) (*sessions.Session, bool) {
	session, exists := c.Get("session")
	if !exists {
		return nil, false
	}
	return session.(*sessions.Session), true
}

// GetSessionData retrieves typed session data
func GetSessionData(c *gin.Context) (*types.SessionData, bool) {
	session, exists := GetSession(c)
	if !exists {
		return nil, false
	}

	data, ok := session.Values["data"]
	if !ok {
		return nil, false
	}

	sessionData, ok := data.(*types.SessionData)
	return sessionData, ok
}

// SetSessionData stores typed session data
func SetSessionData(c *gin.Context, data *types.SessionData) error {
	session, exists := GetSession(c)
	if !exists {
		return nil
	}

	session.Values["data"] = data
	return nil
}

// ClearSession removes all session data
func ClearSession(c *gin.Context) error {
	session, exists := GetSession(c)
	if !exists {
		return nil
	}

	session.Options.MaxAge = -1
	delete(session.Values, "data")
	return session.Save(c.Request, c.Writer)
}
