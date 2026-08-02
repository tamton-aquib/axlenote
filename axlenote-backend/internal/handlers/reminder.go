package handlers

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/axlenote/axlenote-backend/internal/repository"
	"github.com/gofiber/fiber/v2"
)

type CreateReminderRequest struct {
	VehicleID      int32  `json:"vehicle_id"`
	Title          string `json:"title"`
	Type           string `json:"type"`
	DueDate        string `json:"due_date"`
	DueOdometer    int32  `json:"due_odometer"`
	IsRecurring    bool   `json:"is_recurring"`
	IntervalKm     int32  `json:"interval_km"`
	IntervalMonths int32  `json:"interval_months"`
	Notes          string `json:"notes"`
}

type ReminderResponse struct {
	ID             int32  `json:"id"`
	VehicleID      int32  `json:"vehicle_id"`
	Title          string `json:"title"`
	Type           string `json:"type"`
	DueDate        string `json:"due_date"`
	DueOdometer    int32  `json:"due_odometer"`
	IsRecurring    bool   `json:"is_recurring"`
	IntervalKm     int32  `json:"interval_km"`
	IntervalMonths int32  `json:"interval_months"`
	Notes          string `json:"notes"`
	IsCompleted    bool   `json:"is_completed"`
}

func mapReminderToResponse(r repository.Reminder) ReminderResponse {
	var dateStr string
	if r.DueDate.Valid {
		dateStr = r.DueDate.Time.Format("2006-01-02")
	}

	return ReminderResponse{
		ID:             r.ID,
		VehicleID:      r.VehicleID.Int32,
		Title:          r.Title,
		Type:           r.Type.String,
		DueDate:        dateStr,
		DueOdometer:    r.DueOdometer.Int32,
		IsRecurring:    r.IsRecurring.Bool,
		IntervalKm:     r.IntervalKm.Int32,
		IntervalMonths: r.IntervalMonths.Int32,
		Notes:          r.Notes.String,
		IsCompleted:    r.IsCompleted.Bool,
	}
}

func (h *Handler) CreateReminder(c *fiber.Ctx) error {
	var req CreateReminderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var dueDate sql.NullTime
	if req.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DueDate)
		if err == nil {
			dueDate = sql.NullTime{Time: parsedDate, Valid: true}
		}
	}

	reminder, err := h.queries.CreateReminder(c.Context(), repository.CreateReminderParams{
		VehicleID:      sql.NullInt32{Int32: req.VehicleID, Valid: true},
		Title:          req.Title,
		Type:           sql.NullString{String: req.Type, Valid: req.Type != ""},
		DueDate:        dueDate,
		DueOdometer:    sql.NullInt32{Int32: req.DueOdometer, Valid: req.DueOdometer > 0},
		IsRecurring:    sql.NullBool{Bool: req.IsRecurring, Valid: true},
		IntervalKm:     sql.NullInt32{Int32: req.IntervalKm, Valid: req.IntervalKm > 0},
		IntervalMonths: sql.NullInt32{Int32: req.IntervalMonths, Valid: req.IntervalMonths > 0},
		Notes:          sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create reminder"})
	}

	return c.Status(201).JSON(fiber.Map{"data": mapReminderToResponse(reminder)})
}

func (h *Handler) UpdateReminder(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid reminder ID"})
	}

	var req CreateReminderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var dueDate sql.NullTime
	if req.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02", req.DueDate)
		if err == nil {
			dueDate = sql.NullTime{Time: parsedDate, Valid: true}
		}
	}

	reminder, err := h.queries.UpdateReminder(c.Context(), repository.UpdateReminderParams{
		ID:             int32(id),
		Title:          req.Title,
		Type:           sql.NullString{String: req.Type, Valid: req.Type != ""},
		DueDate:        dueDate,
		DueOdometer:    sql.NullInt32{Int32: req.DueOdometer, Valid: req.DueOdometer > 0},
		IsRecurring:    sql.NullBool{Bool: req.IsRecurring, Valid: true},
		IntervalKm:     sql.NullInt32{Int32: req.IntervalKm, Valid: req.IntervalKm > 0},
		IntervalMonths: sql.NullInt32{Int32: req.IntervalMonths, Valid: req.IntervalMonths > 0},
		Notes:          sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	})

	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Reminder not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update reminder"})
	}

	return c.JSON(fiber.Map{"data": mapReminderToResponse(reminder)})
}

