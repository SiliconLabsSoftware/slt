/*******************************************************************************
 * @file
 * @brief Observation and notification of active installation changes.
 *******************************************************************************
 * # License
 * <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: LicenseRef-MSLA
 *
 * The licensor of this software is Silicon Laboratories Inc. Your use of this
 * software is governed by the terms of the Silicon Labs Master Software License
 * Agreement (MSLA) available at
 * www.silabs.com/about-us/legal/master-software-license-agreement
 * By installing, copying or otherwise using this software, you agree to the
 * terms of the MSLA.
 *
 ******************************************************************************/

package installations

import (
	"fmt"
	"slices"
	"sync"

	"slt/slt_libs/logger"
	"slt/slt_libs/settings"
)

// ActiveInstallationChange is emitted after a validated catalog changes its
// active installation or ordered installation paths. Generation increases once
// for each emitted change from an ActiveCatalogService instance.
type ActiveInstallationChange struct {
	Active     string
	Generation uint64
	Paths      []string
}

// ActiveInstallationCallback receives a validated active/catalog change.
// It must return promptly and is invoked outside the service lock.
type ActiveInstallationCallback func(ActiveInstallationChange)

// ActiveCatalogService combines the shared settings-section cache with the
// catalog package's path validation and repair rules. It is the long-lived
// source for an active path and active-change events; it owns no second raw
// settings cache.
type ActiveCatalogService struct {
	// manager validates, normalizes, repairs, and persists the catalog.
	manager *installations
	// cache provides the shared, invalidating raw installations section.
	cache *settings.InstallationsCache
	// defaultPath is used when a first-run catalog must be migrated.
	defaultPath string

	// mu guards every field below that represents mutable service state.
	mu sync.Mutex
	// dir is the most recently validated active installation directory.
	dir string
	// paths is the most recently validated catalog order, retained across errors.
	paths []string
	// loaded reports whether dir currently contains a valid catalog value.
	loaded bool
	// lastErr records an invalid external catalog until a later refresh recovers.
	lastErr error
	// generation increases once for every emitted active/catalog change.
	generation uint64
	// subscribers receive future validated active/catalog change events.
	subscribers map[uint64]ActiveInstallationCallback
	// nextID allocates unique keys for subscribers.
	nextID uint64
	// closed prevents new reads or subscriptions after Close.
	closed bool

	// unsubscribeCache detaches this service from cache-change notifications.
	unsubscribeCache func()
	// closeOnce makes Close idempotent while it releases the cache subscription.
	closeOnce sync.Once
}

// NewActiveCatalogService creates a cache-backed, catalog-validated active
// installation service for one global settings directory.
func NewActiveCatalogService(globalSltDir, defaultPath string) (*ActiveCatalogService, error) {
	logger.Log("installations: creating active catalog service for settings directory: %s", globalSltDir)
	cache, err := settings.NewInstallationsCache(globalSltDir)
	if err != nil {
		return nil, err
	}
	service := &ActiveCatalogService{
		manager:     &installations{settingsDir: globalSltDir, fs: osFilesystem{}},
		cache:       cache,
		defaultPath: defaultPath,
		subscribers: make(map[uint64]ActiveInstallationCallback),
	}
	if err := service.refresh(false); err != nil {
		cache.Close()
		return nil, err
	}
	// Active-installation notification flow:
	// settings cache callback
	// -> ActiveCatalogService validates the active directory and catalog paths
	// -> ActiveInstallationChange
	// -> daemon WebSocket event
	// -> UI refreshes its catalog and package view
	unsubscribe, err := cache.SubscribeChanges(func() { _ = service.refresh(true) })
	if err != nil {
		cache.Close()
		return nil, err
	}
	service.unsubscribeCache = unsubscribe
	return service, nil
}

// Active returns the last validated active directory. A malformed external
// catalog is returned as an error rather than exposing the previous path.
func (s *ActiveCatalogService) Active() (string, error) {
	if s == nil {
		return "", fmt.Errorf("ActiveCatalogService: nil service")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", fmt.Errorf("ActiveCatalogService: closed")
	}
	if s.lastErr != nil {
		return "", s.lastErr
	}
	if !s.loaded {
		return "", fmt.Errorf("ActiveCatalogService: catalog is not loaded")
	}
	return s.dir, nil
}

