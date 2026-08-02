package handlers

import (
	"database/sql"
	"log"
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

func parseFloatField(s string) float64 {
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Printf("Warning: stored value %q is not a valid number: %v", s, err)
		return 0
	}
	return v
}

func mapFuelLogToResponse(f repository.FuelLog) FuelLogResponse {
	return FuelLogResponse{
		ID:            f.ID,
		VehicleID:     f.VehicleID.Int32,
		Date:          f.Date.Format("2006-01-02"),
		Odometer:      f.Odometer,
		Liters:        parseFloatField(f.Liters),
		PricePerLiter: parseFloatField(f.PricePerLiter),
		TotalCost:     parseFloatField(f.TotalCost),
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
		Notes:         sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create fuel log"})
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
				liters := parseFloatField(l.Liters)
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
		Notes:         sql.NullString{String: req.Notes, Valid: req.Notes != ""},
	})

	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Fuel log not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update fuel log"})
	}

	return c.JSON(fiber.Map{"data": mapFuelLogToResponse(log)})
}

func (h *Handler) DeleteFuelLog(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fuel log ID"})
	}

	affected, err := h.queries.DeleteFuelLog(c.Context(), int32(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete fuel log"})
	}
	if affected == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Fuel log not found"})
	}

	return c.JSON(fiber.Map{"message": "Deleted successfully"})
}
