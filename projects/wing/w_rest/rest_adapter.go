/*******************************************************************************
 * @file
 * @brief REST operations for adapter discovery, hardware, and board overrides.
 *******************************************************************************
 * # License
 * <b>Copyright 2023 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_rest

import (
	"encoding/json"
	"slt/wing/w_api"
	"slt/wing/w_http"
	"strconv"
)

// Returns a list of all adapters.
func GetAllAdapters() ([]*w_api.WingAdapter, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.AdapterGetAllURI))
	if err != nil {
		return nil, err
	}

	var adapters []*w_api.WingAdapter
	err = json.Unmarshal([]byte(responseData), &adapters)
	if err != nil {
		return nil, err
	}

	return adapters, nil
}

// Rest call for adapter hardware
func GetAdapterHardware(adapterId string) (*w_api.WingAdapterHardware, error) {
	m := make(map[string]string)
	m[w_api.AdapterHardwareInformationInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterHardwareInformationURI, m))
	if err != nil {
		return nil, err
	}

	var hardware w_api.WingAdapterHardware
	err = json.Unmarshal(responseData, &hardware)
	if err != nil {
		return nil, err
	}

	return &hardware, nil
}

func AdapterOverrideUnsetBoard(adapterId string, boardId string, version string) error {
	m := make(map[string]string)
	m[w_api.AdapterBoardOverrideUnsetInput_adapterId] = adapterId
	m[w_api.AdapterBoardOverrideUnsetInput_boardId] = boardId
	m[w_api.AdapterBoardOverrideUnsetInput_boardRevision] = version

	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.AdapterBoardOverrideUnsetURI, m))
	return err
}

func AdapterOverrideAddBoard(adapterId string, boardId string, version string) error {
	m := make(map[string]string)
	m[w_api.AdapterBoardOverrideAddInput_adapterId] = adapterId
	m[w_api.AdapterBoardOverrideAddInput_boardId] = boardId
	m[w_api.AdapterBoardOverrideAddInput_boardRevision] = version
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterBoardOverrideAddURI, m), m)
	return err

}

func AdapterOverrideRemoveBoard(adapterId string, boardId string, version string) error {
	m := make(map[string]string)
	m[w_api.AdapterBoardOverrideRemoveInput_adapterId] = adapterId
	m[w_api.AdapterBoardOverrideRemoveInput_boardId] = boardId
	m[w_api.AdapterBoardOverrideRemoveInput_boardRevision] = version
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterBoardOverrideRemoveURI, m), m)
	return err

}

func AdapterOverrideUnsetPart(adapterId string, partId string) error {
	m := make(map[string]string)
	m[w_api.AdapterPartOverrideUnsetInput_adapterId] = adapterId
	m[w_api.AdapterPartOverrideUnsetInput_partId] = partId
	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.AdapterPartOverrideUnsetURI, m))
	return err

}

func AdapterOverrideAddPart(adapterId string, partId string) error {
	m := make(map[string]string)
	m[w_api.AdapterPartOverrideUnsetInput_adapterId] = adapterId
	m[w_api.AdapterPartOverrideUnsetInput_partId] = partId
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterPartOverrideAddURI, m), m)
	return err
}

func AdapterOverrideRemovePart(adapterId string, partId string) error {
	m := make(map[string]string)
	m[w_api.AdapterPartOverrideUnsetInput_adapterId] = adapterId
	m[w_api.AdapterPartOverrideUnsetInput_partId] = partId
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterPartOverrideRemoveURI, m), m)
	return err
}

func AdapterOverrideClear(adapterId string) error {
	m := make(map[string]string)
	m[w_api.AdapterOverrideClearInput_adapterId] = adapterId
	_, err := w_http.RestDelete(CreateURLWithArguments(w_api.AdapterOverrideClearURI, m))
	return err
}

// Performs a rest call for adapter info
func GetAdapterInfo(adapterId string) (*w_api.WingAdapterDetailed, error) {
	m := make(map[string]string)
	m[w_api.AdapterInfoInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterGetInfoURI, m))
	if err != nil {
		return nil, err
	}
	var detailedInfo w_api.WingAdapterDetailed
	err = json.Unmarshal(responseData, &detailedInfo)
	if err != nil {
		return nil, err
	}
	return &detailedInfo, nil
}

func AdapterUnprepare(adapterId string) error {
	m := make(map[string]string)
	m[w_api.AdapterUnprepareInput_adapterId] = adapterId
	_, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterUnprepareURI, m), m)
	if err != nil {
		return err
	}
	return nil
}

// Performs a rest call for adapter connections
func GetAdapterConnections(adapterId string) ([]*w_api.WingAdapterConnection, error) {
	m := make(map[string]string)
	m[w_api.AdapterConnectionsInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterListConnectionsURI, m))
	if err != nil {
		return nil, err
	}
	var connections []*w_api.WingAdapterConnection
	err = json.Unmarshal([]byte(responseData), &connections)

	if err != nil {
		return nil, err
	}
	return connections, nil
}

func AdapterUpgradeInfo(adapterId string) (*w_api.WingAdapterUpgradeInfo, error) {
	m := make(map[string]string)
	m[w_api.AdapterGetUpgradeInfoInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterGetUpgradeInfoURI, m))
	if err != nil {
		return nil, err
	}

	var i w_api.WingAdapterUpgradeInfo

	err = json.Unmarshal(responseData, &i)
	if err != nil {
		return nil, err
	}

	return &i, nil
}

func AdapterUpgradeFirmware(adapterId string, file string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterUpgradeInput_firmwareFile] = file
	m[w_api.AdapterUpgradeInput_adapterId] = adapterId
	return postJob(w_api.AdapterUpgradeURI, m)
}

func AdapterPropertySet(adapterId string, propertyName string, propertyValue string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterPropertySetInput_adapterId] = adapterId
	m[w_api.AdapterPropertySetInput_propertyName] = propertyName
	m[w_api.AdapterPropertySetInput_propertyValue] = propertyValue

	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterPropertySetURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func AdapterPropertyGet(adapterId string, propertyName string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterPropertyGetInput_adapterId] = adapterId
	m[w_api.AdapterPropertyGetInput_propertyName] = propertyName
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterPropertyGetURI, m))
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func AdapterPropertyMeta(adapterId string, propertyName string) (*w_api.WingAdapterPropertyMetadata, error) {
	m := make(map[string]string)
	m[w_api.AdapterPropertyMetadataInput_adapterId] = adapterId
	m[w_api.AdapterPropertyMetadataInput_propertyName] = propertyName
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterPropertyMetadataURI, m))
	if err != nil {
		return nil, err
	}
	var metadata w_api.WingAdapterPropertyMetadata
	err = json.Unmarshal(responseData, &metadata)
	if err != nil {
		return nil, err
	}
	return &metadata, nil
}

func AdapterPropertyList(adapterId string) ([]string, error) {

	m := make(map[string]string)
	m[w_api.AdapterPropertyListInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterPropertyListURI, m))
	if err != nil {
		return nil, err
	}
	var properties []string
	err = json.Unmarshal([]byte(responseData), &properties)
	if err != nil {
		return nil, err
	}
	return properties, nil
}

func AdapterUpgradeFirmwareVersion(adapterId string, version string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterUpgradeToVersionInput_firmwareVersion] = version
	m[w_api.AdapterUpgradeToVersionInput_adapterId] = adapterId

	return postJob(w_api.AdapterUpgradeToVersionURI, m)
}

func AdapterLoadRps(adapterId string, file string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterLoadRpsInput_rpsFileId] = file
	m[w_api.AdapterLoadRpsInput_adapterId] = adapterId

	return postJob(w_api.AdapterLoadRpsURI, m)
}

func AdapterFlash(adapterId string, file string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterFlashInput_imageFile] = file
	m[w_api.AdapterFlashInput_adapterId] = adapterId

	return postJob(w_api.AdapterFlashURI, m)
}

func AdapterFullFlash(adapterId string, flashOptions *w_api.WingFlashOptions) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterFlashFullInput_adapterId] = adapterId

	jsonData, err := json.Marshal(flashOptions)
	if err != nil {
		return nil, err
	}
	m[w_api.AdapterFlashFullInput_flashOptions] = string(jsonData)

	return postJob(w_api.AdapterFlashFullURI, m)
}

func postJob(uri string, data map[string]string) (*w_api.WingJob, error) {
	responseData, err := w_http.RestPost(CreateURLWithArguments(uri, data), data)
	if err != nil {
		return nil, err
	}

	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterTagAdd(adapterId string, tags []string) error {
	m := make(map[string]string)
	m[w_api.AdapterTagsAddInput_adapterId] = adapterId

	m2 := make(map[string]any)
	m2[w_api.AdapterTagsAddInput_adapterId] = adapterId
	m2[w_api.AdapterTagsAddInput_tags] = tags

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterTagsAddURI, m), m2)
	return err
}

func AdapterTagRemove(adapterId string, tags []string) error {
	m := make(map[string]string)
	m[w_api.AdapterTagsRemoveInput_adapterId] = adapterId

	m2 := make(map[string]any)
	m2[w_api.AdapterTagsAddInput_adapterId] = adapterId
	m2[w_api.AdapterTagsAddInput_tags] = tags

	_, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterTagsRemoveURI, m), m2)
	return err
}

func AdapterTagList(adapterId string) ([]string, error) {
	m := make(map[string]string)
	m[w_api.AdapterTagsGetInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterTagsGetURI, m))
	if err != nil {
		return nil, err
	}
	var tags []string
	err = json.Unmarshal([]byte(responseData), &tags)
	if err != nil {
		return nil, err
	}
	return tags, nil
}

func AdapterRunAbility(adapterId string, ability string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterRunAbilityInput_adapterId] = adapterId
	m[w_api.AdapterRunAbilityInput_ability] = ability
	responseData, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterRunAbilityURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterMassErase(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterMassEraseInput_adapterId] = adapterId
	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterMassEraseURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterReset(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterResetInput_adapterId] = adapterId
	responseData, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterResetURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterTargetReset(adapterId string, delayMs int) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterTargetResetInput_adapterId] = adapterId
	m[w_api.AdapterTargetResetInput_delayMs] = strconv.Itoa(delayMs)
	responseData, err := w_http.RestPost(CreateURLWithArguments(w_api.AdapterTargetResetURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdaptersTimeSync(adapterIds []string) (*w_api.WingJob, error) {
	m := make(map[string][]string)
	m[w_api.AdapterTimeSyncInput_adapterIds] = adapterIds
	json_data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	responseData, err := w_http.RestPostWithJson(CreateSimpleURL(w_api.AdapterTimeSyncURI), json_data)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

// Returns the list of all cached adapter ids.
func GetAllCachedAdapterIds() ([]string, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.AdapterGetAllCachedIdsURI))
	if err != nil {
		return nil, err
	}

	var adapterIds []string
	err = json.Unmarshal([]byte(responseData), &adapterIds)
	if err != nil {
		return nil, err
	}

	return adapterIds, nil
}

func GetCachedAdapter(id string) (*w_api.WingAdapterCached, error) {
	m := make(map[string]string)
	m[w_api.AdapterCachedInfoInput_adapterId] = id
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterCachedInfoURI, m))
	if err != nil {
		return nil, err
	}

	var adapter w_api.WingAdapterCached
	err = json.Unmarshal([]byte(responseData), &adapter)
	if err != nil {
		return nil, err
	}

	return &adapter, nil
}

func AdapterCiCreate(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterCaptureInterfaceCreateInput_adapterId] = adapterId
	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterCaptureInterfaceCreateURI, m), m)
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterCiFind(adapterId string) (*w_api.WingCaptureInterface, error) {
	m := make(map[string]string)
	m[w_api.AdapterCaptureInterfaceFindInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterCaptureInterfaceFindURI, m))
	if err != nil {
		return nil, err
	}
	var ci w_api.WingCaptureInterface
	err = json.Unmarshal(responseData, &ci)
	if err != nil {
		return nil, err
	}
	return &ci, nil
}

func AdapterCiDelete(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterCaptureInterfaceDeleteInput_adapterId] = adapterId
	responseData, err := w_http.RestDelete(CreateURLWithArguments(w_api.AdapterCaptureInterfaceDeleteURI, m))
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func AdapterCtuneGet(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterCtuneGetInput_adapterId] = adapterId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterCtuneGetURI, m))
	if err != nil {
		return nil, err
	}

	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func AdapterCtuneSet(adapterId string, ctune int) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterCtuneSetInput_adapterId] = adapterId
	m[w_api.AdapterCtuneSetInput_ctune] = strconv.Itoa(ctune)
	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterCtuneSetURI, m), m)
	if err != nil {
		return nil, err
	}

	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func AdapterCtuneAutoset(adapterId string) (*w_api.WingJob, error) {
	m := make(map[string]string)
	m[w_api.AdapterCtuneGetInput_adapterId] = adapterId
	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterCtuneAutosetURI, m), m)
	if err != nil {
		return nil, err
	}

	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func AdapterPortInfo(adapterId string, connectionId string) (*w_api.WingAdapterPortInfo, error) {
	m := make(map[string]string)
	m[w_api.AdapterPortInfoInput_adapterId] = adapterId
	m[w_api.AdapterPortInfoInput_connectionId] = connectionId
	responseData, err := w_http.RestGet(CreateURLWithArguments(w_api.AdapterPortInfoURI, m))
	if err != nil {
		return nil, err
	}

	var info w_api.WingAdapterPortInfo
	err = json.Unmarshal(responseData, &info)
	if err != nil {
		return nil, err
	}

	return &info, nil
}

func AdapterPortFramerSet(adapterId string, connectionId string, outgoingFramer string, incomingFramer string) (*w_api.WingAdapterPortInfo, error) {
	m := make(map[string]string)
	m[w_api.AdapterPortFramerSetInput_adapterId] = adapterId
	m[w_api.AdapterPortFramerSetInput_connectionId] = connectionId
	m[w_api.AdapterPortFramerSetInput_outgoingFramer] = outgoingFramer
	m[w_api.AdapterPortFramerSetInput_incomingFramer] = incomingFramer
	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterPortFramerSetURI, m), m)
	if err != nil {
		return nil, err
	}

	var info w_api.WingAdapterPortInfo
	err = json.Unmarshal(responseData, &info)
	if err != nil {
		return nil, err
	}

	return &info, nil
}

func AdaptersClearAll() error {
	_, err := w_http.RestDelete(CreateSimpleURL(w_api.AdapterClearAllURI))
	if err != nil {
		return err
	}
	return nil
}

func AdaptersScanAgain() error {
	m := make(map[string]string)
	_, err := w_http.RestPost(CreateSimpleURL(w_api.AdapterScanAgainURI), m)
	if err != nil {
		return err
	}
	return nil
}

func AdaptersClearAndScan() error {
	m := make(map[string]string)
	_, err := w_http.RestPost(CreateSimpleURL(w_api.AdapterClearAndScanURI), m)
	if err != nil {
		return err
	}
	return nil
}

func AdapterSetCaptureConfiguration(adapterId string, config *w_api.WingAdapterCaptureConfiguration) (*w_api.WingJob, error) {
	jsonData, err := json.Marshal(*config)
	if err != nil {
		return nil, err
	}

	m := make(map[string]string)
	m[w_api.AdapterCaptureConfigurationSetInput_adapterId] = adapterId
	m[w_api.AdapterCaptureConfigurationSetInput_jsonValue] = string(jsonData)

	responseData, err := w_http.RestPut(CreateURLWithArguments(w_api.AdapterCaptureConfigurationSetURI, m), m)
	if err != nil {
		return nil, err
	}

	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil

}

func AdapterListFwVersions() (*w_api.WingJob, error) {
	responseData, err := w_http.RestGet(CreateSimpleURL(w_api.FirmwarePackageListURI))
	if err != nil {
		return nil, err
	}
	var j w_api.WingJob
	err = json.Unmarshal(responseData, &j)
	if err != nil {
		return nil, err
	}
	return &j, nil
}
