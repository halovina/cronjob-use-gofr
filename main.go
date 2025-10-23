package main

import (
	"fmt"
	"time"

	"gofr.dev/pkg/gofr"
)

func main() {
	app := gofr.New()

	// Define a cron job to run every minute
	app.AddCronJob("* * * * *", "my-daily-report", func(ctx *gofr.Context) {
		ctx.Logger.Infof("Running daily report generation at %v", time.Now())
		// Add your logic here to generate the daily report, e.g.,
		// - Fetch data from a database
		// - Perform calculations
		// - Send an email with the report
	})

	// Define another cron job to run every 10 seconds (for demonstration)
	app.AddCronJob("*/10 * * * * *", "heartbeat-check", func(ctx *gofr.Context) {
		ctx.Logger.Infof("Heartbeat check at %v", time.Now())
		// Add your logic here for a quick health check or status update
	})

	// Schedule a task to run every 5 minutes
	app.AddCronJob("*/5 * * * *", "database-backup", func(ctx *gofr.Context) {
		ctx.Logger.Info("Starting database backup...")

		// Call the function containing your custom logic
		if err := backupDatabase(); err != nil {
			ctx.Logger.Errorf("Database backup failed: %v", err)
		} else {
			ctx.Logger.Info("Database backup completed successfully.")
		}
	})

	app.Run() // Start the GoFr application and its cron scheduler
}

// backupDatabase contains the custom logic for your scheduled task.
func backupDatabase() error {
	// Add your database backup logic here.
	// For demonstration, we simulate a backup process.
	fmt.Println("Performing database backup at", time.Now())
	// time.Sleep(1 * time.Second) // Simulate a long-running task
	return nil
}
