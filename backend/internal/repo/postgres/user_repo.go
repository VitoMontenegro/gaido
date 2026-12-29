package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vitomonte/experts-tourister/internal/domain"
)

type UserRepo struct{ db *DB }

func NewUserRepo(db *DB) *UserRepo { return &UserRepo{db: db} }

const userSelectCols = `id, email, login, first_name, last_name, password_hash, roles, status, created_at, deleted_at, avatar_url, email_verified_at`

func (r *UserRepo) Create(ctx context.Context, email, login, firstName, lastName string, hash *string, roles []string) (int64, error) {
	return r.create(ctx, r.db.Pool, email, login, firstName, lastName, hash, roles, nil)
}

func (r *UserRepo) CreateVerified(ctx context.Context, email, login, firstName, lastName string, hash *string, roles []string, verifiedAt *time.Time) (int64, error) {
	return r.create(ctx, r.db.Pool, email, login, firstName, lastName, hash, roles, verifiedAt)
}

type userInserter interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *UserRepo) create(ctx context.Context, q userInserter, email, login, firstName, lastName string, hash *string, roles []string, verifiedAt *time.Time) (int64, error) {
	var id int64
	err := q.QueryRow(ctx, `
		INSERT INTO users (email, login, first_name, last_name, password_hash, roles, email_verified_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id
	`, strings.ToLower(strings.TrimSpace(email)), login, firstName, lastName, hash, roles, verifiedAt).Scan(&id)
	return id, err
}

func (r *UserRepo) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+userSelectCols+` FROM users WHERE login=$1 AND deleted_at IS NULL
	`, login)
	return scanUser(row)
}

func (r *UserRepo) GetByLoginOrEmail(ctx context.Context, ident string) (*domain.User, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+userSelectCols+` FROM users
		WHERE deleted_at IS NULL AND (lower(login)=lower($1) OR lower(email)=lower($1))
		LIMIT 1
	`, ident)
	return scanUser(row)
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+userSelectCols+` FROM users WHERE lower(btrim(email))=lower(btrim($1)) AND deleted_at IS NULL
	`, email)
	return scanUser(row)
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+userSelectCols+` FROM users WHERE id=$1 AND deleted_at IS NULL
	`, id)
	return scanUser(row)
}

func (r *UserRepo) GetByIDAny(ctx context.Context, id int64) (*domain.User, error) {
	row := r.db.Pool.QueryRow(ctx, `
		SELECT `+userSelectCols+` FROM users WHERE id=$1
	`, id)
	return scanUser(row)
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Login, &u.FirstName, &u.LastName, &u.PasswordHash,
		&u.Roles, &u.Status, &u.CreatedAt, &u.DeletedAt, &u.AvatarURL, &u.EmailVerifiedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (r *UserRepo) UpdatePassword(ctx context.Context, id int64, hash string) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET password_hash=$2, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
	`, id, hash)
	return err
}

func (r *UserRepo) UpdateAvatar(ctx context.Context, id int64, avatarURL string) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET avatar_url=$2, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
	`, id, avatarURL)
	return err
}

func (r *UserRepo) UpdateProfile(ctx context.Context, id int64, firstName, lastName string) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET first_name=$2, last_name=$3, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
	`, id, firstName, lastName)
	return err
}

func (r *UserRepo) AddRole(ctx context.Context, userID int64, role string) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET roles = array_append(roles, $2), updated_at=NOW()
		WHERE id=$1 AND NOT ($2 = ANY(roles)) AND deleted_at IS NULL`, userID, role)
	return err
}

func (r *UserRepo) UpdateLogin(ctx context.Context, id int64, login string) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET login=$2, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL
	`, id, login)
	return err
}

func (r *UserRepo) SetEmailVerified(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE users SET email_verified_at=$2, updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL AND email_verified_at IS NULL
	`, id, at)
	return err
}

