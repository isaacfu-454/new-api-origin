package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/relay/audit"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/bytedance/gopkg/util/gopool"
)

var (
	auditArchiveTaskOnce    sync.Once
	auditArchiveTaskRunning atomic.Bool
)

func StartAuditArchiveTask() {
	auditArchiveTaskOnce.Do(func() {
		cfg := operation_setting.GetAuditSetting()
		if !cfg.Enabled {
			return
		}
		interval := time.Duration(cfg.ArchiveTickMinutes) * time.Minute
		if interval <= 0 {
			interval = 10 * time.Minute
		}
		gopool.Go(func() {
			ctx := context.Background()
			logger.LogInfo(ctx, fmt.Sprintf("audit archive task started: tick=%s", interval))
			ticker := time.NewTicker(interval)
			defer ticker.Stop()

			runAuditArchiveTaskOnce()
			for range ticker.C {
				runAuditArchiveTaskOnce()
			}
		})
	})
}

func runAuditArchiveTaskOnce() {
	if !auditArchiveTaskRunning.CompareAndSwap(false, true) {
		return
	}
	defer auditArchiveTaskRunning.Store(false)

	if err := audit.MaintainArchive(context.Background(), audit.AuditBaseDir(), time.Now(), nil); err != nil {
		logger.LogWarn(context.Background(), fmt.Sprintf("audit archive task failed: %v", err))
	}
}
