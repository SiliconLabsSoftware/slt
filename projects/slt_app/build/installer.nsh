;***************************************************************************
; @file
; @brief Copy an optional default INI file beside the installed application resources.
;******************************************************************************
; # License
; <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
;******************************************************************************
;
; SPDX-License-Identifier: LicenseRef-MSLA
;
; The licensor of this software is Silicon Laboratories Inc. Your use of this
; software is governed by the terms of the Silicon Labs Master Software License
; Agreement (MSLA) available at
; www.silabs.com/about-us/legal/master-software-license-agreement
; By installing, copying or otherwise using this software, you agree to the
; terms of the MSLA.
;
;***************************************************************************

!macro customInstall
  IfFileExists "$EXEDIR\slt_default.ini" 0 +3
    CopyFiles "$EXEDIR\slt_default.ini" "$INSTDIR\resources\slt_default.ini"
    Goto doneCopy
  doneCopy:
!macroend