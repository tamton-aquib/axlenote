package handlers

import (
	"database/sql"
	"sort"
	"strconv"
	"time"

	"github.com/axlenote/axlenote-backend/internal/repository"
	"github.com/gofiber/fiber/v2"
)

type CreateFuelLogRequest struct {
	VehicleID     int32   `json:"vehicle_id"`
	Date          string  `json:"date"`
	Odometer      int32   `json:"odometer"`
	Liters        float64 `json:"liters"`
	PricePerLiter float64 `json:"price_per_liter"`
	TotalCost     float64 `json:"total_cost"`
	FullTank      bool    `json:"full_tank"`
	Notes         string  `json:"notes"`
}

type FuelLogResponse struct {
	ID            int32   `json:"id"`
	VehicleID     int32   `json:"vehicle_id"`
	Date          string  `json:"date"`
	Odometer      int32   `json:"odometer"`
	Liters        float64 `json:"liters"`
	PricePerLiter float64 `json:"price_per_liter"`
	TotalCost     float64 `json:"total_cost"`
	FullTank      bool    `json:"full_tank"`
	Notes         string  `json:"notes"`
	Mileage       float64 `json:"mileage"`
}

func computeMileage(f repository.FuelLog, prev repository.FuelLog) float64 {
	liters, _ := strconv.ParseFloat(f.Liters, 64)
	diff := f.Odometer - prev.Odometer
	if liters > 0 && diff > 0 {
		return float64(diff) / liters
	}
	return 0
}

func mapFuelLogToResponse(f repository.FuelLog) FuelLogResponse {
	liters, _ := strconv.ParseFloat(f.Liters, 64)
	price, _ := strconv.ParseFloat(f.PricePerLiter, 64)
	total, _ := strconv.ParseFloat(f.TotalCost, 64)

	return FuelLogResponse{
		ID:            f.ID,
		VehicleID:     f.VehicleID.Int32,
		Date:          f.Date.Format("2006-01-02"),
		Odometer:      f.Odometer,
		Liters:        liters,
		PricePerLiter: price,
		TotalCost:     total,
		FullTank:      f.FullTank.Bool,
		Notes:         f.Notes.String,
		Mileage:       0,
	}
}

func (h *Handler) CreateFuelLog(c *fiber.Ctx) error {
	var req CreateFuelLogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	parsedDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format, use YYYY-MM-DD"})
	}

	if req.Odometer <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Odometer must be greater than 0"})
	}

	today := time.Now().Format("2006-01-02")
	if req.Date >= today {
		maxOdo, err := h.queries.GetMaxOdometerByVehicle(c.Context(), sql.NullInt32{Int32: req.VehicleID, Valid: true})
		if err == nil && maxOdo > 0 && req.Odometer < maxOdo {
			return c.Status(400).JSON(fiber.Map{"error": "Odometer cannot be less than previous maximum"})
		}
	}

	log, err := h.queries.CreateFuelLog(c.Context(), repository.CreateFuelLogParams{
		VehicleID:     sql.NullInt32{Int32: req.VehicleID, Valid: true},
		Date:          parsedDate,
		Odometer:      req.Odometer,
		Liters:        floatToString(req.Liters),
		PricePerLiter: floatToString(req.PricePerLiter),
		TotalCost:     floatToString(req.TotalCost),
		FullTank:      sql.NullBool{Bool: req.FullTank, Valid: true},
		Notes:         sql.NullString{String: sanitize(req.Notes), Valid: req.Notes != ""},
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create fuel log", "details": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{"data": mapFuelLogToResponse(log)})
}

func (h *Handler) ListFuelLogs(c *fiber.Ctx) error {
	vehicleId, err := strconv.Atoi(c.Params("vehicleId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid vehicle ID"})
	}

	// Fetch ascending for mileage computation
	logs, err := h.queries.ListFuelLogsByVehicleAsc(c.Context(), sql.NullInt32{Int32: int32(vehicleId), Valid: true})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch fuel logs"})
	}

	response := make([]FuelLogResponse, len(logs))
	for i, l := range logs {
		response[i] = mapFuelLogToResponse(l)
		
		if l.FullTank.Bool {
			var prevOdometer int32 = 0
			for _, otherLog := range logs {
				if otherLog.Odometer < l.Odometer && otherLog.Odometer > prevOdometer {
					prevOdometer = otherLog.Odometer
				}
			}
			
			if prevOdometer > 0 {
				distance := float64(l.Odometer - prevOdometer)
				liters, _ := strconv.ParseFloat(l.Liters, 64)
				if distance > 0 && liters > 0 {
					response[i].Mileage = distance / liters
				}
			}
		}
	}

	// Return in descending order (most recent first)
	sort.Slice(response, func(i, j int) bool {
		return response[i].Date > response[j].Date
	})

	return c.JSON(fiber.Map{"data": response})
}

func (h *Handler) UpdateFuelLog(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fuel log ID"})
	}

	var req CreateFuelLogRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	parsedDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format, use YYYY-MM-DD"})
	}

	log, err := h.queries.UpdateFuelLog(c.Context(), repository.UpdateFuelLogParams{
		ID:            int32(id),
		Date:          parsedDate,
		Odometer:      req.Odometer,
		Liters:        floatToString(req.Liters),
		PricePerLiter: floatToString(req.PricePerLiter),
		TotalCost:     floatToString(req.TotalCost),
		FullTank:      sql.NullBool{Bool: req.FullTank, Valid: true},
		Notes:         sql.NullString{String: sanitize(req.Notes), Valid: req.Notes != ""},
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update fuel log"})
	}

	return c.JSON(fiber.Map{"data": mapFuelLogToResponse(log)})
}

func (h *Handler) DeleteFuelLog(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fuel log ID"})
	}

	err = h.queries.DeleteFuelLog(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete fuel log"})
	}

	return c.JSON(fiber.Map{"message": "Deleted successfully"})
}
