package apitokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func Store(r *web.Request) *web.Response {
	credentials, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, credentials.Username, credentials.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil || !user.IsActive {
		return web.Abort(http.StatusUnauthorized)
	}
	if !user.IsAdmin {
		return web.Abort(http.StatusForbidden)
	}

	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return web.Fail(err)
	}

	token := base64.RawURLEncoding.EncodeToString(rawToken)
	sum := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(sum[:])
	user.APIToken = &hashedToken

	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(Token{AccessToken: token, TokenType: "Bearer"})
}

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))
	hashedToken := hex.EncodeToString(sum[:])
	user, err := model.Query[models.User]().
		WhereEq("api_token", hashedToken).
		WhereEq("is_active", true).
		First(r)

	return auth.Found(&user, err)
}
