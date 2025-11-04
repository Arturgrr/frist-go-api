package api

import (
	"errors"
	"http-go/internal/jsonutils"
	"http-go/internal/services"
	"http-go/internal/use-case/user"
	"net/http"
)

func (api *API) handleSignupUser(w http.ResponseWriter, r *http.Request) {
    data, problems, err := jsonutils.DecodeValidJson[user.CreateUserReq](r)
    if err != nil {
        status := http.StatusUnprocessableEntity
        if problems != nil {
            if _, hasBody := problems["body"]; hasBody {
                status = http.StatusBadRequest
            }
        }
        _ = jsonutils.EncodeJson(w, r, status, problems)
        return
    }

	id, err := api.UserService.CreateUser(r.Context(),
		data.UserName,
		data.Password,
		data.Email,
		data.Bio,
	)

	if err != nil {
		if errors.Is(err, services.ErrDuplicatedEmailOrUsername) {
			_ = jsonutils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{"error": "email or username already exists"})
			return
		}
	}

	_ = jsonutils.EncodeJson(w, r, http.StatusCreated, map[string]any{
		"user_id": id,
	})
}

func (api *API) handleLoginUser(w http.ResponseWriter, r *http.Request) {
	data, problems, err := jsonutils.DecodeValidJson[user.LoginUserReq](r)
	if err != nil {
		status := http.StatusUnprocessableEntity
		if problems != nil {
			if _, hasBody := problems["body"]; hasBody {
				status = http.StatusBadRequest
			}
		}
		_ = jsonutils.EncodeJson(w, r, status, problems)
		return
	}

	id, err := api.UserService.AuthenticateUser(r.Context(), data.Email, data.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{"error": "invalid email or password"}) 
			return
		}
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{"error": "unexpected server error"})
		return
	}
	
	err = api.Sessions.RenewToken(r.Context())
	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{"error": "unexpected server error"})
		return
	}

	api.Sessions.Put(r.Context(), "AuthenticatedUserId", id)

	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{"message": "user logged-in successfully"})
}

func (api *API) handleLogoutUser(w http.ResponseWriter, r *http.Request) {
	err := api.Sessions.RenewToken(r.Context())
	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{"error": "unexpected server error"})
		return
	}

	api.Sessions.Remove(r.Context(), "AuthenticatedUserId")
	jsonutils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"message": "logged out successfully",
	})
}