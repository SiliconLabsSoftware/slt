/*******************************************************************************
 * @file
 * @brief Tests retrieval of distribution and site metadata from remote package sources.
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

package w_pkg

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	slttestlib "slt/slt_test_lib"
)

func fileURLForTest(path string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
}

func TestDistroResolvesRelativeSiteURL(t *testing.T) {
	dir := slttestlib.TempDir(t)
	distroPath := filepath.Join(dir, "distro.json")
	slttestlib.CreateTestFile(t, distroPath, `{
		"id": "test",
		"featureLevel": 3,
		"sites": [{
			"id": "main",
			"featureLevel": 3,
			"url": "sites/site.json"
		}]
	}`)

	original := rootDistroUrl
	t.Cleanup(func() { rootDistroUrl = original })
	SetRootDistroUrl(fileURLForTest(distroPath))

	distro, distroURL, err := Distro()
	if err != nil {
		t.Fatalf("Distro() error = %v", err)
	}
	if distro.Id != "test" || len(distro.Sites) != 1 {
		t.Fatalf("unexpected distro: %#v", distro)
	}
	relative, _ := url.Parse("sites/site.json")
	want := distroURL.ResolveReference(relative).String()
	if got := distro.Sites[0].Url; got != want {
		t.Errorf("resolved site URL = %q, want %q", got, want)
	}
}

func TestDistroRejectsUnsupportedFeatureLevels(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{
			name: "distro",
			json: `{"id":"test","featureLevel":4,"sites":[]}`,
			want: "remote distro.json has feature level 4",
		},
		{
			name: "site",
			json: `{"id":"test","featureLevel":3,"sites":[{"id":"future","featureLevel":4,"url":"site.json"}]}`,
			want: "site 'future' in remote distro.json has feature level 4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := slttestlib.TempDir(t)
			path := filepath.Join(dir, "distro.json")
			if err := os.WriteFile(path, []byte(tt.json), 0o644); err != nil {
				t.Fatal(err)
			}
			original := rootDistroUrl
			t.Cleanup(func() { rootDistroUrl = original })
			SetRootDistroUrl(fileURLForTest(path))

			_, _, err := Distro()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Distro() error = %v, want containing %q", err, tt.want)
			}
		})
	}
}