func (h *Handler) DeleteReminder(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid reminder ID"})
	}

	affected, err := h.queries.DeleteReminder(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete reminder"})
	}
	if affected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Reminder not found"})
	}

	return c.JSON(fiber.Map{"message": "Reminder deleted"})
}

type UpcomingReminderResponse struct {
	ID          int32  `json:"id"`
	VehicleID   int32  `json:"vehicle_id"`
	VehicleName string `json:"vehicle_name"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	DueDate     string `json:"due_date"`
	DueOdometer int32  `json:"due_odometer"`
}

func (h *Handler) ListUpcomingReminders(c *fiber.Ctx) error {
	reminders, err := h.queries.ListUpcomingReminders(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch reminders"})
	}

	response := make([]UpcomingReminderResponse, len(reminders))
	for i, r := range reminders {
		var dateStr string
		if r.DueDate.Valid {
			dateStr = r.DueDate.Time.Format("2006-01-02")
		}
		response[i] = UpcomingReminderResponse{
			ID:          r.ID,
			VehicleID:   r.VehicleID.Int32,
			VehicleName: r.VehicleName,
			Title:       r.Title,
			Type:        r.Type.String,
			DueDate:     dateStr,
			DueOdometer: r.DueOdometer.Int32,
		}
	}

	return c.JSON(fiber.Map{"data": response})
}

func (h *Handler) ListReminders(c *fiber.Ctx) error {
	vehicleId, err := strconv.Atoi(c.Params("vehicleId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid vehicle ID"})
	}

	reminders, err := h.queries.ListRemindersByVehicle(c.Context(), sql.NullInt32{Int32: int32(vehicleId), Valid: true})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch reminders"})
	}

	response := make([]ReminderResponse, len(reminders))
	for i, r := range reminders {
		response[i] = mapReminderToResponse(r)
	}

	return c.JSON(fiber.Map{"data": response})
}

func (h *Handler) CompleteReminder(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid reminder ID"})
	}

	reminder, err := h.queries.GetReminder(c.Context(), int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Reminder not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	_, err = h.queries.CompleteReminder(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to complete reminder"})
	}

	// Spawn next instance for recurring reminders
	if reminder.IsRecurring.Bool {
		var newDueDate sql.NullTime
		if reminder.DueDate.Valid && reminder.IntervalMonths.Int32 > 0 {
			newTime := reminder.DueDate.Time.AddDate(0, int(reminder.IntervalMonths.Int32), 0)
			newDueDate = sql.NullTime{Time: newTime, Valid: true}
		}

		var newDueOdometer sql.NullInt32
		if reminder.DueOdometer.Valid && reminder.IntervalKm.Int32 > 0 {
			newOdo := reminder.DueOdometer.Int32 + reminder.IntervalKm.Int32
			newDueOdometer = sql.NullInt32{Int32: newOdo, Valid: true}
		}

		_, err = h.queries.CreateReminder(c.Context(), repository.CreateReminderParams{
			VehicleID:      reminder.VehicleID,
			Title:          reminder.Title,
			DueDate:        newDueDate,
			DueOdometer:    newDueOdometer,
			IsRecurring:    sql.NullBool{Bool: true, Valid: true},
			IntervalKm:     reminder.IntervalKm,
			IntervalMonths: reminder.IntervalMonths,
			Notes:          reminder.Notes,
		})
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to spawn next reminder"})
		}
	}

	return c.JSON(fiber.Map{"message": "Reminder completed"})
}
