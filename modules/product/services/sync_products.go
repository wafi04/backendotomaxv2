package services

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/wafi04/backendotomaxv2/modules/product/repositories"
)

type SyncProductsService struct {
	ctx           context.Context
	digi          *repositories.SyncProducts
	cancel        context.CancelFunc
	mu            sync.RWMutex
	lastSyncTimes map[string]time.Time
}

type SyncResult struct {
	Provider string
	Success  bool
	Duration time.Duration
	Error    error
	Count    int
}

func NewSyncProductsService(
	digi *repositories.SyncProducts,
) *SyncProductsService {
	ctx, cancel := context.WithCancel(context.Background())
	return &SyncProductsService{
		digi:          digi,
		ctx:           ctx,
		cancel:        cancel,
		lastSyncTimes: make(map[string]time.Time),
	}
}

// Sync individual providers
func (s *SyncProductsService) SyncDigiFlazz(ctx context.Context) error {
	return s.digi.SyncProductsWithBatch(ctx, 1, 100)
}

// func (s *SyncProductsService) SyncOtomax(ctx context.Context) error {
// 	return s.digi.SyncProductsOtomaxWithBatch(ctx, 1, 100)
// }

// func (s *SyncProductsService) SyncResellerPricing(ctx context.Context) error {
// 	return s.resellerPricing.SyncProductsWithBatch(ctx, 200)
// }

// Sync all providers concurrently
func (s *SyncProductsService) SyncAll(ctx context.Context) []SyncResult {
	log.Println("Starting sync for all providers...")

	results := make([]SyncResult, 0, 3)
	resultsChan := make(chan SyncResult, 3)

	var wg sync.WaitGroup

	// DigiFlazz sync
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.syncProvider("DigiFlazz", func(ctx context.Context) error {
			return s.SyncDigiFlazz(ctx)
		}, ctx, resultsChan)
	}()

	// Wait for all goroutines to complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results
	for result := range resultsChan {
		results = append(results, result)
	}

	s.logSyncResults(results)
	return results
}

// Sync providers sequentially (safer but slower)
func (s *SyncProductsService) SyncAllSequential(ctx context.Context) []SyncResult {
	log.Println("Starting sequential sync for all providers...")

	results := make([]SyncResult, 0, 3)

	// DigiFlazz
	result := s.syncProviderSingle("DigiFlazz", func(ctx context.Context) error {
		return s.SyncDigiFlazz(ctx)
	}, ctx)
	results = append(results, result)

	s.logSyncResults(results)
	return results
}

func (s *SyncProductsService) syncProvider(
	providerName string,
	syncFunc func(context.Context) error,
	ctx context.Context,
	resultsChan chan<- SyncResult,
) {
	start := time.Now()
	log.Printf("Starting %s sync...", providerName)

	err := syncFunc(ctx)
	duration := time.Since(start)

	result := SyncResult{
		Provider: providerName,
		Success:  err == nil,
		Duration: duration,
		Error:    err,
	}

	// Update last sync time
	s.mu.Lock()
	if err == nil {
		s.lastSyncTimes[providerName] = time.Now()
	}
	s.mu.Unlock()

	if err != nil {
		log.Printf("%s sync failed after %v: %v", providerName, duration, err)
	} else {
		log.Printf("%s sync completed successfully in %v", providerName, duration)
	}

	resultsChan <- result
}

func (s *SyncProductsService) syncProviderSingle(
	providerName string,
	syncFunc func(context.Context) error,
	ctx context.Context,
) SyncResult {
	start := time.Now()
	log.Printf("Starting %s sync...", providerName)

	err := syncFunc(ctx)
	duration := time.Since(start)

	result := SyncResult{
		Provider: providerName,
		Success:  err == nil,
		Duration: duration,
		Error:    err,
	}

	// Update last sync time
	s.mu.Lock()
	if err == nil {
		s.lastSyncTimes[providerName] = time.Now()
	}
	s.mu.Unlock()

	if err != nil {
		log.Printf("%s sync failed after %v: %v", providerName, duration, err)
	} else {
		log.Printf("%s sync completed successfully in %v", providerName, duration)
	}

	return result
}

func (s *SyncProductsService) logSyncResults(results []SyncResult) {
	successCount := 0
	totalDuration := time.Duration(0)

	for _, result := range results {
		totalDuration += result.Duration
		if result.Success {
			successCount++
		}
	}

	log.Printf("Sync Summary: %d/%d providers successful, total duration: %v",
		successCount, len(results), totalDuration)
}

// Background sync with configurable strategy
type SyncStrategy string

const (
	SyncStrategyConcurrent SyncStrategy = "concurrent"
	SyncStrategySequential SyncStrategy = "sequential"
	SyncStrategyStaggered  SyncStrategy = "staggered"
)

func (s *SyncProductsService) StartBackgroundSync(interval time.Duration, strategy SyncStrategy) {
	log.Printf("Starting background sync every %v with strategy: %s", interval, strategy)

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()

		// Initial delay
		time.Sleep(30 * time.Second)
		s.runSyncWithStrategy(strategy)

		for {
			select {
			case <-ticker.C:
				s.runSyncWithStrategy(strategy)
			case <-s.ctx.Done():
				log.Println("Background sync stopped")
				return
			}
		}
	}()
}

func (s *SyncProductsService) runSyncWithStrategy(strategy SyncStrategy) {
	log.Printf("Starting background product sync with strategy: %s", strategy)
	start := time.Now()

	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Minute) // Increased timeout for multiple providers
	defer cancel()

	var results []SyncResult

	switch strategy {
	case SyncStrategyConcurrent:
		results = s.SyncAll(ctx)
	case SyncStrategySequential:
		results = s.SyncAllSequential(ctx)
	case SyncStrategyStaggered:
		results = s.syncAllStaggered(ctx)
	default:
		results = s.SyncAll(ctx)
	}

	duration := time.Since(start)

	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		}
	}

	if successCount == len(results) {
		log.Printf("All background syncs completed successfully in %v", duration)
	} else {
		log.Printf("Background sync completed with %d/%d successes in %v", successCount, len(results), duration)
	}
}

// Staggered sync - start each provider with delay
func (s *SyncProductsService) syncAllStaggered(ctx context.Context) []SyncResult {
	log.Println("Starting staggered sync for all providers...")

	results := make([]SyncResult, 0, 3)
	resultsChan := make(chan SyncResult, 3)

	var wg sync.WaitGroup

	providers := []struct {
		name     string
		syncFunc func(context.Context) error
		delay    time.Duration
	}{
		{"DigiFlazz", s.SyncDigiFlazz, 0},
	}

	for _, provider := range providers {
		wg.Add(1)
		go func(name string, syncFunc func(context.Context) error, delay time.Duration) {
			defer wg.Done()

			if delay > 0 {
				time.Sleep(delay)
			}

			s.syncProvider(name, syncFunc, ctx, resultsChan)
		}(provider.name, provider.syncFunc, provider.delay)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for result := range resultsChan {
		results = append(results, result)
	}

	s.logSyncResults(results)
	return results
}

func (s *SyncProductsService) StopBackgroundSync() {
	log.Println("Stopping background sync...")
	s.cancel()
}

// Get last sync times for monitoring
func (s *SyncProductsService) GetLastSyncTimes() map[string]time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string]time.Time)
	for k, v := range s.lastSyncTimes {
		result[k] = v
	}
	return result
}
