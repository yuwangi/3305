package manager

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yuwangi/daemon-manager/internal/models"
)

type ProcessInstance struct {
	Config    *models.ProcessConfig
	Cmd       *exec.Cmd
	Cancel    chan struct{}
	StartTime time.Time
}

type ProcessManager struct {
	mu        sync.RWMutex
	instances map[uint]*ProcessInstance
	OnExit    func(uint, error)
}

func NewProcessManager() *ProcessManager {
	return &ProcessManager{
		instances: make(map[uint]*ProcessInstance),
	}
}

func (pm *ProcessManager) StartProcess(config *models.ProcessConfig) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, ok := pm.instances[config.ID]; ok {
		return fmt.Errorf("process %d is already running", config.ID)
	}

	args := strings.Fields(config.Args)
	cmd := exec.Command(config.Command, args...)
	if config.Directory != "" {
		cmd.Dir = config.Directory
	}

	// For cross-platform support, we use SysProcAttr differently if needed
	// cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Linux/Unix

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start process: %w", err)
	}

	instance := &ProcessInstance{
		Config:    config,
		Cmd:       cmd,
		Cancel:    make(chan struct{}),
		StartTime: time.Now(),
	}
	pm.instances[config.ID] = instance

	go func() {
		err := cmd.Wait()
		pm.mu.Lock()
		delete(pm.instances, config.ID)
		pm.mu.Unlock()

		log.Printf("Process %d (%s) exited with error: %v", config.ID, config.Name, err)
		if pm.OnExit != nil {
			pm.OnExit(config.ID, err)
		}
	}()

	return nil
}

func (pm *ProcessManager) StopProcess(id uint) error {
	pm.mu.Lock()
	instance, ok := pm.instances[id]
	if !ok {
		pm.mu.Unlock()
		return fmt.Errorf("process %d not running", id)
	}
	pm.mu.Unlock()

	var err error
	if runtime.GOOS == "windows" {
		err = instance.Cmd.Process.Kill()
	} else {
		// Try graceful shutdown with SIGTERM first
		err = instance.Cmd.Process.Signal(syscall.SIGTERM)
		if err != nil {
			err = instance.Cmd.Process.Kill()
		}
	}

	if err != nil {
		return fmt.Errorf("failed to stop process: %w", err)
	}

	return nil
}

func (pm *ProcessManager) GetStatus(id uint) string {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	if _, ok := pm.instances[id]; ok {
		return "running"
	}
	return "stopped"
}
