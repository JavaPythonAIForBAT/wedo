package scheduler

import (
	"context"
	"wedo/internal/billing"
	"wedo/internal/notification"
	"wedo/internal/service"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron     *cron.Cron
	services map[string]service.JobService
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		cron:     cron.New(cron.WithSeconds()),
		services: make(map[string]service.JobService),
	}
}

func (s *Scheduler) AddJob(jobID, cronExpr string, jobService service.JobService) (cron.EntryID, error) {
	s.services[jobID] = jobService
	return s.cron.AddFunc(cronExpr, func() {
		jobService.Execute(context.Background())
	})
}

func (s *Scheduler) UpdateJob(jobID, cronExpr string) error {
	// 动态更新任务配置
	return nil
}

func (s *Scheduler) Start() {
	s.cron.Start()
}

func setupScheduler(billingService billing.BillingService, notificationService notification.NotificationService) *Scheduler {
	scheduler := NewScheduler()

	// 创建每日计费任务
	billingJob := NewBillingJob(billingService, notificationService)

	// 每天凌晨2点执行计费
	scheduler.AddJob("daily_billing", "0 0 2 * * *", billingJob)

	return scheduler
}
