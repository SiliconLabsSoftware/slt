/*******************************************************************************
 * @file
 * @brief The shared SLT utility interface and adapters for platform services.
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

//Package util implementation
package util

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"sync"

	"gopkg.in/ini.v1"

	"slt/slt_core/metadata"
	"slt/slt_libs/installations"
	"slt/wing/w_api"
	"slt/wing/w_go"
	"slt/wing/w_pkg"
)

const httpProxyEnvVar = "HTTPS_PROXY"

// UtilAPI interface - various utility functions for the system
type UtilAPI interface {
	GetConfigVal(param string) (string, error)
	GlobalSltDir() string
	ResolveActiveSltDir() (string, error)
	SltDir() string
	CleanupDir(dir string) error
	ResetConfig()
	DeleteConfig() error
	ZipDir(dir string, name string) (string, error)
	GetDistro() (*metadata.Distro, error)
	ReadLocals() ([]metadata.LocalPackage, error)
	SaveLocals(pkgs []metadata.LocalPackage) error
	LoadSettings(fileName string) (map[string]string, error)
	UpdateSettings(settings map[string]string) error
	GetSettings() map[string]string
	ConvertToFromUnc(useUncOutput bool, path string) string
	FileMutexLock(lockPath string) (func(), error)
	FileMutexUnlock(unlockFunc func(), lockFilename string)
	ValidateRefs(refs []string) error
	ValidateVersionAgainstSltSpec(version string) error
	UpdateDependenciesWithLocalPkgs([]metadata.Dependency, []metadata.LocalPackage)
	NormalizeAbsolutePath(path string) (string, error)
	NormalizeLockRecipePath(recipePath string) (string, error)
	DeriveLockFilePath(recipePath string) string
	NormalizeLockCreatePaths(recipePath, outputPath string) (string, string, error)
	NormalizeLockUpdatePaths(recipePath, lockfilePath string) (string, string, error)
	FileExists(path string) bool
}

// Util UtilAPI interface implementation
type Util struct {
	wing   WingGoAPI
	system SystemAPI

	// activeCatalog is the long-lived, catalog-validated active-installation
	// service. Its raw settings state is shared by settings.InstallationsCache;
	// Util deliberately does not maintain a second path cache.
	activeCatalogMu  sync.Mutex
	activeCatalog    *installations.ActiveCatalogService
	activeCatalogDir string
}

// NewUtilAPI constructor
func NewUtilAPI() UtilAPI {
	return &Util{
		wing:   NewWingGoAPI(),
		system: NewSystemAPI(),
	}
}

// NewUtilAPIExt constructor
func NewUtilAPIExt(w WingGoAPI, s SystemAPI) UtilAPI {
	return &Util{
		wing:   w,
		system: s,
	}
}

// WingGoAPI interface
type WingGoAPI interface {
	//util api
	EnsureDirectory(path string) error
	SilabsDirectory() string
	PathExists(path string) bool
	DownloadFileFromURL(urlAsString string, destinationPath string, signature string) error
	Unzip(src string, dest string) error
	GetFolderFromZip(src string) (string, error)

	//install api
	SetDownloadCacheDirectory(path string)
	SetRootDistroUrl(url string)
	ReadLocalInfo() (*w_api.WingLocalInfo, error)
	ReadRemoteInfo() ([](*w_api.WingSite), *url.URL, error)
	InstallPackage(pkgId string, version string, forceClean bool, requiredTags []string, siteArray []*w_api.WingSite,
		localInfo *w_api.WingLocalInfo, installPkg *w_api.WingPackage) (*w_api.WingLocalPackage, error)
	// uninstall a given package id/version, optionally removing dependencies and forcing uninstall even if other packages
	// depend on the given package. Takes a basic site array, local information, and direct linkage to the package data being
	// uninstalled.
	UninstallPackage(pkgId string, version string, includeDeps bool, force bool) (*w_api.WingLocalPackage, error)
	SearchClosestPackage(id string, version string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingPackage, error)
	SearchClosestCompositePackage(id string, version string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingGroup, error)
	SetCancel(cancel bool)
}

type WingGo struct{}

// NewWingGoAPI creates and returns a new WingGoAPI implementation for package management operations.
func NewWingGoAPI() WingGoAPI {
	return &WingGo{}
}

// EnsureDirectory creates the directory at the specified path if it does not exist.
func (i *WingGo) EnsureDirectory(path string) error {
	return w_go.EnsureDirectory(path)
}

// SilabsDirectory returns the root directory used by Silicon Labs tools for storing data.
func (i *WingGo) SilabsDirectory() string {
	return w_api.SilabsDirectory()
}

// PathExists checks whether the given filesystem path exists and is accessible.
func (i *WingGo) PathExists(path string) bool {
	return w_go.PathExists(path)
}

// DownloadFileFromURL downloads a file from the specified URL to the destination path, verifying its signature if provided.
func (i *WingGo) DownloadFileFromURL(urlAsString string, destinationPath string, signature string) error {
	options := w_go.DefaultSecurityOptions()
	options.SetShowPercentage(false)
	if err := options.SetProxyFromEnvVar(httpProxyEnvVar); err != nil {
		return fmt.Errorf("error SetProxyFromEnvVar %s, %v", httpProxyEnvVar, err)
	}
	return w_go.DownloadFileFromUrl(urlAsString, destinationPath, options, signature)
}

// Unzip extracts the contents of the zip file at src to the destination directory dest.
func (i *WingGo) Unzip(src string, dest string) error {
	err := w_go.Unzip(src, dest)
	return err
}

// GetFolderFromZip returns the name of the top-level folder inside the given zip archive.
func (i *WingGo) GetFolderFromZip(src string) (string, error) {
	return w_go.GetFolderFromZip(src)
}

// ReadLocalInfo loads and returns information about locally installed packages from the system.
func (i *WingGo) ReadLocalInfo() (*w_api.WingLocalInfo, error) {
	return w_pkg.ReadLocalInfo()
}

// ReadRemoteInfo retrieves information about available remote packages and their metadata from configured sources.
func (i *WingGo) ReadRemoteInfo() ([](*w_api.WingSite), *url.URL, error) {
	return w_pkg.ReadRemoteInfo()
}

// InstallPackage func
// InstallPackage installs the specified package with the given parameters, handling tags, site data, and local info.
func (i *WingGo) InstallPackage(pkgId string, version string, forceClean bool, requiredTags []string,
	siteArray []*w_api.WingSite, localInfo *w_api.WingLocalInfo, installPkg *w_api.WingPackage) (*w_api.WingLocalPackage, error) {
	options := w_go.DefaultSecurityOptions()
	options.SetShowPercentage(true)
	if err := options.SetProxyFromEnvVar(httpProxyEnvVar); err != nil {
		return nil, fmt.Errorf("error SetProxyFromEnvVar %s, %v", httpProxyEnvVar, err)
	}

	return w_pkg.InstallPackage(pkgId, version, forceClean, requiredTags, options, siteArray, localInfo, installPkg)
}

// UninstallPackage removes the specified package and optionally its dependencies from the system.
func (i *WingGo) UninstallPackage(pkgId string, version string, includeDeps bool, force bool) (*w_api.WingLocalPackage, error) {
	return w_pkg.UninstallPackage(pkgId, version, includeDeps, force)
}

// SearchClosestPackage finds the closest matching package by id and version from the provided site array.
func (i *WingGo) SearchClosestPackage(id string, version string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingPackage, error) {
	return w_pkg.SearchClosestPackage(id, version, nil, siteArray, searchClosest)
}

// SearchClosestCompositePackage finds the closest matching package group by id and version from the provided site array.
func (i *WingGo) SearchClosestCompositePackage(id string, version string, siteArray []*w_api.WingSite, searchClosest bool) (*w_api.WingGroup, error) {
	return w_pkg.SearchClosestCompositePackage(id, version, siteArray, searchClosest)
}

// SetRootDistroUrl sets the root URL for the distribution repository used by the package manager.
func (i *WingGo) SetRootDistroUrl(url string) {
	w_pkg.SetRootDistroUrl(url)
}

// SetDownloadCacheDirectory sets the directory used for caching downloaded files.
func (i *WingGo) SetDownloadCacheDirectory(path string) {
	w_api.SetDownloadCacheDirectory(path)
	w_pkg.SetDownloadCacheDirectory(path)
}

// SetCancel sets the cancellation token for ongoing operations, allowing them to be interrupted.
func (i *WingGo) SetCancel(cancel bool) {
	w_go.SetCancelToken(cancel)
}

// SystemAPI provides system and filesystem level functions so that they can be mocked as needed.
// Client code should not implement their own versions of this rather heavy interface outside of mocking
// (which can autogenerate the impl code). Instead, use NewSystemAPI() to get a reference if one is not already available from a context.
type SystemAPI interface {
	OSCreate(name string) (*os.File, error)
	OSIsNotExist(f string) bool
	IniLoad(path string) (*ini.File, error)
	OSReadFile(name string) ([]byte, error)
	OSReadDir(name string) ([]os.DirEntry, error)
	OSRemove(name string) error
	OSRemoveAll(name string) error
	IOReadAll(io.ReadCloser) ([]byte, error)
	FileWriteString(f *os.File, s string) (n int, err error)
	OSMkdirAll(path string, perm fs.FileMode) error
	FileWrite(f *os.File, b []byte) (n int, err error)
	OSOpen(name string) (*os.File, error)
	ZipWriterCreate(zip *zip.Writer, s string) (io.Writer, error)
	OSRename(oldpath, newpath string) error
	VerifyUrl(url string) error
	OSCwd() (string, error)
}

// System struct represents the implementation of SystemAPI for system-level operations.
type System struct{}

// NewSystemAPI creates and returns a new SystemAPI implementation for system-level operations.
func NewSystemAPI() SystemAPI {
	return &System{}
}

// OSIsNotExist returns true if the specified file or directory does not exist on the filesystem.
func (i *System) OSIsNotExist(f string) bool {
	_, err := os.Stat(f)
	return os.IsNotExist(err)
}

// OSCreate creates a new file with the given name and returns a file handle for writing.
func (i *System) OSCreate(name string) (*os.File, error) {
	return os.Create(name)
}

// OSCwd returns the current working directory of the running process.
func (i *System) OSCwd() (string, error) {
	return os.Getwd()
}

// IniLoad loads and parses an INI configuration file from the specified path, returning the parsed data.
// Loads a .ini based configuration file
func (i *System) IniLoad(path string) (*ini.File, error) {
	return ini.Load(path)
}

// OSReadFile reads the contents of the specified file and returns them as a byte slice.
func (i *System) OSReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

// OSReadDir reads the directory entries at name in filename order.
func (i *System) OSReadDir(name string) ([]os.DirEntry, error) {
	return os.ReadDir(name)
}

// OSRemove deletes the specified file or directory from the filesystem.
func (i *System) OSRemove(name string) error {
	return os.Remove(name)
}

// OSRemoveAll removes the specified directory and all its contents.
func (i *System) OSRemoveAll(name string) error {
	return os.RemoveAll(name)
}

// IOReadAll reads all data from the provided io.ReadCloser and returns it as a byte slice.
func (i *System) IOReadAll(r io.ReadCloser) ([]byte, error) {
	return io.ReadAll(r)
}

// FileWriteString writes the given string to the provided file handle and returns the number of bytes written.
func (i *System) FileWriteString(f *os.File, s string) (n int, err error) {
	return f.WriteString(s)
}

// OSMkdirAll creates a directory and all necessary parent directories with the specified permissions.
func (i *System) OSMkdirAll(path string, perm fs.FileMode) error {
	return os.MkdirAll(path, perm)
}

// FileWrite writes the given byte slice to the provided file handle and returns the number of bytes written.
func (i *System) FileWrite(f *os.File, b []byte) (n int, err error) {
	return f.Write(b)
}

// OSOpen opens the specified file for reading and returns a file handle.
func (i *System) OSOpen(name string) (*os.File, error) {
	return os.Open(name)
}

// ZipWriterCreate creates a new entry in the provided zip archive with the specified name.
func (i *System) ZipWriterCreate(zip *zip.Writer, s string) (io.Writer, error) {
	return zip.Create(s)
}

// OSRename renames (moves) a file from oldpath to newpath.
func (i *System) OSRename(oldpath, newpath string) error {
	return os.Rename(oldpath, newpath)
}

// VerifyUrl checks if the provided URL is reachable via HTTP HEAD request.
// Returns nil if the URL is "*", otherwise returns any error encountered.
func (i *System) VerifyUrl(url string) error {
	if url == "*" {
		return nil
	}
	_, err := http.Head(url)
	return err
}
