package scheduler

import (
	"log"
	"sync"

	"github.com/robfig/cron/v3"
	"github.com/yuwangi/daemon-manager/internal/manager"
	"github.com/yuwangi/daemon-manager/internal/models"
	"gorm.io/gorm"
)

type Scheduler struct {
	cron         *cron.Cron
	pm           *manager.ProcessManager
	db           *gorm.DB
	startEntries map[uint]cron.EntryID
	stopEntries  map[uint]cron.EntryID
	mu           sync.Mutex
}

func NewScheduler(db *gorm.DB, pm *manager.ProcessManager) *Scheduler {
	parser := cron.NewParser(
		cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor,
	)
	return &Scheduler{
		cron:         cron.New(cron.WithParser(parser)),
		pm:           pm,
		db:           db,
		startEntries: make(map[uint]cron.EntryID),
		stopEntries:  make(map[uint]cron.EntryID),
	}
}

func (s *Scheduler) Start() {
	s.cron.Start()
}

func (s *Scheduler) ReloadAll() {
	var configs []models.ProcessConfig
	s.db.Find(&configs)

	for _, config := range configs {
		s.UpdateSchedule(&config)
	}
}

func (s *Scheduler) UpdateSchedule(config *models.ProcessConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove existing schedules
	if id, ok := s.startEntries[config.ID]; ok {
		s.cron.Remove(id)
		delete(s.startEntries, config.ID)
	}
	if id, ok := s.stopEntries[config.ID]; ok {
		s.cron.Remove(id)
		delete(s.stopEntries, config.ID)
	}

	// Add new schedules if cron expr provided
	if config.StartCron != "" {
		id, err := s.cron.AddFunc(config.StartCron, func() {
			log.Printf("Cron: Starting process %d (%s)", config.ID, config.Name)
			err := s.pm.StartProcess(config)
			if err != nil {
				log.Printf("Cron Start error: %v", err)
			} else {
				// Update DB status
				s.db.Model(config).Updates(map[string]interface{}{"status": "running", "last_run": gorm.Expr("NOW()")})
			}
		})
		if err == nil {
			s.startEntries[config.ID] = id
		} else {
			log.Printf("Invalid start cron for %d: %v", config.ID, err)
		}
	}

	if config.StopCron != "" {
		id, err := s.cron.AddFunc(config.StopCron, func() {
			log.Printf("Cron: Stopping process %d (%s)", config.ID, config.Name)
			err := s.pm.StopProcess(config.ID)
			if err != nil {
				log.Printf("Cron Stop error: %v", err)
			} else {
				// Update DB status
				s.db.Model(config).Update("status", "stopped")
			}
		})
		if err == nil {
			s.stopEntries[config.ID] = id
		} else {
			log.Printf("Invalid stop cron for %d: %v", config.ID, err)
		}
	}
}

func (s *Scheduler) RemoveSchedule(id uint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entryID, ok := s.startEntries[id]; ok {
		s.cron.Remove(entryID)
		delete(s.startEntries, id)
	}
	if entryID, ok := s.stopEntries[id]; ok {
		s.cron.Remove(entryID)
		delete(s.stopEntries, id)
	}
}
