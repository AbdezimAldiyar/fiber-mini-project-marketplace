package executor

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	execModels "marketplace_of_services/models/executor"
)

var (
	ErrExecutorProfileNotFound        = errors.New("executor_profile not found")
	ErrExecutorProfileDeleteForbidden = errors.New("executor profile cannot be deleted")
)

func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

// ----------------- GET -----------------

func GetExecutorProfileByExecutorID(executorID int) (execModels.ExecutorProfile, error) {
	var p execModels.ExecutorProfile

	const q = `
		SELECT profile_id, executor_id, executor_status, executor_verified, executor_experience_years,
		       executor_country, executor_company_name, created_at, updated_at, main_portfolio_id
		FROM executor_profile
		WHERE executor_id = $1
	`

	err := database.DB.QueryRow(q, executorID).Scan(
		&p.ProfileID,
		&p.ExecutorID,
		&p.ExecutorStatus,
		&p.ExecutorVerified,
		&p.ExecutorExperienceYears,
		&p.ExecutorCountry,
		&p.ExecutorCompanyName,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.MainPortfolioID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorProfile{}, ErrExecutorProfileNotFound
	}
	if err != nil {
		return execModels.ExecutorProfile{}, err
	}

	return p, nil
}

func GetExecutorProfilesPaginated(
	page, limit int,
	status string,
	verified *bool,
	minExp, maxExp int,
	country string,
) ([]execModels.ExecutorProfile, int, error) {

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	status = strings.TrimSpace(status)
	country = strings.TrimSpace(country)

	const q = `
		SELECT profile_id, executor_id, executor_status, executor_verified, executor_experience_years,
		       executor_country, executor_company_name, created_at, updated_at, main_portfolio_id
		FROM executor_profile
		WHERE ($1 = '' OR executor_status = $1)
		  AND ($2::boolean IS NULL OR executor_verified = $2)
		  AND executor_experience_years >= $3
		  AND ($4 = 0 OR executor_experience_years <= $4)
		  AND ($5 = '' OR executor_country = $5)
		ORDER BY profile_id DESC
		LIMIT $6 OFFSET $7
	`

	rows, err := database.DB.Query(q, status, verified, minExp, maxExp, country, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]execModels.ExecutorProfile, 0, limit)
	for rows.Next() {
		var p execModels.ExecutorProfile
		if err := rows.Scan(
			&p.ProfileID,
			&p.ExecutorID,
			&p.ExecutorStatus,
			&p.ExecutorVerified,
			&p.ExecutorExperienceYears,
			&p.ExecutorCountry,
			&p.ExecutorCompanyName,
			&p.CreatedAt,
			&p.UpdatedAt,
			&p.MainPortfolioID,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	const countQ = `
		SELECT COUNT(*)
		FROM executor_profile
		WHERE ($1 = '' OR executor_status = $1)
		  AND ($2::boolean IS NULL OR executor_verified = $2)
		  AND executor_experience_years >= $3
		  AND ($4 = 0 OR executor_experience_years <= $4)
		  AND ($5 = '' OR executor_country = $5)
	`

	var total int
	if err := database.DB.QueryRow(countQ, status, verified, minExp, maxExp, country).Scan(&total); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- POST -----------------

func CreateExecutorProfile(p execModels.ExecutorProfile) (execModels.ExecutorProfile, error) {
	if p.ExecutorID <= 0 {
		return execModels.ExecutorProfile{}, errors.New("executor_id must be > 0")
	}

	if strings.TrimSpace(p.ExecutorStatus) == "" {
		p.ExecutorStatus = "active"
	}
	if p.ExecutorExperienceYears < 0 {
		p.ExecutorExperienceYears = 0
	}

	const q = `
		INSERT INTO executor_profile (
			executor_id, executor_status, executor_verified, executor_experience_years,
			executor_country, executor_company_name, main_portfolio_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING profile_id, executor_id, executor_status, executor_verified, executor_experience_years,
		          executor_country, executor_company_name, created_at, updated_at, main_portfolio_id
	`

	var created execModels.ExecutorProfile
	err := database.DB.QueryRow(
		q,
		p.ExecutorID,
		p.ExecutorStatus,
		p.ExecutorVerified,
		p.ExecutorExperienceYears,
		p.ExecutorCountry,
		p.ExecutorCompanyName,
		p.MainPortfolioID,
	).Scan(
		&created.ProfileID,
		&created.ExecutorID,
		&created.ExecutorStatus,
		&created.ExecutorVerified,
		&created.ExecutorExperienceYears,
		&created.ExecutorCountry,
		&created.ExecutorCompanyName,
		&created.CreatedAt,
		&created.UpdatedAt,
		&created.MainPortfolioID,
	)
	if err != nil {
		return execModels.ExecutorProfile{}, err
	}

	return created, nil
}

// ----------------- PUT -----------------

func UpdateExecutorProfileFull(executorID int, p execModels.ExecutorProfile) (execModels.ExecutorProfile, error) {
	current, err := GetExecutorProfileByExecutorID(executorID)
	if err != nil {
		return execModels.ExecutorProfile{}, err
	}

	if strings.TrimSpace(p.ExecutorStatus) == "" {
		p.ExecutorStatus = current.ExecutorStatus
	}
	if p.ExecutorExperienceYears == 0 {
		p.ExecutorExperienceYears = current.ExecutorExperienceYears
	}
	if p.ExecutorExperienceYears < 0 {
		p.ExecutorExperienceYears = 0
	}

	if trimPtr(p.ExecutorCountry) == "" {
		p.ExecutorCountry = current.ExecutorCountry
	}
	if trimPtr(p.ExecutorCompanyName) == "" {
		p.ExecutorCompanyName = current.ExecutorCompanyName
	}

	if p.MainPortfolioID == nil {
		p.MainPortfolioID = current.MainPortfolioID
	} else if *p.MainPortfolioID == 0 {
		p.MainPortfolioID = nil
	}

	const q = `
		UPDATE executor_profile
		SET executor_status = $1,
		    executor_verified = $2,
		    executor_experience_years = $3,
		    executor_country = $4,
		    executor_company_name = $5,
		    main_portfolio_id = $6,
		    updated_at = NOW()
		WHERE executor_id = $7
		RETURNING profile_id, executor_id, executor_status, executor_verified, executor_experience_years,
		          executor_country, executor_company_name, created_at, updated_at, main_portfolio_id
	`

	var saved execModels.ExecutorProfile
	err = database.DB.QueryRow(
		q,
		p.ExecutorStatus,
		p.ExecutorVerified,
		p.ExecutorExperienceYears,
		p.ExecutorCountry,
		p.ExecutorCompanyName,
		p.MainPortfolioID,
		executorID,
	).Scan(
		&saved.ProfileID,
		&saved.ExecutorID,
		&saved.ExecutorStatus,
		&saved.ExecutorVerified,
		&saved.ExecutorExperienceYears,
		&saved.ExecutorCountry,
		&saved.ExecutorCompanyName,
		&saved.CreatedAt,
		&saved.UpdatedAt,
		&saved.MainPortfolioID,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorProfile{}, ErrExecutorProfileNotFound
	}
	if err != nil {
		return execModels.ExecutorProfile{}, err
	}

	return saved, nil
}

// ----------------- PATCH -----------------

func UpdateExecutorProfile(executorID int, patch map[string]any) (execModels.ExecutorProfile, error) {
	existing, err := GetExecutorProfileByExecutorID(executorID)
	if err != nil {
		return execModels.ExecutorProfile{}, err
	}

	if v, ok := patch["executor_status"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorProfile{}, errors.New("executor_status must be a string")
		}
		existing.ExecutorStatus = s
	}

	if v, ok := patch["executor_verified"]; ok {
		b, ok := v.(bool)
		if !ok {
			return execModels.ExecutorProfile{}, errors.New("executor_verified must be a boolean")
		}
		existing.ExecutorVerified = b
	}

	if v, ok := patch["executor_experience_years"]; ok {
		f, ok := v.(float64)
		if !ok {
			return execModels.ExecutorProfile{}, errors.New("executor_experience_years must be a number")
		}
		existing.ExecutorExperienceYears = int(f)
	}

	if v, ok := patch["executor_country"]; ok {
		if v == nil {
			existing.ExecutorCountry = nil
		} else {
			s, ok := v.(string)
			if !ok {
				return execModels.ExecutorProfile{}, errors.New("executor_country must be a string or null")
			}
			existing.ExecutorCountry = &s
		}
	}

	if v, ok := patch["executor_company_name"]; ok {
		if v == nil {
			existing.ExecutorCompanyName = nil
		} else {
			s, ok := v.(string)
			if !ok {
				return execModels.ExecutorProfile{}, errors.New("executor_company_name must be a string or null")
			}
			existing.ExecutorCompanyName = &s
		}
	}

	if v, ok := patch["main_portfolio_id"]; ok {
		if v == nil {
			existing.MainPortfolioID = nil
		} else {
			f, ok := v.(float64)
			if !ok {
				return execModels.ExecutorProfile{}, errors.New("main_portfolio_id must be a number or null")
			}
			i := int(f)
			if i == 0 {
				existing.MainPortfolioID = nil
			} else {
				existing.MainPortfolioID = &i
			}
		}
	}

	return UpdateExecutorProfileFull(executorID, existing)
}

// ----------------- DELETE -----------------

func DeleteExecutorProfile(executorID int) error {
	// проверяем существует ли профиль
	var verified bool
	var status string
	var mainPortfolioID sql.NullInt64

	err := database.DB.QueryRow(
		`SELECT executor_verified, executor_status, main_portfolio_id
		   FROM executor_profile
		  WHERE executor_id = $1`,
		executorID,
	).Scan(&verified, &status, &mainPortfolioID)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrExecutorProfileNotFound
	}
	if err != nil {
		return err
	}

	// баланс (если нет finances — считаем 0)
	var balance float64
	err = database.DB.QueryRow(
		`SELECT balance FROM executor_finances WHERE executor_id = $1`,
		executorID,
	).Scan(&balance)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if balance > 0 || verified || status == "active" || mainPortfolioID.Valid {
		return ErrExecutorProfileDeleteForbidden
	}

	res, err := database.DB.Exec(`DELETE FROM executor_profile WHERE executor_id = $1`, executorID)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return ErrExecutorProfileNotFound
	}

	return nil
}
