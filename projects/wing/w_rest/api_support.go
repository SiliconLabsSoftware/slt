/*******************************************************************************
 * @file
 * @brief Construction of REST endpoint URLs and substitution of URI arguments.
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
	"slt/wing/w_api"
	"strconv"
	"strings"
)

type BaseURL struct {
	hostname string
	port     int
}

var baseUrl = BaseURL{
	hostname: "localhost",
	port:     w_api.Port,
}

func (baseUrl BaseURL) HostAndPort() string {
	return baseUrl.hostname + ":" + strconv.Itoa(baseUrl.port)
}

func (baseUrl BaseURL) BaseURL() string {
	return "http://" + baseUrl.HostAndPort()
}

// When using a uri constants, this method builds up a complete URL
// This method works with the uris that have no arguments.
func CreateSimpleURL(uri string) string {
	return baseUrl.BaseURL() + uri
}

func ReplaceArgumentsInUri(uri string, m map[string]string) string {
	u := uri
	for key, el := range m {
		u = strings.Replace(u, ":"+key, el, -1)
	}
	return u
}

func CreateURLWithArguments(uri string, m map[string]string) string {
	return baseUrl.BaseURL() + ReplaceArgumentsInUri(uri, m)
}

func HostAndPort() string {
	return baseUrl.HostAndPort()
}

func SetBaseURL(hostname string, port int) {
	baseUrl.hostname = hostname
	baseUrl.port = port
}

func GetBaseURL() string {
	return baseUrl.BaseURL()
}
