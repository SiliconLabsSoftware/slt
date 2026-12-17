/*******************************************************************************
 * @file
 * @brief Tests Salesforce response models and error extraction.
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

//Package metadata unit tests
package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSFResponse_Err(t *testing.T) {
	errorCode := "SF_AUTH_001"

	tests := []struct {
		name       string
		response   SFResponse[IsValidUserData]
		wantErr    bool
		wantSubstr string
	}{
		{
			name:     "success returns nil",
			response: SFResponse[IsValidUserData]{Success: true, Message: "ok", Data: IsValidUserData{IsValid: true}},
			wantErr:  false,
		},
		{
			name:       "failure with nil errorCode",
			response:   SFResponse[IsValidUserData]{Success: false, Message: "user not found", ErrorCode: nil},
			wantErr:    true,
			wantSubstr: "user not found (errorCode: )",
		},
		{
			name:       "failure with errorCode",
			response:   SFResponse[IsValidUserData]{Success: false, Message: "unauthorized", ErrorCode: &errorCode},
			wantErr:    true,
			wantSubstr: "unauthorized (errorCode: SF_AUTH_001)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.response.Err()
			if !tt.wantErr {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, tt.wantSubstr, err.Error())
		})
	}
}

func TestSFResponse_Err_WithOtherDataTypes(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantNil bool
	}{
		{
			name:    "IsValidatedData success",
			err:     SFResponse[IsValidatedData]{Success: true, Data: IsValidatedData{IsValidated: true}}.Err(),
			wantNil: true,
		},
		{
			name:    "ArchiveURLData failure",
			err:     SFResponse[ArchiveURLData]{Success: false, Message: "no archive", Data: ArchiveURLData{}}.Err(),
			wantNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantNil {
				assert.NoError(t, tt.err)
				return
			}
			require.Error(t, tt.err)
			assert.Contains(t, tt.err.Error(), "no archive")
		})
	}
}
