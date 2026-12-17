/*******************************************************************************
 * @file
 * @brief Conversion between SDK metadata groups and web package models.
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

package install

import (
	"slt/slt_core/metadata"
	"slt/slt_web_server/api/presenter"
)

func presenterPkgsToSDKPackages(pkgs []presenter.Pkg) []metadata.SDKPackage {
	sdkPkgs := make([]metadata.SDKPackage, 0, len(pkgs))
	for _, pkg := range pkgs {
		sdkPkgs = append(sdkPkgs, presenterPkgToSDKPackageForGrouping(pkg))
	}
	return sdkPkgs
}

func presenterPkgToSDKPackageForGrouping(pkg presenter.Pkg) metadata.SDKPackage {
	return metadata.SDKPackage{
		Id:               pkg.Id,
		Version:          pkg.Version,
		Label:            pkg.Label,
		Description:      pkg.Description,
		Icon:             pkg.Icon,
		PackageType:      pkg.PackageType,
		SltPropertyMap:   pkg.SltPropertyMap,
		InstallerType:    pkg.InstallerType,
		Installations:    pkg.Installations,
		Path:             pkg.Path,
		SubPackage:       pkg.SubPackage,
		Hidden:           pkg.Hidden,
		UserAdded:        pkg.UserAdded,
		RestrictedType:   metadata.RestrictedType(pkg.RestrictedType),
		ContactUrl:       pkg.ContactUrl,
		RestrictedAction: pkg.RestrictedAction,
	}
}

func metadataSiSDKsToPresenter(siSDKs []metadata.SiSDK) *[]presenter.SiSDK {
	presenterSiSDKs := make([]presenter.SiSDK, 0, len(siSDKs))
	for _, siSDK := range siSDKs {
		presenterSiSDKs = append(presenterSiSDKs, presenter.SiSDK{
			Id:          siSDK.Id,
			Label:       siSDK.Label,
			Description: siSDK.Description,
			Extensions:  metadataSDKPackagesToPresenter(siSDK.Extensions),
		})
	}
	return &presenterSiSDKs
}

func metadataSDKPackagesToPresenter(pkgs []metadata.SDKPackage) []presenter.Pkg {
	presenterPkgs := make([]presenter.Pkg, 0, len(pkgs))
	for _, pkg := range pkgs {
		presenterPkgs = append(presenterPkgs, metadataSDKPackageToPresenter(pkg))
	}
	return presenterPkgs
}

func metadataSDKPackageToPresenter(pkg metadata.SDKPackage) presenter.Pkg {
	return presenter.Pkg{
		Id:               pkg.Id,
		Version:          pkg.Version,
		Label:            pkg.Label,
		Description:      pkg.Description,
		Icon:             pkg.Icon,
		PackageType:      pkg.PackageType,
		SltPropertyMap:   pkg.SltPropertyMap,
		InstallerType:    pkg.InstallerType,
		Installations:    pkg.Installations,
		Dependencies:     metadataSDKPackagesToPresenter(pkg.Dependencies),
		Path:             pkg.Path,
		SubPackage:       pkg.SubPackage,
		Hidden:           pkg.Hidden,
		UserAdded:        pkg.UserAdded,
		RestrictedType:   string(pkg.RestrictedType),
		ContactUrl:       pkg.ContactUrl,
		RestrictedAction: pkg.RestrictedAction,
	}
}
