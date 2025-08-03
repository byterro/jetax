package crawler

import (
	"fmt"
	"log/slog"
	"sync"
)

// CrawlerInfo holds metadata about a crawler
type CrawlerInfo struct {
	Name        string         // Name of the crawler (e.g., "javbus", "javdb")
	Description string         // Description of what this crawler does
	Factory     func() Crawler // Factory function to create new instances
}

// CrawlerRegistry manages all registered crawlers
type CrawlerRegistry struct {
	mu       sync.RWMutex
	crawlers map[string]*CrawlerInfo
	logger   *slog.Logger
}

// Global registry instance
var globalRegistry = &CrawlerRegistry{
	crawlers: make(map[string]*CrawlerInfo),
	logger:   slog.Default(),
}

// SetLogger sets the logger for the registry
func (r *CrawlerRegistry) SetLogger(logger *slog.Logger) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logger = logger
}

// Register registers a new crawler with the global registry
func Register(info *CrawlerInfo) {
	globalRegistry.register(info)
}

// register adds a crawler to the registry
func (r *CrawlerRegistry) register(info *CrawlerInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if info.Name == "" {
		r.logger.Error("Cannot register crawler with empty name")
		return
	}

	if info.Factory == nil {
		r.logger.Error("Cannot register crawler without factory function", "name", info.Name)
		return
	}

	if _, exists := r.crawlers[info.Name]; exists {
		r.logger.Warn("Crawler already registered, overwriting", "name", info.Name)
	}
	r.crawlers[info.Name] = info
	r.logger.Debug("Registered crawler",
		"name", info.Name,
		"description", info.Description)
}

// GetCrawler returns a crawler instance by name
func GetCrawler(name string) (Crawler, error) {
	return globalRegistry.getCrawler(name)
}

// getCrawler returns a crawler instance by name
func (r *CrawlerRegistry) getCrawler(name string) (Crawler, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	info, exists := r.crawlers[name]
	if !exists {
		return nil, fmt.Errorf("crawler '%s' not found", name)
	}

	return info.Factory(), nil
}

// GetAllCrawlers returns all registered crawlers as a map
func GetAllCrawlers() map[string]Crawler {
	return globalRegistry.getAllCrawlers()
}

// getAllCrawlers returns all registered crawlers as instances
func (r *CrawlerRegistry) getAllCrawlers() map[string]Crawler {
	r.mu.RLock()
	defer r.mu.RUnlock()

	crawlers := make(map[string]Crawler, len(r.crawlers))
	for name, info := range r.crawlers {
		crawlers[name] = info.Factory()
	}

	return crawlers
}

// GetCrawlerNames returns a list of all registered crawler names
func GetCrawlerNames() []string {
	return globalRegistry.getCrawlerNames()
}

// getCrawlerNames returns a list of all registered crawler names
func (r *CrawlerRegistry) getCrawlerNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.crawlers))
	for name := range r.crawlers {
		names = append(names, name)
	}

	return names
}

// GetCrawlerInfo returns metadata about a specific crawler
func GetCrawlerInfo(name string) (*CrawlerInfo, error) {
	return globalRegistry.getCrawlerInfo(name)
}

// getCrawlerInfo returns metadata about a specific crawler
func (r *CrawlerRegistry) getCrawlerInfo(name string) (*CrawlerInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	info, exists := r.crawlers[name]
	if !exists {
		return nil, fmt.Errorf("crawler '%s' not found", name)
	}
	// Return a copy to prevent modification
	return &CrawlerInfo{
		Name:        info.Name,
		Description: info.Description,
		Factory:     info.Factory,
	}, nil
}

// ListCrawlers returns information about all registered crawlers
func ListCrawlers() []*CrawlerInfo {
	return globalRegistry.listCrawlers()
}

// listCrawlers returns information about all registered crawlers
func (r *CrawlerRegistry) listCrawlers() []*CrawlerInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	infos := make([]*CrawlerInfo, 0, len(r.crawlers))
	for _, info := range r.crawlers {
		// Return copies to prevent modification
		infos = append(infos, &CrawlerInfo{
			Name:        info.Name,
			Description: info.Description,
			Factory:     info.Factory,
		})
	}

	return infos
}

// IsRegistered checks if a crawler with the given name is registered
func IsRegistered(name string) bool {
	return globalRegistry.isRegistered(name)
}

// isRegistered checks if a crawler with the given name is registered
func (r *CrawlerRegistry) isRegistered(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.crawlers[name]
	return exists
}

// Count returns the number of registered crawlers
func Count() int {
	return globalRegistry.count()
}

// count returns the number of registered crawlers
func (r *CrawlerRegistry) count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.crawlers)
}
