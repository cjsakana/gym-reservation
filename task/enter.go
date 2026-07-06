package task

import (
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"grs/service"
	"grs/svc"
)

var reservationService = service.ServiceGroupApp.ReservationService

func RegisterScheduledTasks(c *cron.Cron) error {

	if _, err := c.AddFunc("0 8-23 * * *", func() {
		if err := ExpiryChecker(); err != nil {
			svc.Log.Error("Failed to check due reservation:", zap.Error(err))
		}
	}); err != nil {
		return err
	}
	return nil
}
