package handler

import (
	"3-validation-api/config"
	"encoding/json"
	"net/http"
	"net/smtp"

	"github.com/jordan-wright/email"
)

type Email struct {
	*config.Configs
	Token map[string]string
}

type DepsEmail struct {
	*config.Configs
}

func NewValidationHandler(router *http.ServeMux, deps DepsEmail) {
	verify := Email{
		Configs: deps.Configs,
		Token:   make(map[string]string),
	}
	router.HandleFunc("POST /send", verify.sendEmail())
	router.HandleFunc("GET /verify/{hash}", verify.verifyEmail())
}

func (verify *Email) sendEmail() http.HandlerFunc {
	type request struct {
		Email string `json:"email"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		req := &request{}
		err := json.NewDecoder(r.Body).Decode(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		token := verify.Configs.TokenConf.Token
		verify.Token[token] = req.Email
		link := "http://localhost:8080/verify/" + token
		e := email.NewEmail()

		e.From = "Saulet <" + verify.Configs.SmtpEmail.Email + ">"
		e.To = []string{req.Email}
		e.Subject = "Email verification"
		e.Text = []byte("Verify your email: " + link)
		err = e.Send(verify.Configs.SmtpEmail.Address, smtp.PlainAuth(
			"", verify.Configs.SmtpEmail.Email, verify.Configs.SmtpEmail.Password, "smtp.gmail.com"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "email sent"})
	}
}

func (emailStruct *Email) verifyEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hash := r.PathValue("hash")

		emailValue, ok := emailStruct.Token[hash]
		if !ok {
			http.Error(w, "invalid token", http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"message": "email verified",
			"email":   emailValue,
		})
	}

}
