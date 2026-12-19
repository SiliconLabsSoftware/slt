/*******************************************************************************
 * @file
 * @brief Wing API endpoints, constants, and request and response types.
 *
 * NOTE: This file is generated upstream! Prefer not to edit manually;
 * SLT-only fields are re-applied after sync.
 *******************************************************************************
 * # License
 * <b>Copyright 2023, 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

package w_api

const (
	// Global
	Port                           = 3129
	FeatureLevel                   = 1
	ApiVersion                     = "0.105.0"
	SilabsRootDirectory            = ".silabs"
	SilabsRelativeInstallDirectory = "slt/installs/archive"
	// Deprecated: use ApiVersion.
	Version = ApiVersion

	// HTTP methods: 139
	AdapterBoardOverrideAddURI                           = "/api/adapter/:adapterId/board-override-add/:boardId/:boardRevision" // post
	AdapterBoardOverrideAddInput_adapterId               = "adapterId"
	AdapterBoardOverrideAddInput_boardId                 = "boardId"
	AdapterBoardOverrideAddInput_boardRevision           = "boardRevision"
	AdapterBoardOverrideRemoveURI                        = "/api/adapter/:adapterId/board-override-remove/:boardId/:boardRevision" // post
	AdapterBoardOverrideRemoveInput_adapterId            = "adapterId"
	AdapterBoardOverrideRemoveInput_boardId              = "boardId"
	AdapterBoardOverrideRemoveInput_boardRevision        = "boardRevision"
	AdapterBoardOverrideUnsetURI                         = "/api/adapter/:adapterId/board-override-unset/:boardId/:boardRevision" // delete
	AdapterBoardOverrideUnsetInput_adapterId             = "adapterId"
	AdapterBoardOverrideUnsetInput_boardId               = "boardId"
	AdapterBoardOverrideUnsetInput_boardRevision         = "boardRevision"
	AdapterCachedInfoURI                                 = "/api/adapter-cached/:adapterId" // get
	AdapterCachedInfoInput_adapterId                     = "adapterId"
	AdapterCaptureConfigurationSetURI                    = "/api/adapter/:adapterId/capture-configuration" // put
	AdapterCaptureConfigurationSetInput_adapterId        = "adapterId"
	AdapterCaptureConfigurationSetInput_jsonValue        = "jsonValue"
	AdapterCaptureInterfaceCreateURI                     = "/api/adapter/:adapterId/ci-create" // put
	AdapterCaptureInterfaceCreateInput_adapterId         = "adapterId"
	AdapterCaptureInterfaceDeleteURI                     = "/api/adapter/:adapterId/ci-delete" // delete
	AdapterCaptureInterfaceDeleteInput_adapterId         = "adapterId"
	AdapterCaptureInterfaceFindURI                       = "/api/adapter/:adapterId/ci-find" // get
	AdapterCaptureInterfaceFindInput_adapterId           = "adapterId"
	AdapterClearAllURI                                   = "/api/adapter/remove-all"                       // delete
	AdapterClearAndScanURI                               = "/api/adapter/clear-and-scan"                   // post
	AdapterConnectURI                                    = "/api/adapter/:adapterId/connect/:connectionId" // put
	AdapterConnectInput_adapterId                        = "adapterId"
	AdapterConnectInput_connectionId                     = "connectionId"
	AdapterCtuneAutosetURI                               = "/api/adapter/:adapterId/ctune-autoset" // put
	AdapterCtuneAutosetInput_adapterId                   = "adapterId"
	AdapterCtuneGetURI                                   = "/api/adapter/:adapterId/ctune-get" // get
	AdapterCtuneGetInput_adapterId                       = "adapterId"
	AdapterCtuneSetURI                                   = "/api/adapter/:adapterId/ctune-set" // put
	AdapterCtuneSetInput_adapterId                       = "adapterId"
	AdapterCtuneSetInput_ctune                           = "ctune"
	AdapterDeleteLockStatusURI                           = "/api/adapter/:adapterId/delete-lock-status" // delete
	AdapterDeleteLockStatusInput_adapterId               = "adapterId"
	AdapterDetectPartURI                                 = "/api/adapter/:adapterId/detect-part" // post
	AdapterDetectPartInput_adapterId                     = "adapterId"
	AdapterDetectPartInput_detectPartOptions             = "detectPartOptions"
	AdapterDisconnectURI                                 = "/api/adapter/:adapterId/disconnect/:connectionId" // put
	AdapterDisconnectInput_adapterId                     = "adapterId"
	AdapterDisconnectInput_connectionId                  = "connectionId"
	AdapterFlashURI                                      = "/api/adapter/flash/:adapterId/:imageFile" // post
	AdapterFlashInput_adapterId                          = "adapterId"
	AdapterFlashInput_imageFile                          = "imageFile"
	AdapterFlashFullURI                                  = "/api/adapter/flash-full/:adapterId" // post
	AdapterFlashFullInput_adapterId                      = "adapterId"
	AdapterFlashFullInput_flashOptions                   = "flashOptions"
	AdapterGetAllURI                                     = "/api/adapters"                    // get
	AdapterGetAllCachedIdsURI                            = "/api/adapters-cached"             // get
	AdapterGetInfoURI                                    = "/api/adapter/:adapterId/get-info" // get
	AdapterGetInfoInput_adapterId                        = "adapterId"
	AdapterGetLockStatusURI                              = "/api/adapter/:adapterId/lock-status" // get
	AdapterGetLockStatusInput_adapterId                  = "adapterId"
	AdapterGetUndiscoveredInfoURI                        = "/api/adapter/undiscovered-info/:rescan" // get
	AdapterGetUndiscoveredInfoInput_rescan               = "rescan"
	AdapterGetUpgradeInfoURI                             = "/api/adapter/:adapterId/upgrade-info" // get
	AdapterGetUpgradeInfoInput_adapterId                 = "adapterId"
	AdapterHardwareInformationURI                        = "/api/adapter/:adapterId/hardware" // get
	AdapterHardwareInformationInput_adapterId            = "adapterId"
	AdapterListConnectionsURI                            = "/api/adapter/:adapterId/list-connections" // get
	AdapterListConnectionsInput_adapterId                = "adapterId"
	AdapterLoadRpsURI                                    = "/api/adapter/load-rps/:adapterId/:rpsFileId" // post
	AdapterLoadRpsInput_adapterId                        = "adapterId"
	AdapterLoadRpsInput_rpsFileId                        = "rpsFileId"
	AdapterMassEraseURI                                  = "/api/adapter/:adapterId/mass-erase" // put
	AdapterMassEraseInput_adapterId                      = "adapterId"
	AdapterMassEraseInput_massEraseOptions               = "massEraseOptions"
	AdapterNewURI                                        = "/api/adapter/new" // post
	AdapterNewInput_host                                 = "host"
	AdapterNewInput_nickname                             = "nickname"
	AdapterOverrideClearURI                              = "/api/adapter/:adapterId/override-clear" // delete
	AdapterOverrideClearInput_adapterId                  = "adapterId"
	AdapterPartOverrideAddURI                            = "/api/adapter/:adapterId/part-override-add/:partId" // post
	AdapterPartOverrideAddInput_adapterId                = "adapterId"
	AdapterPartOverrideAddInput_partId                   = "partId"
	AdapterPartOverrideRemoveURI                         = "/api/adapter/:adapterId/part-override-remove/:partId" // post
	AdapterPartOverrideRemoveInput_adapterId             = "adapterId"
	AdapterPartOverrideRemoveInput_partId                = "partId"
	AdapterPartOverrideUnsetURI                          = "/api/adapter/:adapterId/part-override-unset/:partId" // delete
	AdapterPartOverrideUnsetInput_adapterId              = "adapterId"
	AdapterPartOverrideUnsetInput_partId                 = "partId"
	AdapterPatchMemoryURI                                = "/api/adapter/patch-memory/:adapterId" // post
	AdapterPatchMemoryInput_adapterId                    = "adapterId"
	AdapterPatchMemoryInput_patchOptions                 = "patchOptions"
	AdapterPauseCaptureURI                               = "/api/adapter/:adapterId/capture/pause" // put
	AdapterPauseCaptureInput_adapterId                   = "adapterId"
	AdapterPortFramerSetURI                              = "/api/adapter/:adapterId/port/:connectionId/framer" // put
	AdapterPortFramerSetInput_adapterId                  = "adapterId"
	AdapterPortFramerSetInput_connectionId               = "connectionId"
	AdapterPortFramerSetInput_outgoingFramer             = "outgoingFramer"
	AdapterPortFramerSetInput_incomingFramer             = "incomingFramer"
	AdapterPortInfoURI                                   = "/api/adapter/:adapterId/port/:connectionId/info" // get
	AdapterPortInfoInput_adapterId                       = "adapterId"
	AdapterPortInfoInput_connectionId                    = "connectionId"
	AdapterPropertyGetURI                                = "/api/adapter/:adapterId/property/:propertyName" // get
	AdapterPropertyGetInput_adapterId                    = "adapterId"
	AdapterPropertyGetInput_propertyName                 = "propertyName"
	AdapterPropertyListURI                               = "/api/adapter/:adapterId/properties" // get
	AdapterPropertyListInput_adapterId                   = "adapterId"
	AdapterPropertyMetadataURI                           = "/api/adapter/:adapterId/property-metadata/:propertyName" // get
	AdapterPropertyMetadataInput_adapterId               = "adapterId"
	AdapterPropertyMetadataInput_propertyName            = "propertyName"
	AdapterPropertyPresetsURI                            = "/api/adapter/:adapterId/property-presets/:propertyName" // get
	AdapterPropertyPresetsInput_adapterId                = "adapterId"
	AdapterPropertyPresetsInput_propertyName             = "propertyName"
	AdapterPropertySetURI                                = "/api/adapter/:adapterId/property/:propertyName" // put
	AdapterPropertySetInput_adapterId                    = "adapterId"
	AdapterPropertySetInput_propertyName                 = "propertyName"
	AdapterPropertySetInput_propertyValue                = "propertyValue"
	AdapterReadTargetMemoryURI                           = "/api/adapter/:adapterId/read-memory" // get
	AdapterReadTargetMemoryInput_adapterId               = "adapterId"
	AdapterReadTargetMemoryInput_region                  = "region"
	AdapterReadTargetMemoryInput_start                   = "start"
	AdapterReadTargetMemoryInput_end                     = "end"
	AdapterResetURI                                      = "/api/adapter/:adapterId/reset" // post
	AdapterResetInput_adapterId                          = "adapterId"
	AdapterRunAbilityURI                                 = "/api/adapter/run-ability/:adapterId/:ability" // post
	AdapterRunAbilityInput_adapterId                     = "adapterId"
	AdapterRunAbilityInput_ability                       = "ability"
	AdapterScanAgainURI                                  = "/api/adapter/scan-again"                     // post
	AdapterSecurityDebugLockURI                          = "/api/adapter/:adapterId/security/debug-lock" // put
	AdapterSecurityDebugLockInput_adapterId              = "adapterId"
	AdapterSecurityDebugLockInput_acknowledge            = "acknowledge"
	AdapterSecurityDisableDeviceEraseURI                 = "/api/adapter/:adapterId/security/disable-device-erase" // put
	AdapterSecurityDisableDeviceEraseInput_adapterId     = "adapterId"
	AdapterSecurityDisableDeviceEraseInput_acknowledge   = "acknowledge"
	AdapterSecurityDisableTamperURI                      = "/api/adapter/:adapterId/security/disable-tamper" // put
	AdapterSecurityDisableTamperInput_adapterId          = "adapterId"
	AdapterSecurityDisableTamperInput_signedCommand      = "signedCommand"
	AdapterSecurityUnlockURI                             = "/api/adapter/:adapterId/security/unlock" // put
	AdapterSecurityUnlockInput_adapterId                 = "adapterId"
	AdapterSecurityUnlockInput_signedCommand             = "signedCommand"
	AdapterSecurityWriteConfigURI                        = "/api/adapter/:adapterId/security/write-config" // put
	AdapterSecurityWriteConfigInput_adapterId            = "adapterId"
	AdapterSecurityWriteConfigInput_otpConfig            = "otpConfig"
	AdapterSecurityWriteConfigInput_dryRun               = "dryRun"
	AdapterSecurityWriteConfigInput_acknowledge          = "acknowledge"
	AdapterSecurityWriteKeyURI                           = "/api/adapter/:adapterId/security/write-key" // put
	AdapterSecurityWriteKeyInput_adapterId               = "adapterId"
	AdapterSecurityWriteKeyInput_writeKey                = "writeKey"
	AdapterSecurityWriteKeyInput_acknowledge             = "acknowledge"
	AdapterSetLockStatusURI                              = "/api/adapter/:adapterId/lock-status" // post
	AdapterSetLockStatusInput_adapterId                  = "adapterId"
	AdapterSetLockStatusInput_source                     = "source"
	AdapterSetLockStatusInput_activity                   = "activity"
	AdapterSetLockStatusInput_mask                       = "mask"
	AdapterStartCaptureURI                               = "/api/adapter/:adapterId/capture/start" // put
	AdapterStartCaptureInput_adapterId                   = "adapterId"
	AdapterStartCaptureInput_refreshSources              = "refreshSources"
	AdapterStopCaptureURI                                = "/api/adapter/:adapterId/capture/stop" // put
	AdapterStopCaptureInput_adapterId                    = "adapterId"
	AdapterTagsAddURI                                    = "/api/adapter/:adapterId/tag/add" // put
	AdapterTagsAddInput_adapterId                        = "adapterId"
	AdapterTagsAddInput_tags                             = "tags"
	AdapterTagsClearURI                                  = "/api/adapter/:adapterId/tag/clear" // put
	AdapterTagsClearInput_adapterId                      = "adapterId"
	AdapterTagsGetURI                                    = "/api/adapter/:adapterId/tags" // get
	AdapterTagsGetInput_adapterId                        = "adapterId"
	AdapterTagsRemoveURI                                 = "/api/adapter/:adapterId/tag/remove" // put
	AdapterTagsRemoveInput_adapterId                     = "adapterId"
	AdapterTagsRemoveInput_tags                          = "tags"
	AdapterTargetResetURI                                = "/api/adapter/:adapterId/target-reset/:delayMs" // post
	AdapterTargetResetInput_adapterId                    = "adapterId"
	AdapterTargetResetInput_delayMs                      = "delayMs"
	AdapterTimeSyncURI                                   = "/api/adapter/time-sync" // post
	AdapterTimeSyncInput_adapterIds                      = "adapterIds"
	AdapterTimeSyncConfigurationSetURI                   = "/api/adapter/:adapterId/time-sync-configuration" // put
	AdapterTimeSyncConfigurationSetInput_adapterId       = "adapterId"
	AdapterTimeSyncConfigurationSetInput_jsonValue       = "jsonValue"
	AdapterUnprepareURI                                  = "/api/adapter/:adapterId/unprepare" // post
	AdapterUnprepareInput_adapterId                      = "adapterId"
	AdapterUpgradeURI                                    = "/api/adapter/upgrade/:adapterId/:firmwareFile" // post
	AdapterUpgradeInput_adapterId                        = "adapterId"
	AdapterUpgradeInput_firmwareFile                     = "firmwareFile"
	AdapterUpgradeToVersionURI                           = "/api/adapter/upgrade-version/:adapterId/:firmwareVersion" // post
	AdapterUpgradeToVersionInput_adapterId               = "adapterId"
	AdapterUpgradeToVersionInput_firmwareVersion         = "firmwareVersion"
	ApackAddURI                                          = "/api/apack/add" // post
	ApackAddInput_path                                   = "path"
	ApackAllURI                                          = "/api/apacks"                            // get
	ApackFunctionLocateURI                               = "/api/apack/function-locate/:functionId" // get
	ApackFunctionLocateInput_functionId                  = "functionId"
	ApackInfoURI                                         = "/api/apack/info/:apackId" // get
	ApackInfoInput_apackId                               = "apackId"
	ApackRemoveURI                                       = "/api/apack/remove/:apackId" // delete
	ApackRemoveInput_apackId                             = "apackId"
	BoardInfoURI                                         = "/api/board/info/:boardId" // get
	BoardInfoInput_boardId                               = "boardId"
	BoardRevisionInfoURI                                 = "/api/board/info/:boardId/:revisionId" // get
	BoardRevisionInfoInput_boardId                       = "boardId"
	BoardRevisionInfoInput_revisionId                    = "revisionId"
	BoardsAllURI                                         = "/api/boards"                   // get
	BoardSearchURI                                       = "/api/board/search/:searchWord" // get
	BoardSearchInput_searchWord                          = "searchWord"
	BoardSearchAllURI                                    = "/api/board/search"              // get
	CaptureAdapterAddURI                                 = "/api/capture/add/:captureToken" // put
	CaptureAdapterAddInput_captureToken                  = "captureToken"
	CaptureAdapterAddInput_tokens                        = "tokens"
	CaptureAdapterRemoveURI                              = "/api/capture/remove/:captureToken" // put
	CaptureAdapterRemoveInput_captureToken               = "captureToken"
	CaptureAdapterRemoveInput_tokens                     = "tokens"
	CaptureAnalyticsURI                                  = "/api/capture/analytics/:captureToken" // get
	CaptureAnalyticsInput_captureToken                   = "captureToken"
	CaptureCreateURI                                     = "/api/capture/create" // post
	CaptureCreateInput_name                              = "name"
	CaptureCreateInput_sources                           = "sources"
	CaptureCreateInput_outputMode                        = "outputMode"
	CaptureCreateInput_pcapngPath                        = "pcapngPath"
	CaptureCreateInput_logFilePath                       = "logFilePath"
	CaptureDeleteURI                                     = "/api/capture/delete/:captureToken" // delete
	CaptureDeleteInput_captureToken                      = "captureToken"
	CaptureInfoURI                                       = "/api/capture/info/:captureToken" // get
	CaptureInfoInput_captureToken                        = "captureToken"
	CaptureIsRunningURI                                  = "/api/capture/is-running/:captureToken" // get
	CaptureIsRunningInput_captureToken                   = "captureToken"
	CaptureListURI                                       = "/api/capture/list"                // get
	CaptureListIdsURI                                    = "/api/capture/list-ids"            // get
	CapturePauseURI                                      = "/api/capture/pause/:captureToken" // put
	CapturePauseInput_captureToken                       = "captureToken"
	CaptureRefreshSourcesURI                             = "/api/capture/refresh-sources/:captureToken" // put
	CaptureRefreshSourcesInput_captureToken              = "captureToken"
	CaptureRenameURI                                     = "/api/capture/rename/:captureToken/:newName" // put
	CaptureRenameInput_captureToken                      = "captureToken"
	CaptureRenameInput_newName                           = "newName"
	CaptureSetOutputURI                                  = "/api/capture/set-output/:captureToken" // put
	CaptureSetOutputInput_captureToken                   = "captureToken"
	CaptureSetOutputInput_pcapngPath                     = "pcapngPath"
	CaptureSetOutputInput_logFilePath                    = "logFilePath"
	CaptureSetOutputInput_outputMode                     = "outputMode"
	CaptureStartURI                                      = "/api/capture/start/:captureToken" // put
	CaptureStartInput_captureToken                       = "captureToken"
	CaptureStatusURI                                     = "/api/capture/status/:captureToken" // get
	CaptureStatusInput_captureToken                      = "captureToken"
	CaptureStopURI                                       = "/api/capture/stop/:captureToken" // put
	CaptureStopInput_captureToken                        = "captureToken"
	CaptureUnpauseURI                                    = "/api/capture/unpause/:captureToken" // put
	CaptureUnpauseInput_captureToken                     = "captureToken"
	ConfigurationAddToTokenURI                           = "/api/config/add-to/:key/:subkey" // put
	ConfigurationAddToTokenInput_key                     = "key"
	ConfigurationAddToTokenInput_subkey                  = "subkey"
	ConfigurationAddToTokenInput_jsonValue               = "jsonValue"
	ConfigurationGetAllTokensURI                         = "/api/config/get-all-tokens"                // get
	ConfigurationGetSingleTokenURI                       = "/api/config/get-single-token/:key/:subkey" // get
	ConfigurationGetSingleTokenInput_key                 = "key"
	ConfigurationGetSingleTokenInput_subkey              = "subkey"
	ConfigurationRemoveFromTokenURI                      = "/api/config/remove-from/:key/:subkey" // put
	ConfigurationRemoveFromTokenInput_key                = "key"
	ConfigurationRemoveFromTokenInput_subkey             = "subkey"
	ConfigurationRemoveFromTokenInput_jsonValue          = "jsonValue"
	ConfigurationSaveAllURI                              = "/api/config/save"             // put
	ConfigurationSetTokenURI                             = "/api/config/set/:key/:subkey" // put
	ConfigurationSetTokenInput_key                       = "key"
	ConfigurationSetTokenInput_subkey                    = "subkey"
	ConfigurationSetTokenInput_jsonValue                 = "jsonValue"
	FileDeleteURI                                        = "/api/file/delete/:fileName" // delete
	FileDeleteInput_fileName                             = "fileName"
	FileDeleteAllURI                                     = "/api/file/delete-all"         // delete
	FileDownloadURI                                      = "/api/file/download/:fileName" // get
	FileDownloadInput_fileName                           = "fileName"
	FileListURI                                          = "/api/file/list"   // get
	FileUploadURI                                        = "/api/file/upload" // post
	FileUploadInput_uploadFile                           = "uploadFile"
	FileUploadInput_uploadName                           = "uploadName"
	FirmwarePackageListURI                               = "/api/fwpackage/list"       // get
	JlinkOpenInstallerURI                                = "/api/jlink/open-installer" // post
	KitInfoURI                                           = "/api/kit/info/:kitId"      // get
	KitInfoInput_kitId                                   = "kitId"
	KitRevisionInfoURI                                   = "/api/kit/info/:kitId/:revisionId" // get
	KitRevisionInfoInput_kitId                           = "kitId"
	KitRevisionInfoInput_revisionId                      = "revisionId"
	KitsAllURI                                           = "/api/kits"                   // get
	KitSearchURI                                         = "/api/kit/search/:searchWord" // get
	KitSearchInput_searchWord                            = "searchWord"
	KitSearchAllURI                                      = "/api/kit/search"        // get
	PackageListURI                                       = "/api/package/list"      // get
	PackageListWingURI                                   = "/api/package/list-wing" // get
	PartInfoURI                                          = "/api/part/info/:partId" // get
	PartInfoInput_partId                                 = "partId"
	PartsAllURI                                          = "/api/parts"                   // get
	PartSearchURI                                        = "/api/part/search/:searchWord" // get
	PartSearchInput_searchWord                           = "searchWord"
	PartSearchAllURI                                     = "/api/part/search"                      // get
	ResourceDeleteLockStatusURI                          = "/api/resource-delete-lock/:resourceId" // delete
	ResourceDeleteLockStatusInput_resourceId             = "resourceId"
	ResourceGetLockStatusURI                             = "/api/resource-get-lock/:resourceId" // get
	ResourceGetLockStatusInput_resourceId                = "resourceId"
	ResourceLockIdsURI                                   = "/api/resourceLockIds"               // get
	ResourceSetLockStatusURI                             = "/api/resource-set-lock/:resourceId" // post
	ResourceSetLockStatusInput_resourceId                = "resourceId"
	ResourceSetLockStatusInput_source                    = "source"
	ResourceSetLockStatusInput_activity                  = "activity"
	ResourceSetLockStatusInput_mask                      = "mask"
	ServerFeatureLevelURI                                = "/api/server/feature-level" // get
	ServerFramersURI                                     = "/api/server/framers"       // get
	ServerNotifyURI                                      = "/api/server/notify"        // post
	ServerNotifyInput_source                             = "source"
	ServerNotifyInput_data                               = "data"
	ServerShutdownURI                                    = "/api/server/shutdown" // post
	ServerStatusURI                                      = "/api/server/status"   // get
	TagCreateURI                                         = "/api/tag/create"      // post
	TagCreateInput_name                                  = "name"
	TagCreateInput_description                           = "description"
	TagCreateInput_color                                 = "color"
	TagDeleteURI                                         = "/api/tag/delete/:tagId" // delete
	TagDeleteInput_tagId                                 = "tagId"
	TagListURI                                           = "/api/tag/list"          // get
	TagUpdateURI                                         = "/api/tag/update/:tagId" // put
	TagUpdateInput_tagId                                 = "tagId"
	TagUpdateInput_name                                  = "name"
	TagUpdateInput_description                           = "description"
	TagUpdateInput_color                                 = "color"
	UiOpenURI                                            = "/api/ui/open"      // post
	UtilNetmaskURI                                       = "/api/util/netmask" // get
	UtilNetmaskInput_netmask                             = "netmask"
	UtilRpsInfoURI                                       = "/api/util/rpsinfo/:fileId" // get
	UtilRpsInfoInput_fileId                              = "fileId"
	UtilSimpleCombineConvertBinariesURI                  = "/api/util/simple-combine-convert-binaries" // post
	UtilSimpleCombineConvertBinariesInput_file1          = "file1"
	UtilSimpleCombineConvertBinariesInput_file2          = "file2"
	UtilSimpleCombineConvertBinariesInput_address        = "address"
	UtilSimpleCombineConvertBinariesInput_outputFileName = "outputFileName"
	UtilTimerURI                                         = "/api/util/timer/:durationMs" // get
	UtilTimerInput_durationMs                            = "durationMs"
	WiresharkExtcapSetdownURI                            = "/api/wireshark/extcap-setdown" // delete
	WiresharkExtcapSetupURI                              = "/api/wireshark/extcap-setup"   // post
	WiresharkInfoURI                                     = "/api/wireshark/info"           // get
	WiresharkRunURI                                      = "/api/wireshark/run"            // post
	WiresharkRunInput_pcapngPath                         = "pcapngPath"

	// Websockets
	CaptureInterfaceControlURI                = "/api/ci-control/:captureToken"
	CaptureInterfaceControlInput_captureToken = "captureToken"
	DirectCaptureURI                          = "/api/direct-capture/:adapterId"
	DirectCaptureInput_adapterId              = "adapterId"
	DirectConnectURI                          = "/api/direct-connect/:adapterId/:channelId"
	DirectConnectInput_adapterId              = "adapterId"
	DirectConnectInput_channelId              = "channelId"
	PingURI                                   = "/api/ping/:intervalMs/:count"
	PingInput_intervalMs                      = "intervalMs"
	PingInput_count                           = "count"
	SystemURI                                 = "/api/system"
	TerminalURI                               = "/api/terminal/:adapterId/:connectionId"
	TerminalInput_adapterId                   = "adapterId"
	TerminalInput_connectionId                = "connectionId"
	// System message types, category AdapterList
	MessageType_System_AdapterList                        = 1
	MessageSubtype_System_AdapterList_AdapterAdded        = 1
	MessageSubtype_System_AdapterList_AdapterRemoved      = 2
	MessageSubtype_System_AdapterList_AdapterModified     = 3
	MessageSubtype_System_AdapterList_AdapterUndiscovered = 4

	// System message types, category Capture
	MessageType_System_Capture                             = 2
	MessageSubtype_System_Capture_CaptureEvent             = 1
	MessageSubtype_System_Capture_CaptureInterfaceModified = 2
	MessageSubtype_System_Capture_CaptureInterfaceDeleted  = 3
	MessageSubtype_System_Capture_CaptureInterfaceCreated  = 4

	// System message types, category Job
	MessageType_System_Job                = 3
	MessageSubtype_System_Job_JobStart    = 1
	MessageSubtype_System_Job_JobEnd      = 2
	MessageSubtype_System_Job_JobProgress = 3
	MessageSubtype_System_Job_JobError    = 4
	MessageSubtype_System_Job_JobAbort    = 5
	MessageSubtype_System_Job_JobMessage  = 6

	// System message types, category Lock
	MessageType_System_Lock               = 4
	MessageSubtype_System_Lock_LockSet    = 1
	MessageSubtype_System_Lock_LockRemove = 2

	// System message types, category AdapterConnection
	MessageType_System_AdapterConnection                 = 5
	MessageSubtype_System_AdapterConnection_Connected    = 1
	MessageSubtype_System_AdapterConnection_Disconnected = 2

	// System message types, category Config
	MessageType_System_Config           = 6
	MessageSubtype_System_Config_Change = 1

	// System message types, category Server
	MessageType_System_Server           = 7
	MessageSubtype_System_Server_Notify = 1
)

// Structs: 84
type WingAdapter struct {
	Token              string
	Id                 string
	SerialNumber       string
	Nickname           string
	AdapterType        string
	Label              string
	HostLabel          string
	IdLabel            string
	ConnectivityType   string
	Host               string
	PreparationStatus  string
	IsTimeServer       bool
	State              string
	Boards             []*WingBoard
	FirmwareType       string
	FirmwareVersion    string
	FirmwareBuild      string
	IsInBootloaderMode bool
	Abilities          []string
	Properties         []string
	DebugMode          string
	Features           []string
}
type WingAdapterCached struct {
	Adapter         *WingAdapter
	CachedTimestamp int64
}
type WingAdapterCaptureConfiguration struct {
	DchVersion                   int  `json:"dchVersion"`
	ModifyAem                    bool `json:"modifyAem"`
	IncludeAem                   bool `json:"includeAem"`
	ModifyPti                    bool `json:"modifyPti"`
	IncludePti                   bool `json:"includePti"`
	ModifyLogicAnalyzer          bool `json:"modifyLogicAnalyzer"`
	IncludeLogicAnalyzer         bool `json:"includeLogicAnalyzer"`
	ModifyExceptions             bool `json:"modifyExceptions"`
	IncludeExceptions            bool `json:"includeExceptions"`
	ModifyProgramCounterSamples  bool `json:"modifyProgramCounterSamples"`
	IncludeProgramCounterSamples bool `json:"includeProgramCounterSamples"`
}
type WingAdapterCertificate struct {
	Role         string
	CertVersion  string
	SerialNumber string
	IssuerName   string
	SubjectName  string
	IssuedOn     string
	ExpiresOn    string
	SignedUsing  string
	EcKeySize    string
	PublicKey    string
	Pem          string
}
type WingAdapterCertificateChain struct {
	CertificateType   string
	Validated         bool
	ValidationMessage string
	Certificates      []*WingAdapterCertificate
}
type WingAdapterConnection struct {
	PortName    string
	PortNumber  int
	IsConnected bool
	Api         []string
}
type WingAdapterCtuneValue struct {
	Di    int `json:"di"`
	Board int `json:"board"`
	Token int `json:"token"`
}
type WingAdapterDetailed struct {
	Adapter     *WingAdapter
	Connections []*WingAdapterConnection
}
type WingAdapterDetectedEntity struct {
	DetectionJson string
	ResolvedId    string
	Revision      string
}
type WingAdapterHardware struct {
	DetectedBoards []*WingAdapterDetectedEntity
	RemovedBoards  []*WingAdapterDetectedEntity
	AddedBoards    []*WingAdapterDetectedEntity
	DetectedParts  []*WingAdapterDetectedEntity
	RemovedParts   []*WingAdapterDetectedEntity
	AddedParts     []*WingAdapterDetectedEntity
}
type WingAdapterMcuCertificate struct {
	CertVersion  string
	SerialNumber string
	IssuerName   string
	SubjectName  string
	IssuedOn     string
	ExpiresOn    string
	SignedUsing  string
	EcKeySize    string
	PublicKey    string
}
type WingAdapterNetworkSettings struct {
	Dhcp        bool
	Cidraddress string
	Gateway     string
	Dns         string
}
type WingAdapterPartInfo struct {
	Part       string `json:"part"`
	FlashSize  string `json:"flashSize"`
	SramSize   string `json:"sramSize"`
	ProductRev string `json:"productRev"`
	UniqueId   string `json:"uniqueId"`
}
type WingAdapterPortInfo struct {
	IsConnected    bool   `json:"isConnected"`
	OutgoingFramer string `json:"outgoingFramer"`
	IncomingFramer string `json:"incomingFramer"`
	Host           string `json:"host"`
	Port           int    `json:"port"`
}
type WingAdapterPropertyMetadata struct {
	Name         string
	Type         string
	IsInFirmware bool
	IsReadOnly   bool
	Description  string
	DefaultValue string
	Options      []string
}
type WingAdapterPropertyPreset struct {
	Label string
	Value string
}
type WingAdapterPropertyValue struct {
	Type  string
	Value string
}
type WingAdapterPtiConfig struct {
	InterfaceNumber string
	Mode            string
	Bitrate         int
}
type WingAdapterReadTargetMemoryResult struct {
	Range       string `json:"range,omitempty"`
	RegionsJson string `json:"regionsJson,omitempty"`
}
type WingAdapterSecurityPublicKey struct {
	KeyType      string
	Installed    bool
	PublicKeyPem string
}
type WingAdapterSecurityStatus struct {
	FirmwareVersion          string
	SerialNumber             string
	DebugLockEnabled         bool
	DeviceEraseEnabled       bool
	SecureDebugUnlockEnabled bool
	SecureBootEnabled        bool
	BootStatus               string
	CommandKeyInstalled      bool
	SignKeyInstalled         bool
	Errors                   []string
	Warnings                 []string
	TamperStatus             string
	BootStatusCode           string
	SecureBootStatus         string
}
type WingAdapterTimeSyncConfiguration struct {
	IsTimeSyncEnabled bool   `json:"isTimeSyncEnabled"`
	IsTimeServer      bool   `json:"isTimeServer"`
	ServerHost        string `json:"serverHost"`
	ServerPort        int    `json:"serverPort"`
}
type WingAdapterUndiscoveredInfo struct {
	Count       int
	Warning     string
	Description string
}
type WingAdapterUpgradeInfo struct {
	CurrentVersion   string
	CurrentBuild     string
	AvailableVersion string
	AvailableBuild   string
	CanUpgrade       bool
}
type WingApack struct {
	Id           string
	JsonId       string
	Path         string
	Label        string
	FeatureLevel int
	Description  string
	IsValid      bool
	ErrorMessage string
	FromPath     []string
	Functions    []string
	Executables  []string
	Tests        []string
	Options      []string
}
type WingApackFunction struct {
	ApackId      string
	FunctionName string
	Cmd          string
}
type WingBoard struct {
	Id              string
	Pn              string
	Variant         string
	Revision        string
	Mcu             string
	Module          string
	Description     string
	Label           string
	ShortLabel      string
	McuLabel        string
	FirmwarePackage string
}
type WingBoardReference struct {
	Id       string
	Pn       string
	Variant  string
	Revision string
}
type WingCaptureAnalytics struct {
	Id                  string `json:"id"`
	Name                string `json:"name"`
	TotalCapturedEvents int64  `json:"totalCapturedEvents"`
}
type WingCaptureInterface struct {
	Id                string                    `json:"id"`
	Name              string                    `json:"name"`
	CaptureStatus     string                    `json:"captureStatus"`
	CreationTimestamp int64                     `json:"creationTimestamp"`
	Sources           []*WingDebugChannelSource `json:"sources"`
	PcapngFilePath    string                    `json:"pcapngFilePath"`
	LogFilePath       string                    `json:"logFilePath"`
	ControlSocketPath string                    `json:"controlSocketPath"`
	OutputMode        string                    `json:"outputMode"`
}
type WingCaptureMessage struct {
	CaptureToken string
}
type WingCaptureStatusStruct struct {
	Status string `json:"status"`
}
type WingCompatibility struct {
	Type       string   `json:"type"`
	Expression []string `json:"expression"`
}
type WingConfigCompleteToken struct {
	Key              string
	Subkey           string
	Type             string
	Description      string
	DefaultValueJson string
	Options          []string
	CurrentValueJson string
}
type WingConfigMetadata struct {
	Key              string
	Subkey           string
	Type             string
	Description      string
	DefaultValueJson string
	Options          []string
}
type WingConfigToken struct {
	Key       string
	Subkey    string
	Type      string
	ValueJson string
}
type WingDebugChannelSource struct {
	Token          string `json:"token"`
	SerialNumber   string `json:"serialNumber"`
	Hostname       string `json:"hostname"`
	Port           int    `json:"port"`
	ConnectionType string `json:"connectionType"`
	CaptureStatus  string `json:"captureStatus"`
}
type WingDetectPartOptions struct {
	Device string `json:"device"`
	Tif    string `json:"tif"`
}
type WingDistro struct {
	Id           string          `json:"id"`
	FeatureLevel int             `json:"featureLevel"`
	Description  string          `json:"description"`
	Sites        []*WingSiteInfo `json:"sites"`
}
type WingError struct {
	Message string
	Data    string
	Stack   string
}
type WingFeatureLevel struct {
	Feature string `json:"feature"`
	Level   int    `json:"level"`
}
type WingFileInfo struct {
	Id           string
	OriginalName string
	Size         int
}
type WingFirmwareImage struct {
	Name          string             `json:"name"`
	Description   string             `json:"description"`
	Compatibility *WingCompatibility `json:"compatibility"`
	ImagePath     string             `json:"imagePath"`
}
type WingFirmwareImageFile struct {
	Type string `json:"type"`
	Path string `json:"path"`
}
type WingFirmwarePackage struct {
	Part_no string `json:"part_no,omitempty"`
	Version string `json:"version,omitempty"`
}
type WingFlashOptions struct {
	ExternalFlash   bool   `json:"externalFlash"`
	SerialNumber    string `json:"serialNumber"`
	IpAddress       string `json:"ipAddress"`
	Tif             string `json:"tif"`
	StartAddress    uint64 `json:"startAddress"`
	Run             bool   `json:"run"`
	Erasemode       string `json:"erasemode"`
	JlinkSpeedKhz   int    `json:"jlinkSpeedKhz"`
	Part            string `json:"part"`
	EncryptionKey   string `json:"encryptionKey"`
	SigningKey      string `json:"signingKey"`
	Force           bool   `json:"force"`
	ImageFileId     string `json:"imageFileId"`
	BootImageFileId string `json:"bootImageFileId"`
}
type WingGroup struct {
	Id                string              `json:"id"`
	Name              string              `json:"name"`
	Version           string              `json:"version"`
	GroupPackages     []*WingGroupPackage `json:"groupPackages"`
	CompatibleVersion string              `json:"compatibleVersion"`
	ForceClean        bool                `json:"forceClean"`
}
type WingGroupPackage struct {
	Id                 string `json:"id"`
	Version            string `json:"version"`
	IndependentPackage bool   `json:"independentPackage"`
}
type WingJlinkOpenInstaller struct {
	Launched bool
	Path     string
	Reason   string
}
type WingJob struct {
	JobId         int
	RefuseCode    int
	RefuseMessage string
}
type WingJobMessage struct {
	JobId      int
	Message    string
	Completed  int
	Total      int
	ResultJson string
}
type WingKit struct {
	Id          string
	Opn         string
	Revision    string
	KitType     string
	Description string
	Boards      []*WingKitBoard
	Bom         []*WingKitMaterial
}
type WingKitBoard struct {
	Pn       string
	Variant  string
	Revision string
	Optional bool
}
type WingKitMaterial struct {
	Partno      string
	Quantity    int
	Revision    string
	Description string
}
type WingKitReference struct {
	Id       string
	Opn      string
	Revision string
}
type WingLocalInfo struct {
	Distro       []string            `json:"distro"`
	FeatureLevel int                 `json:"featureLevel"`
	MetaFile     string              `json:"metaFile"`
	Packages     []*WingLocalPackage `json:"packages"`
}
type WingLocalPackage struct {
	Id                 string   `json:"id,omitempty"`
	Name               string   `json:"name,omitempty"`
	Os                 string   `json:"os,omitempty"`
	Arch               string   `json:"arch,omitempty"`
	DownloadFile       string   `json:"downloadFile,omitempty"`
	Path               string   `json:"path,omitempty"`
	InstallPath        string   `json:"installPath,omitempty"`
	Content            string   `json:"content,omitempty"`
	ContentArray       []string `json:"contentArray,omitempty"`
	Version            string   `json:"version,omitempty"`
	Build              string   `json:"build,omitempty"`
	ReadmeUrl          string   `json:"readmeUrl,omitempty"`
	ReleaseNotesUrl    string   `json:"releaseNotesUrl,omitempty"`
	Tags               []string `json:"tags,omitempty"`
	ForceClean         bool     `json:"forceClean,omitempty"`
	CompatibleVersion  string   `json:"compatibleVersion,omitempty"`
	IndependentPackage bool     `json:"independentPackage,omitempty"`
}
type WingLockMessage struct {
	ResourceId string
}
type WingMassEraseOptions struct {
	Part string `json:"part"`
}

// Support shortcut configs in site.json files. This allows cmd {slt manifest}
// to copy shortcut configs from site.json to archive-manifest.json
type PackageShortcutConfigs struct {
	Configs []PackageShortcutConfig `json:"configs,omitempty"`
}
type PackageShortcutConfig struct {
	OS         string   `json:"os,omitempty"`
	TargetPath string   `json:"targetPath,omitempty"`
	Label      string   `json:"label,omitempty"`
	Locations  []string `json:"locations,omitempty"`
	IconPath   string   `json:"iconPath,omitempty"`
}
type WingPackage struct {
	Id                 string                  `json:"id,omitempty"`
	Name               string                  `json:"name,omitempty"`
	Os                 string                  `json:"os,omitempty"`
	Arch               string                  `json:"arch,omitempty"`
	Path               string                  `json:"path,omitempty"`
	Dir                string                  `json:"dir,omitempty"`
	Content            string                  `json:"content,omitempty"`
	Version            string                  `json:"version,omitempty"`
	Build              string                  `json:"build,omitempty"`
	Url                string                  `json:"url,omitempty"`
	Hash               string                  `json:"hash,omitempty"`
	ReadmeUrl          string                  `json:"readmeUrl,omitempty"`
	ReleaseNotesUrl    string                  `json:"releaseNotesUrl,omitempty"`
	Tags               []string                `json:"tags,omitempty"`
	ForceClean         bool                    `json:"forceClean,omitempty"`
	CompatibleVersion  string                  `json:"compatibleVersion,omitempty"`
	IndependentPackage bool                    `json:"independentPackage,omitempty"`
	PackageType        string                  `json:"packageType,omitempty"`
	Description        string                  `json:"description,omitempty"`
	SaveContent        bool                    `json:"saveContent,omitempty"`
	RestrictedType     string                  `json:"restrictedType,omitempty"`
	ShortcutConfigs    *PackageShortcutConfigs `json:"shortcutConfigs,omitempty"`
}
type WingPart struct {
	Id               string
	BroaderFamily    string
	Family           string
	Series           string
	Description      string
	Pins             int
	FlashSize        int
	RamSize          int
	SecurityType     string
	SecurityFeatures []string
	HwAccelerator    []string
}
type WingPartManufacturingInfo struct {
	Opn                string
	WifiMacAddress     string
	BleMacAddress      string
	NwpFirmwareVersion string
	RawJsonData        string
}
type WingPartReference struct {
	Id string
}
type WingPatchOptions struct {
	SerialNumber  string `json:"serialNumber"`
	IpAddress     string `json:"ipAddress"`
	Tif           string `json:"tif"`
	JlinkSpeedKhz int    `json:"jlinkSpeedKhz"`
	Part          string `json:"part"`
	Run           bool   `json:"run"`
	Start         int    `json:"start"`
	Bytes         int    `json:"bytes"`
	Length        int    `json:"length"`
}
type WingResourceLockStatus struct {
	ResourceId string
	IsLocked   bool
	LocktimeMs uint64
	Source     string
	Activity   string
	Mask       int
	Pid        int
}
type WingRpsFileInfo struct {
	Version        string
	VersionExt     string
	VersionString  string
	ImageType      string
	IntegrityCheck string
	Crc            string
	IsSigned       bool
	RawJsonData    string
}
type WingScenario struct {
	Id                string                     `json:"id"`
	Name              string                     `json:"name"`
	Description       string                     `json:"description"`
	DocumentationPath string                     `json:"documentationPath"`
	FirmwareImage     []*WingFirmwareImage       `json:"firmwareImage"`
	Requirement       []*WingScenarioRequirement `json:"requirement"`
	Procedure         *WingScenarioProcedure     `json:"procedure"`
}
type WingScenarioProcedure struct {
	Step []*WingScenarioProcedureStep `json:"step"`
}
type WingScenarioProcedureStep struct {
	TargetName string `json:"targetName"`
	ActionType string `json:"actionType"`
	Action     string `json:"action"`
}
type WingScenarioRequirement struct {
	Count              int                `json:"count"`
	Compatibility      *WingCompatibility `json:"compatibility"`
	AssignedNamePrefix string             `json:"assignedNamePrefix"`
}
type WingSecurityAcknowledgement struct {
	Operation               string   `json:"operation"`
	Message                 string   `json:"message"`
	Consequences            []string `json:"consequences"`
	TargetAdapterId         string   `json:"targetAdapterId"`
	TargetConnectivityType  string   `json:"targetConnectivityType"`
	TargetHost              string   `json:"targetHost"`
	TargetSerialNumber      string   `json:"targetSerialNumber"`
	TargetSeFirmwareVersion string   `json:"targetSeFirmwareVersion"`
	AcknowledgeHint         string   `json:"acknowledgeHint"`
}
type WingSecurityOtpConfig struct {
	Initialized                 bool                        `json:"initialized"`
	SecureBootEnable            bool                        `json:"secureBootEnable"`
	SecureBootVerifyCertificate bool                        `json:"secureBootVerifyCertificate"`
	SecureBootAntiRollback      bool                        `json:"secureBootAntiRollback"`
	SecureBootPageLockNarrow    bool                        `json:"secureBootPageLockNarrow"`
	SecureBootPageLockFull      bool                        `json:"secureBootPageLockFull"`
	FilterPeriod                int                         `json:"filterPeriod"`
	FilterThreshold             int                         `json:"filterThreshold"`
	ResetThreshold              int                         `json:"resetThreshold"`
	AliveDuringSleep            bool                        `json:"aliveDuringSleep"`
	DglitchAlwaysOn             bool                        `json:"dglitchAlwaysOn"`
	TamperSources               []*WingSecurityTamperSource `json:"tamperSources"`
}
type WingSecuritySignedCommandOptions struct {
	CertFileId             string `json:"certFileId"`
	CertPrivkeyFileId      string `json:"certPrivkeyFileId"`
	CommandKeyFileId       string `json:"commandKeyFileId"`
	CertSignatureFileId    string `json:"certSignatureFileId"`
	CommandSignatureFileId string `json:"commandSignatureFileId"`
	AuthorizationFileId    string `json:"authorizationFileId"`
	CertPubkeyFileId       string `json:"certPubkeyFileId"`
	DisableParam           string `json:"disableParam"`
}
type WingSecurityTamperSource struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}
type WingSecurityWriteKeyOptions struct {
	KeyType   string `json:"keyType"`
	KeyFileId string `json:"keyFileId"`
}
type WingServerMemory struct {
	Rss          int64
	HeapTotal    int64
	HeapUsed     int64
	External     int64
	ArrayBuffers int64
}
type WingServerProcess struct {
	Url                string
	Logging            string
	Pid                int
	Platform           string
	Architecture       string
	WorkingDirectory   string
	Argv               string
	LocalPackageJson   string
	ResourcesDirectory string
}
type WingServerStatus struct {
	Version      string
	AppVersion   string
	ApiVersion   string
	FeatureLevel int
	StartTime    *WingServerTime
	Process      *WingServerProcess
	Memory       *WingServerMemory
}
type WingServerTime struct {
	Milliseconds int64
	Iso          string
	Time         string
	ElapsedMs    int64
}
type WingSite struct {
	Id             string         `json:"id,omitempty"`
	Description    string         `json:"description,omitempty"`
	FeatureLevel   int            `json:"featureLevel,omitempty"`
	Packages       []*WingPackage `json:"packages,omitempty"`
	Groups         []*WingGroup   `json:"groups,omitempty"`
	Url            string         `json:"url,omitempty"`
	PackageType    string         `json:"packageType,omitempty"`
	RestrictedType string         `json:"restrictedType,omitempty"`
}
type WingSiteInfo struct {
	Id           string `json:"id"`
	Description  string `json:"description"`
	FeatureLevel int    `json:"featureLevel"`
	Url          string `json:"url"`
	Availability string `json:"availability"`
}
type WingSystemMessage struct {
	Type    int
	Subtype int
	Data    string
}
type WingTag struct {
	TagId       int
	Name        string
	Description string
	Color       string
}
type WingWiresharkInfo struct {
	WiresharkPath      string
	WiresharkVersion   string
	ExtcapScriptPath   string
	ExtcapScriptExists bool
}

// Enums: 6
type WingCaptureInterfaceOutputMode string

const WingCaptureInterfaceOutputMode_pcapng WingCaptureInterfaceOutputMode = "pcapng"
const WingCaptureInterfaceOutputMode_socket WingCaptureInterfaceOutputMode = "socket"
const WingCaptureInterfaceOutputMode_log WingCaptureInterfaceOutputMode = "log"

type WingCaptureStatus string

const WingCaptureStatus_idle WingCaptureStatus = "idle"
const WingCaptureStatus_running WingCaptureStatus = "running"
const WingCaptureStatus_paused WingCaptureStatus = "paused"

type WingConfigType string

const WingConfigType_bool WingConfigType = "bool"
const WingConfigType_number WingConfigType = "number"
const WingConfigType_string WingConfigType = "string"
const WingConfigType_boolarray WingConfigType = "[]bool"
const WingConfigType_numberarray WingConfigType = "[]number"
const WingConfigType_stringarray WingConfigType = "[]string"
const WingConfigType_json WingConfigType = "json"

type WingDebugChannelConnectionType string

const WingDebugChannelConnectionType_silink WingDebugChannelConnectionType = "silink"
const WingDebugChannelConnectionType_direct WingDebugChannelConnectionType = "direct"

type WingHttpHeaders string

const WingHttpHeaders_wingClientVersion WingHttpHeaders = "x-wing-client-version"
const WingHttpHeaders_wingApiVersion WingHttpHeaders = "x-wing-api-version"
const WingHttpHeaders_wingClientName WingHttpHeaders = "x-wing-client-name"

type WingStaticUri string

const WingStaticUri_index WingStaticUri = "index.html"
const WingStaticUri_adapterList WingStaticUri = "/devices"
const WingStaticUri_capture WingStaticUri = "/capture"
const WingStaticUri_settings WingStaticUri = "/settings"
const WingStaticUri_adapter WingStaticUri = "/devices/:adapterId"
const WingStaticUri_adapterFlash WingStaticUri = "/devices/:adapterId/flash"
const WingStaticUri_adapterUpdate WingStaticUri = "/devices/:adapterId/update"
const WingStaticUri_adapterHardware WingStaticUri = "/devices/:adapterId/hardware?highlightId=:highlightId"
const WingStaticUri_adapterPacketTrace WingStaticUri = "/devices/:adapterId/packet-trace"
const WingStaticUri_adapterAdminTerminal WingStaticUri = "/devices/:adapterId/terminal/admin"
