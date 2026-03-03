package executor

import (
	"database/sql"
	"errors"
	"strings"

	"marketplace_of_services/database"
	execModels "marketplace_of_services/models/executor"

	"github.com/google/uuid" //нужен чтобы в Go генерировать уникальный payment_token
)

var (
	ErrExecutorFinancesNotFound = errors.New("executor finances not found")
	ErrClientNotFound           = errors.New("client not found")
	ErrClientHasAnyRelations    = errors.New("client has related records")
)

// ----------------- GET -----------------

func GetExecutorFinancesByID(financesID int) (execModels.ExecutorFinances, error) {
	var it execModels.ExecutorFinances

	q := `
		SELECT finances_id, executor_id, balance, total_earned, total_withdrawn, currency, created_at, updated_at,
		       bank_name, card_brand, card_last4, payment_token
		FROM executor_finances
		WHERE finances_id = $1
	`

	err := database.DB.QueryRow(q, financesID).Scan(
		&it.FinancesID, &it.ExecutorID, &it.Balance, &it.TotalEarned, &it.TotalWithdrawn,
		&it.Currency, &it.CreatedAt, &it.UpdatedAt,
		&it.BankName, &it.CardBrand, &it.CardLast4, &it.PaymentToken,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorFinances{}, ErrExecutorFinancesNotFound
	}
	return it, err
}

// ----------------- GET -----------------

func GetExecutorFinancesByExecutorID(executorID int) (execModels.ExecutorFinances, error) {
	var it execModels.ExecutorFinances

	q := `
		SELECT finances_id, executor_id, balance, total_earned, total_withdrawn, currency, created_at, updated_at,
		       bank_name, card_brand, card_last4, payment_token
		FROM executor_finances
		WHERE executor_id = $1
	`

	err := database.DB.QueryRow(q, executorID).Scan(
		&it.FinancesID, &it.ExecutorID, &it.Balance, &it.TotalEarned, &it.TotalWithdrawn,
		&it.Currency, &it.CreatedAt, &it.UpdatedAt,
		&it.BankName, &it.CardBrand, &it.CardLast4, &it.PaymentToken,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorFinances{}, ErrExecutorFinancesNotFound
	}
	return it, err
}

// ----------------- GET-----------------

