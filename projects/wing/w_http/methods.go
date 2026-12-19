/*******************************************************************************
 * @file
 * @brief HTTP requests, response handling, file transfers, and content type detection.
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

package w_http

// This file is a single point of all HTTP connectivity.
// Please keep it that way.

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"regexp"
	"slt/wing/w_api"
	"strconv"
	"strings"
)

const ContentTypeJson = "application/json"

var insecureMode = false

// This function reads the input file and returns the mime content type, the buffer containing first
// 512 bytes of file, and possible error.
func DetectContentType(sourcefile string) (contentType string, buff []byte, err error) {
	file, err := os.Open(sourcefile)
	if err != nil {
		return
	}
	defer file.Close()

	buff = make([]byte, 512)
	_, err = file.Read(buff)

	if err != nil {
		return
	}

	contentType = http.DetectContentType(buff)
	return
}

// Sets the certificate handling globally.
func SetSkipCertificateVerification(flag bool) {
	insecureMode = flag
}

func createHttpClient() *http.Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureMode},
	}
	return &http.Client{Transport: tr}
}

func createHttpRequest(method string, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set(string(w_api.WingHttpHeaders_wingClientVersion), w_api.Version)
	req.Header.Set(string(w_api.WingHttpHeaders_wingApiVersion), w_api.ApiVersion)
	req.Header.Set(string(w_api.WingHttpHeaders_wingClientFeatureLevel), strconv.Itoa(w_api.FeatureLevel))
	req.Header.Set(string(w_api.WingHttpHeaders_wingClientName), "wing-go")
	return req, nil
}

func hasError(response *http.Response) bool {
	return response.StatusCode != http.StatusOK
}

func createError(response *http.Response) error {
	defer response.Body.Close()
	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("%v", response.Status)
	}

	cleanedError, cleanErr := extractCleanError(string(responseData))
	if cleanErr == nil && cleanedError != "" {
		return fmt.Errorf("%v - %v", response.Status, cleanedError)
	}
	// Fallback to plain string
	return fmt.Errorf("%v - %v", response.Status, string(responseData))
}

func extractCleanError(htmlBody string) (string, error) {
	// Try to parse as JSON WingError first
	var wingErr w_api.WingError
	if err := json.Unmarshal([]byte(htmlBody), &wingErr); err == nil && wingErr.Message != "" {
		msg := wingErr.Message
		if wingErr.Data != "" {
			msg += "\nData: " + wingErr.Data
		}
		if wingErr.Stack != "" {
			msg += "\nStack: " + wingErr.Stack
		}
		return msg, nil
	}
	// Fallback to HTML extraction for backwards compatibility
	unescaped := html.UnescapeString(htmlBody)
	re := regexp.MustCompile(`(?s)<pre>(.*?)</pre>`)
	match := re.FindStringSubmatch(unescaped)
	if len(match) < 2 {
		return "", errors.New("could not extract error message from response")
	}
	cleaned := regexp.MustCompile(`(?i)<br\s*/?>|&nbsp;`).ReplaceAllString(match[1], "")
	cleaned = strings.TrimSpace(cleaned)
	return cleaned, nil
}

// Executes a get against the given uri
func RestGet(uri string) ([]byte, error) {
	client := createHttpClient()
	req, err := createHttpRequest(http.MethodGet, uri, nil)
	if err != nil {
		return nil, err
	}

	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if hasError(response) {
		return nil, createError(response)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return responseData, nil
}

// Executes a get, downloading the file into the writer.
func RestGetDownload(uri string, output io.Writer) error {
	client := createHttpClient()
	req, err := createHttpRequest(http.MethodGet, uri, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	if hasError(response) {
		return fmt.Errorf("HTTP error: %v", response.Status)
	}
	defer response.Body.Close()

	_, err = io.Copy(output, response.Body)
	return err
}

// Executes a POST request to a destination endpoint URI that accepts file uploads. This is essentially
// what a form that has a `file` field will do.
func RestPostUpload(uri string, filePath string, fileField string, data map[string]string) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile(fileField, filePath)
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, err
	}

	for key, val := range data {
		err = writer.WriteField(key, val)
		if err != nil {
			return nil, err
		}
	}

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	req, err := createHttpRequest(http.MethodPost, uri, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := createHttpClient()
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if hasError(response) {
		return nil, createError(response)
	}
	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return responseData, nil
}

// Executes a POST against the given uri, along
// the way convering the passed map into JSON and
// passing it to the server.
func RestPost(uri string, data map[string]string) ([]byte, error) {
	json_data, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return RestPostWithJson(uri, json_data)
}

// Executes a POST against the given uri, along
// the way convering the passed map into JSON and
// passing it to the server.
func RestPostWithJson(uri string, jsonData []byte) ([]byte, error) {
	client := createHttpClient()
	req, err := createHttpRequest(http.MethodPost, uri, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", ContentTypeJson)

	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if hasError(response) {
		return nil, createError(response)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return responseData, nil
}

// Executes a PUT against a given URI, along the way
// converting the pased map into JSON and passing
// it to the server.
func RestPut(uri string, data any) ([]byte, error) {
	json_data, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return RestPutWithJson(uri, json_data)
}

func RestPutWithJson(uri string, jsonData []byte) ([]byte, error) {
	client := createHttpClient()
	req, err := createHttpRequest(http.MethodPut, uri, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", ContentTypeJson)

	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if hasError(response) {
		return nil, createError(response)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return responseData, nil
}

// Executes a delete against the given uri
func RestDelete(uri string) ([]byte, error) {
	client := createHttpClient()
	req, err := createHttpRequest(http.MethodDelete, uri, bytes.NewBuffer(make([]byte, 0)))
	if err != nil {
		return nil, err
	}

	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if hasError(response) {
		return nil, createError(response)
	}

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return responseData, nil
}
