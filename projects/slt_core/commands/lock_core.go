/*******************************************************************************
 * @file
 * @brief Core operation locking and lock resolution errors.
 *******************************************************************************
 * # License
 * <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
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

//Package commands implementation
package commands

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slt/slt_core/metadata"
	"slt/slt_libs/logger"
	"strings"
	"sync"
	"time"

	"github.com/gofrs/flock"
)

// shall be global, across all instances of Core
var lockMutex = sync.Mutex{}

func (context *Core) lockCore() (unlock func(), err error) {
	lockFileName := filepath.Join(context.util.GlobalSltDir(), "core.lock")
	fileLock := flock.New(lockFileName)
	messageSent := false
	for {
		if context.isCancelled.Load() {
			return nil, errors.New("cancelled")
		}
		lockMutex.Lock()
		locked, err := fileLock.TryLock()
		lockMutex.Unlock()
		if locked && err == nil {
			context.fileLock = fileLock
			context.lockFileName = lockFileName
			return func() {
				// NOTE: do NOT delete the lock file after unlocking. flock(2) on
				// POSIX binds the lock to the inode behind an open file
				// description; unlinking the path between releases lets the next
				// opener create a brand-new inode and acquire its own
				// "exclusive" lock concurrently with anyone still holding the
				// previous inode -- silently breaking mutual exclusion. Leaving
				// an empty core.lock file in GlobalSltDir() is harmless.
				if unlockErr := fileLock.Unlock(); unlockErr != nil {
					logger.LogError("lockCore: unlock failed for %s: %v", lockFileName, unlockErr)
				}
				context.fileLock = nil
				context.lockFileName = ""
			}, nil
		}
		if !messageSent && context.progressInfo != nil {
			logger.Log("lockCore: waiting for another SLT action to complete...")
			context.progressInfo.ReportProgess("another SLT action is in progress, please wait...")
			messageSent = true
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// WithCoreLock runs action while holding the global core lock.
func (context *Core) WithCoreLock(action func() error) error {
	context.resetCancel()
	defer context.lockCleanUp()

	unlockFn, err := context.lockCoreFn()
	if err != nil {
		return err
	}
	defer unlockFn()

	if action == nil {
		return nil
	}

	return action()
}

// Only GetDependencies failures from sibling-lock installs are tagged.
type lockedResolutionFailure struct {
	error
	engine string
}

func (f *lockedResolutionFailure) Unwrap() error { return f.error }

// Match the complete Conan diagnostic, not a package name in a remote error,
// traceback, or list of transitive dependencies.
var conanLockMiss = regexp.MustCompile(`^(?:(?:ERROR|Error): (?:failed to resolve dependencies in local cache\. Cause: )?)?Requirement '[^'\r\n]+' not in lockfile '(?:requires|build_requires|python_requires)'$`)

func (f *lockedResolutionFailure) lockMismatch(roots []metadata.RecipePackage, lockManifest, catalog []metadata.Package) bool {
	switch f.engine {
	case metadata.ArchiveEngine:
		for _, root := range roots {
			if f.Error() != "sltEngine: package "+root.IdVersion()+" not found" {
				continue
			}
			// The engine uses the same diagnostic for a transitive miss. If
			// the failed request is also a locked package's dependency, abstain.
			for _, pin := range lockManifest {
				for _, dep := range pin.Dependencies {
					if dep.Id == root.Id && dep.Version == root.Version {
						return false
					}
				}
			}
			if _, err := metadata.SearchManifestPackage(lockManifest, root.Id, root.Version, false); err == nil {
				return false
			}
			for _, row := range catalog {
				if row.Id == root.Id && row.InstallerType == metadata.ArchiveEngine {
					if _, err := metadata.SearchManifestPackage([]metadata.Package{row}, root.Id, root.Version, false); err == nil {
						return true
					}
				}
			}
		}
	case metadata.ConanEngine:
		_, detail, ok := strings.Cut(f.Error(), "\ndetails: ")
		if !ok {
			return false
		}
		detail = strings.TrimSuffix(strings.TrimSpace(strings.ReplaceAll(detail, "\r\n", "\n")), "\nexit status 1")
		return conanLockMiss.MatchString(detail)
	}
	return false
}

func lockOutOfSyncError(recipeFile, lockFile string) error {
	return fmt.Errorf("%s is out of sync with %s.\nRun 'slt lock update' to update the lock file.", filepath.Base(lockFile), filepath.Base(recipeFile))
}
