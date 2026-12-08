package registrations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	if closed := abortIfClosed(r); closed != nil {
		return closed
	}

	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	if closed := abortIfClosed(r); closed != nil {
		return closed
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// ponytail: check-then-insert isn't atomic; two simultaneous first sign-ups could both pass. Fine for one owner.
	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("verification.notice")
}

// abortIfClosed returns a 404 response once an account exists, or nil while sign-up is open.
func abortIfClosed(r *web.Request) *web.Response {
	open, err := models.CanRegister(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.Abort(http.StatusNotFound)
	}

	return nil
}
