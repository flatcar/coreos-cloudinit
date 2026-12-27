// Copyright 2015 CoreOS, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package initialize

import (
	"os"
	"testing"

	"github.com/flatcar/coreos-cloudinit/datasource"

	"github.com/stretchr/testify/require"
)

func TestParseMultipartMime(t *testing.T) {
	data, err := os.ReadFile("testdata/multipart_mime_userdata.txt")
	require.NoError(t, err)

	udata, err := NewUserData(string(data), getTestEnv())
	require.NoError(t, err)
	require.Equal(t, 8, len(udata.Parts))

	hostname := udata.FindHostname()
	require.Equal(t, "example", hostname)

	keys := udata.FindSSHKeys([]string{"bogus key"})
	require.Equal(t, 2, len(keys))
	require.Equal(t, "ecdsa-sha2-nistp256 AAAAE2VjZHNhLXNoYTItbmlzdHAyNTYAAAAIbmlzdHAyNTYAAABBBEftQIHTRvUmyDCN7VGve4srz03Jmq6rPnqq+XMHMQUIL9c/b0l7B5tWfQvQecKyLte94HOPzAyMJlktWTVGQnY=", keys[0])
	require.Equal(t, "bogus key", keys[1])

	// The secong cloud-config defines a bunch of write_files, with varying encoding types and formats.
	// All of which will contain the string "42" in the content.
	require.NotNil(t, udata.Parts[2].cloudConfig)
	for _, val := range udata.Parts[2].cloudConfig.WriteFiles {
		require.Equal(t, "42", val.Content)
	}

	require.Equal(t, udata.Parts[3].userDataType, ScriptType)
	require.NotNil(t, udata.Parts[3].script)

	// This cloud config contains only a comment. We should get back a valid
	// CloudConfig with no fields set.
	require.Equal(t, udata.Parts[4].userDataType, CloudConfigType)
	require.NotNil(t, udata.Parts[4].cloudConfig)

	// The next two parts are an UnknownType and an Ignition config.
	// We don't process these, but we should still be able to find them.
	require.Equal(t, udata.Parts[5].userDataType, UnknownType)
	require.Equal(t, udata.Parts[6].userDataType, IgnitionType)

	// The last part is a cloud-config, but the content-type is set to an unknown type.
	// We try to parse types we don't directly handle, in the hopes they actually contain
	// valid user-data. This adds some tolerance for misconfigured content-types.
	require.Equal(t, udata.Parts[7].userDataType, CloudConfigType)
	require.Equal(t, udata.Parts[7].cloudConfig.Hostname, "undercover")
}

func getTestEnv() *Environment {
	metadata := datasource.Metadata{}
	return NewEnvironment("./", "./", "./", "", metadata)
}

func TestNewUserDataParsesIgnition(t *testing.T) {
	data, err := os.ReadFile("testdata/ignition_userdata.txt")
	require.NoError(t, err)

	udata, err := NewUserData(string(data), getTestEnv())
	require.NoError(t, err)
	require.Equal(t, 1, len(udata.Parts))
	require.Equal(t, udata.Parts[0].userDataType, IgnitionType)
}

func TestNewUserDataParsesCloudConfig(t *testing.T) {
	data, err := os.ReadFile("testdata/cloudconfig_userdata.txt")
	require.NoError(t, err)

	udata, err := NewUserData(string(data), getTestEnv())
	require.NoError(t, err)
	require.Equal(t, 1, len(udata.Parts))
	require.Equal(t, udata.Parts[0].userDataType, CloudConfigType)
	require.NotNil(t, udata.Parts[0].cloudConfig)
}

func TestNewUserDataParsesScript(t *testing.T) {
	data, err := os.ReadFile("testdata/script_userdata.txt")
	require.NoError(t, err)

	udata, err := NewUserData(string(data), getTestEnv())
	require.NoError(t, err)
	require.Equal(t, 1, len(udata.Parts))
	require.Equal(t, udata.Parts[0].userDataType, ScriptType)
	require.NotNil(t, udata.Parts[0].script)
}

func TestNewUserDataParsesUnknown(t *testing.T) {
	data, err := os.ReadFile("testdata/unknown_userdata.txt")
	require.NoError(t, err)

	udata, err := NewUserData(string(data), getTestEnv())
	require.NoError(t, err)
	require.Equal(t, 1, len(udata.Parts))
	require.Equal(t, udata.Parts[0].userDataType, UnknownType)
}

// A cloud-config part may be shorter than the "#cloud-config" header, since the
// type comes from the Content-Type of the part. It must not affect other parts.
func TestParseMultipartMimeShortCloudConfig(t *testing.T) {
	for _, body := range []string{"", "{}\n", "hostname: a"} {
		t.Run(body, func(t *testing.T) {
			payload := "Content-Type: multipart/mixed; boundary=\"B\"\r\n" +
				"MIME-Version: 1.0\r\n\r\n" +
				"--B\r\nContent-Type: text/cloud-config\r\n\r\n" +
				"ssh_authorized_keys:\n  - test key\n" +
				"\r\n--B\r\nContent-Type: text/cloud-config\r\n\r\n" +
				body +
				"\r\n--B--\r\n"

			udata, err := NewUserData(payload, getTestEnv())
			require.NoError(t, err)
			require.Equal(t, 2, len(udata.Parts))
			require.Equal(t, CloudConfigType, udata.Parts[1].userDataType)
			require.Equal(t, "#cloud-config\n\n"+body, udata.Parts[1].contents)
			require.Equal(t, []string{"test key"}, udata.FindSSHKeys(nil))
		})
	}
}
