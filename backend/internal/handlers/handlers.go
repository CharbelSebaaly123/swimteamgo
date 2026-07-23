package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/auth"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/db"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/middleware"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/models"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/validate"
	"github.com/go-chi/chi/v5"
)

type API struct {
	Store *db.Store
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type signupReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

func (a *API) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if err := validate.Username(req.Username); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Password(req.Password); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Email(req.Email); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if existing, _ := a.Store.GetByUsername(req.Username); existing != nil {
		writeErr(w, http.StatusConflict, "username already taken")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	user, err := a.Store.CreateMember(req.Username, hash, req.Email)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeErr(w, http.StatusConflict, "username or email already taken")
			return
		}
		writeErr(w, http.StatusInternalServerError, "could not create user")
		return
	}
	token, err := auth.IssueToken(user.ID, user.Username, user.Role, 24*time.Hour)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user.ToPublic(),
	})
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	user, err := a.Store.GetByUsername(strings.TrimSpace(req.Username))
	if err != nil || user == nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		writeErr(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, err := auth.IssueToken(user.ID, user.Username, user.Role, 24*time.Hour)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user.ToPublic(),
	})
}

type changePasswordReq struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (a *API) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r.Context())
	var req changePasswordReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validate.Password(req.NewPassword); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	user, err := a.Store.GetByID(claims.UserID)
	if err != nil || user == nil {
		writeErr(w, http.StatusUnauthorized, "user not found")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		writeErr(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	if err := a.Store.UpdatePassword(user.ID, hash); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not update password")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) GetProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r.Context())
	user, err := a.Store.GetByID(claims.UserID)
	if err != nil || user == nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user.ToPublic())
}

type updateProfileReq struct {
	FullName    string `json:"full_name"`
	Nickname    string `json:"nickname"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Address     string `json:"address"`
	DateOfBirth string `json:"date_of_birth"`
}

func (a *API) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r.Context())
	user, err := a.Store.GetByID(claims.UserID)
	if err != nil || user == nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	var req updateProfileReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := validate.FullName(req.FullName); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Email(req.Email); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	phone, err := validate.PhoneE164(req.Phone)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dob, err := validate.DateOfBirth(req.DateOfBirth)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	user.FullName = strings.TrimSpace(req.FullName)
	user.Nickname = strings.TrimSpace(req.Nickname)
	user.Email = strings.TrimSpace(req.Email)
	user.Phone = phone
	user.Address = strings.TrimSpace(req.Address)
	user.DateOfBirth = dob
	if err := a.Store.UpdateProfile(user); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeErr(w, http.StatusConflict, "email already in use")
			return
		}
		writeErr(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	updated, _ := a.Store.GetByID(user.ID)
	writeJSON(w, http.StatusOK, updated.ToPublic())
}

func (a *API) UploadPicture(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFrom(r.Context())
	user, err := a.Store.GetByID(claims.UserID)
	if err != nil || user == nil {
		writeErr(w, http.StatusNotFound, "user not found")
		return
	}
	// Allow large phone originals; we always convert/resize before saving.
	const maxUpload = 25 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		writeErr(w, http.StatusBadRequest, "file too large or invalid multipart form (max 25MB)")
		return
	}
	file, header, err := r.FormFile("picture")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "picture field is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "could not read upload")
		return
	}
	if len(data) == 0 {
		writeErr(w, http.StatusBadRequest, "empty image file")
		return
	}
	dstName := "user_" + strconv.FormatInt(user.ID, 10) + ".jpg"
	dstPath := a.Store.UploadDir + "/" + dstName
	converted, err := db.ConvertBytesAndSave(data, dstPath)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "could not convert image: "+err.Error())
		return
	}
	user.PicturePath = "uploads/" + dstName
	if err := a.Store.UpdateProfile(user); err != nil {
		writeErr(w, http.StatusInternalServerError, "could not save picture path")
		return
	}
	updated, _ := a.Store.GetByID(user.ID)
	name := ""
	if header != nil {
		name = header.Filename
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": updated.ToPublic(),
		"conversion": map[string]any{
			"source_name":    name,
			"original_bytes": converted.OriginalBytes,
			"stored_bytes":   converted.StoredBytes,
			"width":          converted.Width,
			"height":         converted.Height,
			"format":         "image/jpeg",
			"max_side":       db.ProfileMaxSide,
		},
	})
}

func (a *API) ListMembers(w http.ResponseWriter, r *http.Request) {
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "name"
	}
	members, err := a.Store.ListMembers(sort)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not list members")
		return
	}
	out := make([]models.PublicUser, 0, len(members))
	for _, m := range members {
		out = append(out, m.ToPublic())
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": out})
}

func (a *API) GetMember(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	user, err := a.Store.GetByID(id)
	if err != nil || user == nil || user.Role != models.RoleMember {
		writeErr(w, http.StatusNotFound, "member not found")
		return
	}
	writeJSON(w, http.StatusOK, user.ToPublic())
}

func (a *API) Metrics(w http.ResponseWriter, r *http.Request) {
	total, complete, err := a.Store.MemberMetrics()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load metrics")
		return
	}
	incomplete := total - complete
	rate := 0.0
	if total > 0 {
		rate = float64(complete) / float64(total)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"total_members":       total,
		"profiles_complete":   complete,
		"profiles_incomplete": incomplete,
		"completion_rate":     rate,
	})
}

type ageGroup struct {
	Label   string              `json:"label"`
	Count   int                 `json:"count"`
	Members []models.PublicUser `json:"members"`
}

func ageGroupLabel(age int) string {
	switch {
	case age < 10:
		return "Under 10"
	case age <= 12:
		return "10-12"
	case age <= 15:
		return "13-15"
	case age <= 18:
		return "16-18"
	default:
		return "19+"
	}
}

func (a *API) AgeGroups(w http.ResponseWriter, r *http.Request) {
	members, err := a.Store.ListMembers("age")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not load members")
		return
	}
	order := []string{"Under 10", "10-12", "13-15", "16-18", "19+", "Unknown"}
	buckets := map[string]*ageGroup{}
	for _, label := range order {
		buckets[label] = &ageGroup{Label: label, Members: []models.PublicUser{}}
	}
	now := time.Now()
	for _, m := range members {
		label := "Unknown"
		if m.DateOfBirth != nil {
			label = ageGroupLabel(models.AgeAt(*m.DateOfBirth, now))
		}
		g := buckets[label]
		g.Members = append(g.Members, m.ToPublic())
		g.Count++
	}
	groups := make([]ageGroup, 0, len(order))
	for _, label := range order {
		g := buckets[label]
		if g.Count > 0 || label != "Unknown" {
			groups = append(groups, *g)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}
