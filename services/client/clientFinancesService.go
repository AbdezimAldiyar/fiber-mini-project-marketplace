package client

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"

	"marketplace_of_services/database"
	clientModels "marketplace_of_services/models/client"
)

var (
	ErrClientFinancesNotFound = errors.New("client finances not found")
	ErrClientFinancesConflict = errors.New("client finances already exists for this client")
	ErrCannotDeleteFinances   = errors.New("cannot delete finances")
)

func normalizeCurrency(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

// numeric(12,2) => максимум 10 цифр до точки
func validateMoney(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return errors.New("invalid number")
	}
	if v < 0 {
		return errors.New("must be >= 0")
	}
	if v > 9999999999.99 {
		return errors.New("too large for numeric(12,2)")
	}
	return nil
}

func makeToken() string {
	return "tok_" + uuid.NewString()
}

// ----------------- GET -----------------

func GetClientFinancesByID(financeID int) (clientModels.ClientFinances, error) {
	var it clientModels.ClientFinances

	q := `
SELECT finance_id, client_id, balance, total_paid, total_refunded, currency, created_at, updated_at,
       COALESCE(bank_name,''), COALESCE(card_brand,''), COALESCE(card_last4,''), COALESCE(payment_token,'')
FROM client_finances
WHERE finance_id = $1
`
	err := database.DB.QueryRow(q, financeID).Scan(
		&it.FinanceID, &it.ClientID, &it.Balance, &it.TotalPaid, &it.TotalRefunded,
		&it.Currency, &it.CreatedAt, &it.UpdatedAt,
		&it.BankName, &it.CardBrand, &it.CardLast4, &it.PaymentToken,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientFinances{}, ErrClientFinancesNotFound
	}
	return it, err
}

// ----------------- GET -----------------

func GetClientFinancesByClientID(clientID int) (clientModels.ClientFinances, error) {
	var it clientModels.ClientFinances

	q := `
SELECT finance_id, client_id, balance, total_paid, total_refunded, currency, created_at, updated_at,
       COALESCE(bank_name,''), COALESCE(card_brand,''), COALESCE(card_last4,''), COALESCE(payment_token,'')
FROM client_finances
WHERE client_id = $1
`
	err := database.DB.QueryRow(q, clientID).Scan(
		&it.FinanceID, &it.ClientID, &it.Balance, &it.TotalPaid, &it.TotalRefunded,
		&it.Currency, &it.CreatedAt, &it.UpdatedAt,
		&it.BankName, &it.CardBrand, &it.CardLast4, &it.PaymentToken,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientModels.ClientFinances{}, ErrClientFinancesNotFound
	}
	return it, err
}

// ---------- GET all (simple, with pagination + optional filters) ----------