func GetAllExecutorFinances(
	page, limit int,
	f execModels.ExecutorFinancesFilters,
) ([]execModels.ExecutorFinances, int, error) {

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var executorID any = nil
	if f.ExecutorID != nil {
		executorID = *f.ExecutorID
	}

	var currency any = nil
	if strings.TrimSpace(f.Currency) != "" {
		currency = strings.TrimSpace(f.Currency)
	}

	var minBalance any = nil
	if f.MinBalance != nil {
		minBalance = *f.MinBalance
	}
	var maxBalance any = nil
	if f.MaxBalance != nil {
		maxBalance = *f.MaxBalance
	}

	var minEarned any = nil
	if f.MinEarned != nil {
		minEarned = *f.MinEarned
	}
	var maxEarned any = nil
	if f.MaxEarned != nil {
		maxEarned = *f.MaxEarned
	}

	var minWithdrawn any = nil
	if f.MinWithdrawn != nil {
		minWithdrawn = *f.MinWithdrawn
	}
	var maxWithdrawn any = nil
	if f.MaxWithdrawn != nil {
		maxWithdrawn = *f.MaxWithdrawn
	}

	whereSQL := `
		WHERE ($1::int IS NULL OR executor_id = $1)
		  AND ($2::text IS NULL OR currency = $2)
		  AND ($3::numeric IS NULL OR balance >= $3)
		  AND ($4::numeric IS NULL OR balance <= $4)
		  AND ($5::numeric IS NULL OR total_earned >= $5)
		  AND ($6::numeric IS NULL OR total_earned <= $6)
		  AND ($7::numeric IS NULL OR total_withdrawn >= $7)
		  AND ($8::numeric IS NULL OR total_withdrawn <= $8)
	`

	countQ := `SELECT COUNT(*) FROM executor_finances ` + whereSQL
	var total int
	if err := database.DB.QueryRow(
		countQ,
		executorID, currency,
		minBalance, maxBalance,
		minEarned, maxEarned,
		minWithdrawn, maxWithdrawn,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := `
		SELECT finances_id, executor_id, balance, total_earned, total_withdrawn, currency, created_at, updated_at,
		       bank_name, card_brand, card_last4, payment_token
		FROM executor_finances
	` + whereSQL + `
		ORDER BY finances_id DESC
		LIMIT $9 OFFSET $10
	`

	rows, err := database.DB.Query(
		listQ,
		executorID, currency,
		minBalance, maxBalance,
		minEarned, maxEarned,
		minWithdrawn, maxWithdrawn,
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]execModels.ExecutorFinances, 0, limit)
	for rows.Next() {
		var it execModels.ExecutorFinances
		if err := rows.Scan(
			&it.FinancesID, &it.ExecutorID, &it.Balance, &it.TotalEarned, &it.TotalWithdrawn,
			&it.Currency, &it.CreatedAt, &it.UpdatedAt,
			&it.BankName, &it.CardBrand, &it.CardLast4, &it.PaymentToken,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ----------------- POST -----------------

func CreateExecutorFinances(payload execModels.ExecutorFinances) (execModels.ExecutorFinances, error) {
	var created execModels.ExecutorFinances

	// токен генерится сам
	payload.PaymentToken = "tok_" + uuid.New().String()

	q := `
		INSERT INTO executor_finances (
			executor_id, balance, total_earned, total_withdrawn, currency,
			bank_name, card_brand, card_last4, payment_token
		)
		VALUES ($1, 0, 0, 0, $2, $3, $4, $5, $6)
		RETURNING finances_id, executor_id, balance, total_earned, total_withdrawn, currency, created_at, updated_at,
		          bank_name, card_brand, card_last4, payment_token
	`

	err := database.DB.QueryRow(
		q,
		payload.ExecutorID,
		strings.TrimSpace(payload.Currency),
		strings.TrimSpace(payload.BankName),
		strings.TrimSpace(payload.CardBrand),
		strings.TrimSpace(payload.CardLast4),
		payload.PaymentToken,
	).Scan(
		&created.FinancesID, &created.ExecutorID, &created.Balance, &created.TotalEarned,
		&created.TotalWithdrawn, &created.Currency, &created.CreatedAt, &created.UpdatedAt,
		&created.BankName, &created.CardBrand, &created.CardLast4, &created.PaymentToken,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorFinances{}, err
	}
	return created, err
}

// ----------------- PUT -----------------

func UpdateExecutorFinancesFull(financesID int, payload execModels.ExecutorFinances) (execModels.ExecutorFinances, error) {
	var updated execModels.ExecutorFinances

	q := `
		UPDATE executor_finances
		SET balance = $1,
		    total_earned = $2,
		    total_withdrawn = $3,
		    currency = $4,
		    bank_name = $5,
		    card_brand = $6,
		    card_last4 = $7,
		    updated_at = NOW()
		WHERE finances_id = $8
		RETURNING finances_id, executor_id, balance, total_earned, total_withdrawn, currency, created_at, updated_at,
		          bank_name, card_brand, card_last4, payment_token
	`

	err := database.DB.QueryRow(
		q,
		payload.Balance,
		payload.TotalEarned,
		payload.TotalWithdrawn,
		payload.Currency,
		payload.BankName,
		payload.CardBrand,
		payload.CardLast4,
		financesID,
	).Scan(
		&updated.FinancesID, &updated.ExecutorID, &updated.Balance, &updated.TotalEarned,
		&updated.TotalWithdrawn, &updated.Currency, &updated.CreatedAt, &updated.UpdatedAt,
		&updated.BankName, &updated.CardBrand, &updated.CardLast4, &updated.PaymentToken,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return execModels.ExecutorFinances{}, ErrExecutorFinancesNotFound
	}
	return updated, err
}

// ----------------- PATCH -----------------

func UpdateExecutorFinances(financesID int, patch map[string]any) (execModels.ExecutorFinances, error) {
	current, err := GetExecutorFinancesByID(financesID)
	if err != nil {
		return execModels.ExecutorFinances{}, err
	}

	// запрещённые поля (на всякий случай, даже если handler уже проверил)
	forbidden := map[string]bool{
		"finances_id":     true,
		"executor_id":     true,
		"created_at":      true,
		"updated_at":      true,
		"payment_token":   true,
		"balance":         true,
		"total_earned":    true,
		"total_withdrawn": true,
	}
	for k := range patch {
		if forbidden[k] {
			return execModels.ExecutorFinances{}, errors.New(k + " cannot be changed")
		}
	}

	// тут разрешаю менять только эти поля
	if v, ok := patch["currency"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorFinances{}, errors.New("currency must be a string")
		}
		current.Currency = strings.TrimSpace(s)
		if current.Currency == "" {
			return execModels.ExecutorFinances{}, errors.New("currency cannot be empty")
		}
	}

	if v, ok := patch["bank_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorFinances{}, errors.New("bank_name must be a string")
		}
		current.BankName = strings.TrimSpace(s)
	}

	if v, ok := patch["card_brand"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorFinances{}, errors.New("card_brand must be a string")
		}
		current.CardBrand = strings.TrimSpace(s)
	}

	if v, ok := patch["card_last4"]; ok {
		s, ok := v.(string)
		if !ok {
			return execModels.ExecutorFinances{}, errors.New("card_last4 must be a string")
		}
		s = strings.TrimSpace(s)
		if s != "" && len(s) != 4 {
			return execModels.ExecutorFinances{}, errors.New("card_last4 must be 4 digits")
		}
		current.CardLast4 = s
	}

	return UpdateExecutorFinancesFull(financesID, current)
}

// ----------------- DELETE -----------------

func DeleteExecutorFinances(financesID int) error {
	// проверяем что запись существует и читаем суммы
	var balance, totalEarned, totalWithdrawn float64

	err := database.DB.QueryRow(
		`SELECT balance, total_earned, total_withdrawn
		   FROM executor_finances
		  WHERE finances_id = $1`,
		financesID,
	).Scan(&balance, &totalEarned, &totalWithdrawn)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrExecutorFinancesNotFound
	}
	if err != nil {
		return err
	}

	// запрет удаления если есть деньги/история
	if balance != 0 {
		return errors.New("cannot delete finances: balance is not zero")
	}
	if totalEarned != 0 || totalWithdrawn != 0 {
		return errors.New("cannot delete finances: totals are not zero")
	}

	// удаляем
	res, err := database.DB.Exec(
		`DELETE FROM executor_finances WHERE finances_id = $1`,
		financesID,
	)
	if err != nil {
		return err
	}

	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return ErrExecutorFinancesNotFound
	}

	return nil
}
