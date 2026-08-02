package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/axlenote/axlenote-backend/internal/notification"
	"github.com/axlenote/axlenote-backend/internal/repository"
)

type Scheduler struct {
	db       *sql.DB
	queries  *repository.Queries
	notifier *notification.Service
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func New(db *sql.DB, queries *repository.Queries, notifier *notification.Service) *Scheduler {
	return &Scheduler{
		db:       db,
		queries:  queries,
		notifier: notifier,
		stopCh:   make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.checkReminders()
	}()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			if err := s.checkReminders(); err != nil {
				// DB or query hiccup — retry soon instead of waiting for the next hourly tick
				log.Printf("Scheduler: reminder check failed: %v (retrying in 1 minute)", err)
				select {
				case <-time.After(1 * time.Minute):
					continue
				case <-s.stopCh:
					return
				}
			}
			select {
			case <-ticker.C:
			case <-s.stopCh:
				return
			}
		}
	}()
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.wg.Wait()
}

func (s *Scheduler) checkReminders() error {
	ctx := context.Background()

	vehicles, err := s.queries.ListVehicles(ctx)
	if err != nil {
		return err
	}

	for _, v := range vehicles {
		reminders, err := s.queries.ListRemindersByVehicle(ctx, sql.NullInt32{Int32: v.ID, Valid: true})
		if err != nil {
			continue
		}
		if len(reminders) == 0 {
			continue
		}

		currentOdo, err := s.queries.GetMaxOdometerByVehicle(ctx, sql.NullInt32{Int32: v.ID, Valid: true})
		if err != nil {
			currentOdo = 0
		}

		for _, r := range reminders {
			shouldNotify := false
			trigger := ""

			// Date Check
			if r.DueDate.Valid && !r.DueDate.Time.IsZero() {
				if time.Now().After(r.DueDate.Time) {
					shouldNotify = true
					trigger = fmt.Sprintf("Date Due: %s", r.DueDate.Time.Format("2006-01-02"))
				}
				if time.Until(r.DueDate.Time) < 7*24*time.Hour && time.Until(r.DueDate.Time) > 0 {
					shouldNotify = true
					trigger = fmt.Sprintf("Upcoming Due Date: %s", r.DueDate.Time.Format("2006-01-02"))
				}
			}

			// Odometer Check
			if r.DueOdometer.Valid && r.DueOdometer.Int32 > 0 {
				if currentOdo >= r.DueOdometer.Int32 {
					shouldNotify = true
					trigger = fmt.Sprintf("Odometer Reached: %d km", r.DueOdometer.Int32)
				} else if r.DueOdometer.Int32-currentOdo < 500 {
					shouldNotify = true
					trigger = fmt.Sprintf("Odometer Approaching: %d km (Current: %d)", r.DueOdometer.Int32, currentOdo)
				}
			}

			if shouldNotify {
				// Dedup: skip if notified within last 24 hours
				if r.LastNotifiedAt.Valid && time.Since(r.LastNotifiedAt.Time) < 24*time.Hour {
					continue
				}

				msg := fmt.Sprintf("Vehicle: %s\nReminder: %s\nTrigger: %s", v.Name, r.Title, trigger)
				log.Printf("Sending notification: %s", msg)
				err := s.notifier.Send(fmt.Sprintf("Reminder: %s", r.Title), msg)
				if err != nil {
					log.Printf("Failed to send notification: %v", err)
				} else {
					s.queries.UpdateReminderLastNotified(ctx, r.ID)
				}
			}
		}
	}

	return nil
}