func (r *UserRepo) ListAdmin(ctx context.Context, q AdminListQuery) ([]domain.User, int, error) {
	q.Limit, q.Offset = ClampAdminPage(q.Limit, q.Offset)
	where, args := adminUserWhere(q)
	var total int
	if err := r.db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := adminOrderSQL(q.OrderAsc)
	n := len(args) + 1
	sql := fmt.Sprintf(`SELECT `+userSelectCols+` FROM users%s ORDER BY created_at %s, id %s LIMIT $%d OFFSET $%d`, where, order, order, n, n+1)
	rows, err := r.db.Pool.Query(ctx, sql, append(args, q.Limit, q.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.Login, &u.FirstName, &u.LastName, &u.PasswordHash,
			&u.Roles, &u.Status, &u.CreatedAt, &u.DeletedAt, &u.AvatarURL, &u.EmailVerifiedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

func (r *UserRepo) SaveRefreshToken(ctx context.Context, userID int64, hash string, exp time.Time) error {
	_, err := r.db.Pool.Exec(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1,$2,$3)`, userID, hash, exp)
	return err
}

func (r *UserRepo) GetRefreshToken(ctx context.Context, hash string) (userID int64, exp time.Time, err error) {
	err = r.db.Pool.QueryRow(ctx, `
		SELECT rt.user_id, rt.expires_at
		FROM refresh_tokens rt
		JOIN users u ON u.id = rt.user_id
		WHERE rt.token_hash=$1 AND u.deleted_at IS NULL
	`, hash).Scan(&userID, &exp)
	return
}

// RefreshTokenGrace is how long an already rotated token still works: parallel
// tabs send the same cookie, and a reload can abort the response carrying the new one.
const RefreshTokenGrace = 5 * time.Minute

// RetireRefreshToken leaves the token valid for RefreshTokenGrace (reuse never
// extends it) and removes the user's expired tokens.
func (r *UserRepo) RetireRefreshToken(ctx context.Context, userID int64, hash string) error {
	now := time.Now()
	if _, err := r.db.Pool.Exec(ctx, `
		UPDATE refresh_tokens SET expires_at = LEAST(expires_at, $2) WHERE token_hash = $1
	`, hash, now.Add(RefreshTokenGrace)); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1 AND expires_at <= $2`, userID, now)
	return err
}

// DeleteRefreshToken ends the session, including its tokens still within RefreshTokenGrace.
func (r *UserRepo) DeleteRefreshToken(ctx context.Context, hash string) error {
	_, err := r.db.Pool.Exec(ctx, `
		DELETE FROM refresh_tokens rt USING refresh_tokens cur
		WHERE cur.token_hash = $1 AND rt.user_id = cur.user_id
		  AND (rt.id = cur.id OR rt.expires_at <= $2)
	`, hash, time.Now().Add(RefreshTokenGrace))
	return err
}

func (r *UserRepo) DeleteRefreshTokensForUser(ctx context.Context, userID int64) error {
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id=$1`, userID)
	return err
}

func (r *UserRepo) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := r.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM users
		WHERE deleted_at IS NULL AND status = 'ACTIVE' AND 'ROLE_ADMIN' = ANY(roles)
	`).Scan(&n)
	return n, err
}

func (r *UserRepo) FirstAdminID(ctx context.Context) (int64, error) {
	var id int64
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id FROM users
		WHERE deleted_at IS NULL AND 'ROLE_ADMIN' = ANY(roles)
		ORDER BY id
		LIMIT 1
	`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (r *UserRepo) ListAdminIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id FROM users
		WHERE deleted_at IS NULL AND status = 'ACTIVE' AND 'ROLE_ADMIN' = ANY(roles)
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *UserRepo) FirstAdminIDExcluding(ctx context.Context, excludeID int64) (int64, error) {
	var id int64
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id FROM users
		WHERE deleted_at IS NULL AND id <> $1 AND 'ROLE_ADMIN' = ANY(roles)
		ORDER BY id
		LIMIT 1
	`, excludeID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (r *UserRepo) SoftDelete(ctx context.Context, id int64) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM user_identities WHERE user_id = $1`, id); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE users
		SET
			email = 'deleted_' || id || '@deleted.local',
			login = 'deleted_' || id,
			status = 'DELETED',
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	// Оголошення лишаються для розгляду скарг, але без контактів; голоси зникають.
	if _, err = tx.Exec(ctx, `
		UPDATE classifieds
		SET status = 'archived', contact_text = '', contact_url = '', updated_at = NOW()
		WHERE user_id = $1
	`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM classified_recommendations WHERE user_id = $1`, id); err != nil {
		return err
	}

	// Паспорти й реєстраційні документи перевізника стираються; файли прибирає черга carrier_document_deletions.
	if _, err = tx.Exec(ctx, `
		DELETE FROM carrier_documents WHERE provider_id IN (SELECT id FROM providers WHERE user_id = $1)
	`, id); err != nil {
		return err
	}

	// Hide guide from public catalog and contact paywall.
	if _, err = tx.Exec(ctx, `
		UPDATE guide_profiles
		SET status = 'BLOCKED', updated_at = NOW()
		WHERE user_id = $1 AND status <> 'BLOCKED'
	`, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
