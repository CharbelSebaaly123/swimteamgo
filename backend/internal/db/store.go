package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/auth"
	"github.com/CharbelSebaaly123/swimteamgo/backend/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	DB        *sql.DB
	UploadDir string
	SeedDir   string
}

func Open(path, uploadDir, seedDir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &Store{DB: db, UploadDir: uploadDir, SeedDir: seedDir}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.DB.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK(role IN ('coach','member')),
  full_name TEXT NOT NULL DEFAULT '',
  nickname TEXT NOT NULL DEFAULT '',
  email TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  address TEXT NOT NULL DEFAULT '',
  date_of_birth TEXT,
  picture_path TEXT NOT NULL DEFAULT '',
  profile_complete INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_nonempty
  ON users(email) WHERE email != '';
`)
	return err
}

func scanUser(row interface {
	Scan(dest ...any) error
}) (*models.User, error) {
	var u models.User
	var dob sql.NullString
	var complete int
	var created, updated string
	err := row.Scan(
		&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.FullName, &u.Nickname,
		&u.Email, &u.Phone, &u.Address, &dob, &u.PicturePath, &complete, &created, &updated,
	)
	if err != nil {
		return nil, err
	}
	u.ProfileComplete = complete == 1
	if dob.Valid && dob.String != "" {
		t, err := time.Parse("2006-01-02", dob.String)
		if err == nil {
			u.DateOfBirth = &t
		}
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &u, nil
}

const userCols = `id, username, password_hash, role, full_name, nickname, email, phone, address,
 date_of_birth, picture_path, profile_complete, created_at, updated_at`

func (s *Store) GetByID(id int64) (*models.User, error) {
	row := s.DB.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id)
	u, err := scanUser(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (s *Store) GetByUsername(username string) (*models.User, error) {
	row := s.DB.QueryRow(`SELECT `+userCols+` FROM users WHERE username = ?`, username)
	u, err := scanUser(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (s *Store) CreateMember(username, passwordHash, email string) (*models.User, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.DB.Exec(`
INSERT INTO users (username, password_hash, role, email, full_name, nickname, phone, address,
 date_of_birth, picture_path, profile_complete, created_at, updated_at)
VALUES (?, ?, 'member', ?, '', '', '', '', NULL, '', 0, ?, ?)`,
		username, passwordHash, email, now, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *Store) UpdateProfile(u *models.User) error {
	u.ProfileComplete = models.IsProfileComplete(u.FullName, u.Email, u.Phone, u.DateOfBirth)
	u.UpdatedAt = time.Now().UTC()
	var dob any
	if u.DateOfBirth != nil {
		dob = u.DateOfBirth.Format("2006-01-02")
	}
	complete := 0
	if u.ProfileComplete {
		complete = 1
	}
	_, err := s.DB.Exec(`
UPDATE users SET full_name=?, nickname=?, email=?, phone=?, address=?, date_of_birth=?,
 picture_path=?, profile_complete=?, updated_at=? WHERE id=?`,
		u.FullName, u.Nickname, u.Email, u.Phone, u.Address, dob,
		u.PicturePath, complete, u.UpdatedAt.Format(time.RFC3339), u.ID)
	return err
}

func (s *Store) UpdatePassword(id int64, hash string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.DB.Exec(`UPDATE users SET password_hash=?, updated_at=? WHERE id=?`, hash, now, id)
	return err
}

func (s *Store) ListMembers(sort string) ([]models.User, error) {
	order := `full_name COLLATE NOCASE ASC`
	switch sort {
	case "age":
		// Youngest first; missing DOB last
		order = `CASE WHEN date_of_birth IS NULL OR date_of_birth='' THEN 1 ELSE 0 END,
		         date_of_birth DESC`
	case "name":
		order = `full_name COLLATE NOCASE ASC`
	}
	rows, err := s.DB.Query(`SELECT `+userCols+` FROM users WHERE role='member' ORDER BY `+order)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *Store) MemberMetrics() (total, complete int, err error) {
	err = s.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE role='member'`).Scan(&total)
	if err != nil {
		return
	}
	err = s.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE role='member' AND profile_complete=1`).Scan(&complete)
	return
}

func (s *Store) ensureUser(username, password, role, fullName, nickname, email, phone, address, dob, seedPicture string) error {
	existing, err := s.GetByUsername(username)
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	var dobPtr *time.Time
	if dob != "" {
		t, err := time.Parse("2006-01-02", dob)
		if err != nil {
			return err
		}
		dobPtr = &t
	}
	if existing == nil {
		now := time.Now().UTC().Format(time.RFC3339)
		complete := 0
		if models.IsProfileComplete(fullName, email, phone, dobPtr) {
			complete = 1
		}
		var dobVal any
		if dobPtr != nil {
			dobVal = dobPtr.Format("2006-01-02")
		}
		res, err := s.DB.Exec(`
INSERT INTO users (username, password_hash, role, full_name, nickname, email, phone, address,
 date_of_birth, picture_path, profile_complete, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?, ?)`,
			username, hash, role, fullName, nickname, email, phone, address, dobVal, complete, now, now)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		existing, err = s.GetByID(id)
		if err != nil {
			return err
		}
	} else {
		// Keep password if already present; refresh demo profile fields
		existing.FullName = fullName
		existing.Nickname = nickname
		existing.Email = email
		existing.Phone = phone
		existing.Address = address
		existing.DateOfBirth = dobPtr
		existing.Role = role
		if err := s.UpdateProfile(existing); err != nil {
			return err
		}
	}

	if seedPicture != "" {
		src := filepath.Join(s.SeedDir, seedPicture)
		if _, err := os.Stat(src); err == nil {
			dstName := fmt.Sprintf("user_%d.jpg", existing.ID)
			dst := filepath.Join(s.UploadDir, dstName)
			if err := ResizeAndSave(src, dst); err != nil {
				return fmt.Errorf("seed picture %s: %w", seedPicture, err)
			}
			existing.PicturePath = filepath.ToSlash(filepath.Join("uploads", dstName))
			if err := s.UpdateProfile(existing); err != nil {
				return err
			}
		}
	}
	return nil
}

// SeedDemoUsers creates/updates default coach and sample member with photos.
func (s *Store) SeedDemoUsers() error {
	if err := s.ensureUser(
		"admin", "Admin123!", models.RoleCoach,
		"Labib Waked", "Wahsh",
		"labib.waked@swimteamgo.local", "+96171111111",
		"Beirut Aquatic Club", "1975-03-15",
		"labib-waked-coach.jpg",
	); err != nil {
		return err
	}
	return s.ensureUser(
		"maroun", "Member123!", models.RoleMember,
		"Maroun Labib Waked", "",
		"maroun.waked@swimteamgo.local", "+96171222222",
		"", "2008-06-20",
		"maroun-labib-waked.jpg",
	)
}