// SubscribeActiveChanges registers a callback for future active-installation or
// ordered catalog-path changes. It does not emit the initial directory; callers can obtain
// that with Active. The returned unsubscribe function is idempotent.
func (s *ActiveCatalogService) SubscribeActiveChanges(callback ActiveInstallationCallback) (func(), error) {
	if s == nil {
		return nil, fmt.Errorf("ActiveCatalogService: nil service")
	}
	if callback == nil {
		return nil, fmt.Errorf("ActiveCatalogService: callback is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, fmt.Errorf("ActiveCatalogService: closed")
	}
	s.nextID++
	id := s.nextID
	s.subscribers[id] = callback

	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.subscribers, id)
			s.mu.Unlock()
		})
	}, nil
}

// Close stops receiving cache changes and releases the underlying shared
// settings cache. It is safe to call more than once.
func (s *ActiveCatalogService) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		s.subscribers = nil
		s.mu.Unlock()
		if s.unsubscribeCache != nil {
			s.unsubscribeCache()
		}
		if s.cache != nil {
			s.cache.Close()
		}
	})
}

func (s *ActiveCatalogService) refresh(emit bool) error {
	catalog, err := s.loadValidatedCatalog()
	if err != nil {
		s.mu.Lock()
		previousDir := s.dir
		if !s.closed {
			s.loaded = false
			s.lastErr = err
		}
		s.mu.Unlock()
		logger.LogError("installations: active directory refresh failed; previous directory %q is no longer usable: %v", previousDir, err)
		return err
	}
	paths := make([]string, len(catalog.Entries))
	for index, entry := range catalog.Entries {
		paths[index] = entry.Path
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	wasLoaded := s.loaded
	hadErr := s.lastErr != nil
	previousDir := s.dir
	// Compare against the last valid snapshot, including after a malformed edit.
	// Initial load establishes the baseline without emitting a change.
	activeChanged := previousDir != "" && previousDir != catalog.Active
	pathsChanged := previousDir != "" && !slices.Equal(s.paths, paths)
	changed := activeChanged || pathsChanged
	s.dir = catalog.Active
	s.paths = paths
	s.loaded = true
	s.lastErr = nil
	var change ActiveInstallationChange
	var callbacks []ActiveInstallationCallback
	if emit && changed {
		s.generation++
		change = ActiveInstallationChange{
			Active: s.dir, Generation: s.generation, Paths: slices.Clone(paths),
		}
		callbacks = make([]ActiveInstallationCallback, 0, len(s.subscribers))
		for _, callback := range s.subscribers {
			callbacks = append(callbacks, callback)
		}
	}
	s.mu.Unlock()

	if !wasLoaded {
		if hadErr {
			logger.Log("installations: active directory refresh recovered and cached: %s", catalog.Active)
		} else {
			logger.Log("installations: active directory identified and cached: %s", catalog.Active)
		}
	} else if activeChanged {
		logger.Log("installations: active directory refreshed and cached: %s -> %s", previousDir, catalog.Active)
	} else if pathsChanged {
		logger.Log("installations: catalog paths refreshed; active directory unchanged: %s", catalog.Active)
	} else if emit {
		logger.Log("installations: active directory refreshed and cached: %s (unchanged)", catalog.Active)
	}

	for _, callback := range callbacks {
		invokeActiveInstallationCallback(callback, change)
	}
	return nil
}

// loadValidatedCatalog reads the settings cache, then applies the catalog
// package's normalization, overlap validation, and repair rules before an
// active value is used or emitted.
func (s *ActiveCatalogService) loadValidatedCatalog() (Catalog, error) {
	section, err := s.cache.LoadOrMigrate(s.defaultPath)
	if err != nil {
		return Catalog{}, err
	}
	catalog := catalogFromSettings(section)
	repaired, changed, err := s.manager.repair(catalog)
	if err != nil {
		return Catalog{}, err
	}
	if changed {
		if err := s.manager.Save(repaired); err != nil {
			return Catalog{}, err
		}
	}
	return repaired, nil
}

func invokeActiveInstallationCallback(callback ActiveInstallationCallback, change ActiveInstallationChange) {
	defer func() { _ = recover() }()
	callback(change)
}
