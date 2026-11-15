package handlers

import (
	"context"
	"time"

	"github.com/shridarpatil/whatomate/internal/models"
)

// CampaignScheduler periodically checks for scheduled campaigns and triggers them
type CampaignScheduler struct {
	app      *App
	interval time.Duration
	stopCh   chan struct{}
}

// NewCampaignScheduler creates a new campaign scheduler
func NewCampaignScheduler(app *App, interval time.Duration) *CampaignScheduler {
	return &CampaignScheduler{
		app:      app,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Start begins the campaign scheduling loop
func (s *CampaignScheduler) Start(ctx context.Context) {
	s.app.Log.Info("Campaign scheduler started", "interval", s.interval)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.app.Log.Info("Campaign scheduler stopped by context")
			return
		case <-s.stopCh:
			s.app.Log.Info("Campaign scheduler stopped")
			return
		case <-ticker.C:
			s.processDueCampaigns(ctx)
		}
	}
}

// Stop stops the campaign scheduler
func (s *CampaignScheduler) Stop() {
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}
}

// processDueCampaigns finds scheduled campaigns that are ready to run
func (s *CampaignScheduler) processDueCampaigns(ctx context.Context) {
	now := time.Now()

	var dueCampaigns []models.BulkMessageCampaign
	// Only fetch campaigns that are explicitly in 'scheduled' status and whose time has arrived
	if err := s.app.DB.Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?",
		models.CampaignStatusScheduled, now).Find(&dueCampaigns).Error; err != nil {
		s.app.Log.Error("Failed to query scheduled campaigns", "error", err)
		return
	}

	for i := range dueCampaigns {
		campaign := dueCampaigns[i]
		s.app.Log.Info("Triggering scheduled campaign", "campaign_id", campaign.ID, "name", campaign.Name, "scheduled_at", campaign.ScheduledAt)

		if err := s.app.TriggerCampaignExecution(ctx, &campaign); err != nil {
			s.app.Log.Error("Failed to trigger scheduled campaign", "campaign_id", campaign.ID, "error", err)
		}
	}
}
