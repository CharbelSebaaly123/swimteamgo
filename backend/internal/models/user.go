package models

import "time"

const (
	RoleCoach  = "coach"
	RoleMember = "member"
)

// User is the database / domain model. PasswordHash is never serialized to JSON.
type User struct {
	ID              int64      `json:"id"`
	Username        string     `json:"username"`
	PasswordHash    string     `json:"-"`
	Role            string     `json:"role"`
	FullName        string     `json:"full_name"`
	Nickname        string     `json:"nickname"`
	Email           string     `json:"email"`
	Phone           string     `json:"phone"`
	Address         string     `json:"address"`
	DateOfBirth     *time.Time `json:"date_of_birth"`
	PicturePath     string     `json:"picture_path"`
	ProfileComplete bool       `json:"profile_complete"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PublicUser is a safe response shape (includes age when DOB present).
type PublicUser struct {
	ID              int64   `json:"id"`
	Username        string  `json:"username"`
	Role            string  `json:"role"`
	FullName        string  `json:"full_name"`
	Nickname        string  `json:"nickname"`
	Email           string  `json:"email"`
	Phone           string  `json:"phone"`
	Address         string  `json:"address"`
	DateOfBirth     *string `json:"date_of_birth"`
	Age             *int    `json:"age,omitempty"`
	PictureURL      string  `json:"picture_url"`
	ProfileComplete bool    `json:"profile_complete"`
}

func (u User) ToPublic() PublicUser {
	var dob *string
	var age *int
	if u.DateOfBirth != nil {
		s := u.DateOfBirth.Format("2006-01-02")
		dob = &s
		a := AgeAt(*u.DateOfBirth, time.Now())
		age = &a
	}
	pic := ""
	if u.PicturePath != "" {
		pic = "/" + u.PicturePath
	}
	return PublicUser{
		ID:              u.ID,
		Username:        u.Username,
		Role:            u.Role,
		FullName:        u.FullName,
		Nickname:        u.Nickname,
		Email:           u.Email,
		Phone:           u.Phone,
		Address:         u.Address,
		DateOfBirth:     dob,
		Age:             age,
		PictureURL:      pic,
		ProfileComplete: u.ProfileComplete,
	}
}

func AgeAt(dob time.Time, now time.Time) int {
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	if age < 0 {
		return 0
	}
	return age
}

func IsProfileComplete(fullName, email, phone string, dob *time.Time) bool {
	return fullName != "" && email != "" && phone != "" && dob != nil
}
