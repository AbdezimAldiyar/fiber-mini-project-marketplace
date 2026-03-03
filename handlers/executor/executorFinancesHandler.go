package executor

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"

	execModels "marketplace_of_services/models/executor"
	"marketplace_of_services/responses"
	execService "marketplace_of_services/services/executor"
)

func GetAllExecutorFinances(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	var filters execModels.ExecutorFinancesFilters

	if s := c.Query("executor_id"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 {
			return responses.Error(c, 400, "executor_id must be integer > 0")
		}
		filters.ExecutorID = &v
	}

	filters.Currency = strings.TrimSpace(c.Query("currency"))

	parseFloatPtr := func(key string) (*float64, error) {
		s := strings.TrimSpace(c.Query(key))
		if s == "" {
			return nil, nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, err
		}
		return &f, nil
	}

	var err error
	if filters.MinBalance, err = parseFloatPtr("min_balance"); err != nil {
		return responses.Error(c, 400, "min_balance must be number")
	}
	if filters.MaxBalance, err = parseFloatPtr("max_balance"); err != nil {
		return responses.Error(c, 400, "max_balance must be number")
	}
	if filters.MinEarned, err = parseFloatPtr("min_earned"); err != nil {
		return responses.Error(c, 400, "min_earned must be number")
	}
	if filters.MaxEarned, err = parseFloatPtr("max_earned"); err != nil {
		return responses.Error(c, 400, "max_earned must be number")
	}
	if filters.MinWithdrawn, err = parseFloatPtr("min_withdrawn"); err != nil {
		return responses.Error(c, 400, "min_withdrawn must be number")
	}
	if filters.MaxWithdrawn, err = parseFloatPtr("max_withdrawn"); err != nil {
		return responses.Error(c, 400, "max_withdrawn must be number")
	}

	items, total, err := execService.GetAllExecutorFinances(page, limit, filters)
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// ----------------- GET -----------------

func GetExecutorFinancesByExecutorID(c *fiber.Ctx) error {
	executorID, err := strconv.Atoi(c.Params("id"))
	if err != nil || executorID <= 0 {
		return responses.Error(c, 400, "invalid executor id")
	}

	it, err := execService.GetExecutorFinancesByExecutorID(executorID)
	if err != nil {
		if err == execService.ErrExecutorFinancesNotFound {
			return responses.Error(c, 404, "executor finances not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

func GetExecutorFinancesByID(c *fiber.Ctx) error {
	financesID, err := strconv.Atoi(c.Params("finances_id"))
	if err != nil || financesID <= 0 {
		return responses.Error(c, 400, "invalid finances id")
	}

	it, err := execService.GetExecutorFinancesByID(financesID)
	if err != nil {
		if err == execService.ErrExecutorFinancesNotFound {
			return responses.Error(c, 404, "executor finances not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, it)
}

// ----------------- POST -----------------
func CreateExecutorFinances(c *fiber.Ctx) error {
	var payload execModels.ExecutorFinances
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// executor_id берём из URL если маршрут /executors/:id/finances
	if idStr := c.Params("id"); idStr != "" {
		executorID, err := strconv.Atoi(idStr)
		if err != nil || executorID <= 0 {
			return responses.Error(c, 400, "invalid executor id")
		}
		payload.ExecutorID = executorID
	}

	if payload.ExecutorID <= 0 {
		return responses.Error(c, 400, "executor_id is required and must be > 0")
	}

	payload.Currency = strings.TrimSpace(payload.Currency)
	if payload.Currency == "" {
		return responses.Error(c, 400, "currency is required")
	}

	// запрет клиенту задавать финансовые значения и токен
	payload.Balance = 0
	payload.TotalEarned = 0
	payload.TotalWithdrawn = 0
	payload.PaymentToken = ""

	created, err := execService.CreateExecutorFinances(payload)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				return responses.Error(c, 400, "executor does not exist")
			case "23505":
				return responses.Error(c, 409, "finances for this executor_id already exists")
			}
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c.Status(201), created)
}

// ----------------- PUT -----------------
// ----------------- PUT -----------------
// PUT /executors/finances/:finances_id
func UpdateExecutorFinancesFull(c *fiber.Ctx) error {
	financesID, err := strconv.Atoi(c.Params("finances_id"))
	if err != nil || financesID <= 0 {
		return responses.Error(c, 400, "invalid finances id")
	}

	var payload execModels.ExecutorFinances
	if err := c.BodyParser(&payload); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрещаем менять системные поля и токен
	payload.FinancesID = 0
	payload.ExecutorID = 0
	payload.PaymentToken = ""

	// запрещаем менять финансовые суммы вручную
	if payload.Balance != 0 || payload.TotalEarned != 0 || payload.TotalWithdrawn != 0 {
		return responses.Error(c, 400, "balance/total_earned/total_withdrawn cannot be updated manually")
	}

	payload.Currency = strings.TrimSpace(payload.Currency)
	if payload.Currency == "" {
		return responses.Error(c, 400, "currency is required")
	}

	payload.BankName = strings.TrimSpace(payload.BankName)
	payload.CardBrand = strings.TrimSpace(payload.CardBrand)
	payload.CardLast4 = strings.TrimSpace(payload.CardLast4)

	// если last4 передали ө проверим простейше
	if payload.CardLast4 != "" && len(payload.CardLast4) != 4 {
		return responses.Error(c, 400, "card_last4 must be 4 digits")
	}

	updated, err := execService.UpdateExecutorFinancesFull(financesID, payload)
	if err != nil {
		if err == execService.ErrExecutorFinancesNotFound {
			return responses.Error(c, 404, "executor finances not found")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- PATCH -----------------

func UpdateExecutorFinances(c *fiber.Ctx) error {
	financesID, err := strconv.Atoi(c.Params("finances_id"))
	if err != nil || financesID <= 0 {
		return responses.Error(c, 400, "invalid finances id")
	}

	var patch map[string]any
	if err := c.BodyParser(&patch); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	// запрещённые поля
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
			return responses.Error(c, 400, k+" cannot be changed")
		}
	}

	// простая валидация last4 если передали
	if v, ok := patch["card_last4"]; ok {
		s, ok := v.(string)
		if !ok {
			return responses.Error(c, 400, "card_last4 must be string")
		}
		s = strings.TrimSpace(s)
		if s != "" && len(s) != 4 {
			return responses.Error(c, 400, "card_last4 must be 4 digits")
		}
		patch["card_last4"] = s
	}

	if v, ok := patch["currency"]; ok {
		s, ok := v.(string)
		if !ok {
			return responses.Error(c, 400, "currency must be string")
		}
		patch["currency"] = strings.TrimSpace(s)
	}
	if v, ok := patch["bank_name"]; ok {
		s, ok := v.(string)
		if !ok {
			return responses.Error(c, 400, "bank_name must be string")
		}
		patch["bank_name"] = strings.TrimSpace(s)
	}
	if v, ok := patch["card_brand"]; ok {
		s, ok := v.(string)
		if !ok {
			return responses.Error(c, 400, "card_brand must be string")
		}
		patch["card_brand"] = strings.TrimSpace(s)
	}

	updated, err := execService.UpdateExecutorFinances(financesID, patch)
	if err != nil {
		if err == execService.ErrExecutorFinancesNotFound {
			return responses.Error(c, 404, "executor finances not found")
		}
		return responses.Error(c, 400, err.Error())
	}

	return responses.Success(c, updated)
}

// ----------------- DELETE -----------------

func DeleteExecutorFinances(c *fiber.Ctx) error {
	financesID, err := strconv.Atoi(c.Params("finances_id"))
	if err != nil || financesID <= 0 {
		return responses.Error(c, 400, "invalid finances id")
	}

	if err := execService.DeleteExecutorFinances(financesID); err != nil {
		if err == execService.ErrExecutorFinancesNotFound {
			return responses.Error(c, 404, "executor finances not found")
		}
		if strings.Contains(err.Error(), "cannot delete finances") {
			return responses.Error(c, 409, "cannot delete, there are funds on balance")
		}
		return responses.Error(c, 500, err.Error())
	}

	return responses.Success(c, fiber.Map{
		"message":     "executor finances deleted",
		"finances_id": financesID,
	})
}