func GetAllClientFinances(page, limit int, f clientModels.ClientFinancesFilters) ([]clientModels.ClientFinances, int, error) {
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

	conds := make([]string, 0)
	args := make([]any, 0)
	i := 1

	if f.ClientID != nil {
		conds = append(conds, fmt.Sprintf("client_id = $%d", i))
		args = append(args, *f.ClientID)
		i++
	}
	if strings.TrimSpace(f.Currency) != "" {
		conds = append(conds, fmt.Sprintf("currency = $%d", i))
		args = append(args, normalizeCurrency(f.Currency))
		i++
	}
	if f.MinBalance != nil {
		conds = append(conds, fmt.Sprintf("balance >= $%d", i))
		args = append(args, *f.MinBalance)
		i++
	}
	if f.MaxBalance != nil {
		conds = append(conds, fmt.Sprintf("balance <= $%d", i))
		args = append(args, *f.MaxBalance)
		i++
	}
	if f.MinPaid != nil {
		conds = append(conds, fmt.Sprintf("total_paid >= $%d", i))
		args = append(args, *f.MinPaid)
		i++
	}
	if f.MaxPaid != nil {
		conds = append(conds, fmt.Sprintf("total_paid <= $%d", i))
		args = append(args, *f.MaxPaid)
		i++
	}
	if f.MinRefund != nil {
		conds = append(conds, fmt.Sprintf("total_refunded >= $%d", i))
		args = append(args, *f.MinRefund)
		i++
	}
	if f.MaxRefund != nil {
		conds = append(conds, fmt.Sprintf("total_refunded <= $%d", i))
		args = append(args, *f.MaxRefund)
		i++
	}

	whereSQL := ""
	if len(conds) > 0 {
		whereSQL = "WHERE " + strings.Join(conds, " AND ")
	}

	// total
	var total int
	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM client_finances %s`, whereSQL)
	if err := database.DB.QueryRow(countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// list
	limitPos := len(args) + 1
	offsetPos := len(args) + 2
	listQ := fmt.Sprintf(`
SELECT finance_id, client_id, balance, total_paid, total_refunded, currency, created_at, updated_at,
       COALESCE(bank_name,''), COALESCE(card_brand,''), COALESCE(card_last4,''), COALESCE(payment_token,'')
FROM client_finances
%s
ORDER BY finance_id DESC
LIMIT $%d OFFSET $%d
`, whereSQL, limitPos, offsetPos)

	args = append(args, limit, offset)
	rows, err := database.DB.Query(listQ, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]clientModels.ClientFinances, 0)
	for rows.Next() {
		var it clientModels.ClientFinances
		if err := rows.Scan(
			&it.FinanceID, &it.ClientID, &it.Balance, &it.TotalPaid, &it.TotalRefunded,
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

func CreateClientFinances(payload clientModels.ClientFinances) (clientModels.ClientFinances, error) {
	payload.Currency = normalizeCurrency(payload.Currency)

	if payload.ClientID <= 0 {
		return clientModels.ClientFinances{}, errors.New("client_id must be > 0")
	}
	if payload.Currency == "" {
		return clientModels.ClientFinances{}, errors.New("currency is required")
	}
	if err := validateMoney(payload.Balance); err != nil {
		return clientModels.ClientFinances{}, fmt.Errorf("balance: %w", err)
	}
	if err := validateMoney(payload.TotalPaid); err != nil {
		return clientModels.ClientFinances{}, fmt.Errorf("total_paid: %w", err)
	}
	if err := validateMoney(payload.TotalRefunded); err != nil {
		return clientModels.ClientFinances{}, fmt.Errorf("total_refunded: %w", err)
	}

	payload.BankName = strings.TrimSpace(payload.BankName)
	payload.CardBrand = strings.TrimSpace(payload.CardBrand)
	payload.CardLast4 = strings.TrimSpace(payload.CardLast4)

	token := makeToken()

	var created clientModels.ClientFinances
	q := `
INSERT INTO client_finances (client_id, balance, total_paid, total_refunded, currency, bank_name, card_brand, card_last4, payment_token)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
RETURNING finance_id, client_id, balance, total_paid, total_refunded, currency, created_at, updated_at,
          COALESCE(bank_name,''), COALESCE(card_brand,''), COALESCE(card_last4,''), COALESCE(payment_token,'')
`
	err := database.DB.QueryRow(
		q,
		payload.ClientID, payload.Balance, payload.TotalPaid, payload.TotalRefunded, payload.Currency,
		payload.BankName, payload.CardBrand, payload.CardLast4, token,
	).Scan(
		&created.FinanceID, &created.ClientID, &created.Balance, &created.TotalPaid, &created.TotalRefunded,
		&created.Currency, &created.CreatedAt, &created.UpdatedAt,
		&created.BankName, &created.CardBrand, &created.CardLast4, &created.PaymentToken,
	)

	return created, err
}

// ----------------- PUT -----------------

func UpdateClientFinancesFull(financeID int, payload clientModels.ClientFinances) (clientModels.ClientFinances, error) {
	if financeID <= 0 {
		return clientModels.ClientFinances{}, errors.New("finance_id must be > 0")
	}

	payload.Currency = strings.TrimSpace(payload.Currency)
	payload.BankName = strings.TrimSpace(payload.BankName)
	payload.CardBrand = strings.TrimSpace(payload.CardBrand)
	payload.CardLast4 = strings.TrimSpace(payload.CardLast4)

	if payload.Currency == "" {
		return clientModels.ClientFinances{}, errors.New("currency is required")
	}

	var updated clientModels.ClientFinances
	err := database.DB.QueryRow(
		`UPDATE client_finances
		   SET currency = $1,
		       bank_name = $2,
		       card_brand = $3,
		       card_last4 = $4,
		       updated_at = NOW()
		 WHERE finance_id = $5
		 RETURNING finance_id, client_id, balance, total_paid, total_refunded, currency,
		           created_at, updated_at, bank_name, card_brand, card_last4, payment_token`,
		payload.Currency, payload.BankName, payload.CardBrand, payload.CardLast4, financeID,
	).Scan(
		&updated.FinanceID,
		&updated.ClientID,
		&updated.Balance,
		&updated.TotalPaid,
		&updated.TotalRefunded,
		&updated.Currency,
		&updated.CreatedAt,
		&updated.UpdatedAt,
		&updated.BankName,
		&updated.CardBrand,
		&updated.CardLast4,
		&updated.PaymentToken,
	)

	if err == sql.ErrNoRows {
		return clientModels.ClientFinances{}, ErrClientFinancesNotFound
	}
	if err != nil {
		return clientModels.ClientFinances{}, err
	}

	return updated, nil
}

// ----------------- PATCH -----------------

func UpdateClientFinances(financeID int, patch map[string]any) (clientModels.ClientFinances, error) {
	if financeID <= 0 {
		return clientModels.ClientFinances{}, errors.New("finance_id must be > 0")
	}

	// запретные поля включая деньги
	forbidden := map[string]bool{
		"finance_id":     true,
		"client_id":      true,
		"payment_token":  true,
		"created_at":     true,
		"updated_at":     true,
		"balance":        true,
		"total_paid":     true,
		"total_refunded": true,
	}
	for k := range patch {
		if forbidden[k] {
			return clientModels.ClientFinances{}, errors.New(k + " cannot be changed")
		}
	}

	// берём текущую запись, меняем только разрешённое, затем вызываем PUT-функцию
	current, err := GetClientFinancesByID(financeID)
	if err != nil {
		return clientModels.ClientFinances{}, err
	}

	if v, ok := patch["currency"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientFinances{}, errors.New("currency must be string")
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return clientModels.ClientFinances{}, errors.New("currency cannot be empty")
		}
		current.Currency = s
	}

	if v, ok := patch["bank_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientFinances{}, errors.New("bank_name must be string")
		}
		current.BankName = strings.TrimSpace(s)
	}

	if v, ok := patch["card_brand"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientFinances{}, errors.New("card_brand must be string")
		}
		current.CardBrand = strings.TrimSpace(s)
	}

	if v, ok := patch["card_last4"]; ok {
		s, ok := v.(string)
		if !ok {
			return clientModels.ClientFinances{}, errors.New("card_last4 must be string")
		}
		s = strings.TrimSpace(s)
		if s != "" && len(s) != 4 {
			return clientModels.ClientFinances{}, errors.New("card_last4 must be 4 chars")
		}
		current.CardLast4 = s
	}

	// обновляем через Full (она не трогает деньги)
	return UpdateClientFinancesFull(financeID, current)
}

// ----------------- DELETE -----------------

func DeleteClientFinances(financeID int) error {
	// существует ли запись
	var exists bool
	if err := database.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM client_finances WHERE finance_id = $1)`,
		financeID,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrClientFinancesNotFound
	}

	// нельзя удалить если есть деньги и т.д
	var balance, paid, refunded float64
	if err := database.DB.QueryRow(
		`SELECT balance, total_paid, total_refunded FROM client_finances WHERE finance_id = $1`,
		financeID,
	).Scan(&balance, &paid, &refunded); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrClientFinancesNotFound
		}
		return err
	}

	if balance > 0 {
		return ErrCannotDeleteFinances
	}
	if paid > refunded {
		return ErrCannotDeleteFinances
	}

	res, err := database.DB.Exec(`DELETE FROM client_finances WHERE finance_id = $1`, financeID)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrClientFinancesNotFound
	}
	return nil
}
