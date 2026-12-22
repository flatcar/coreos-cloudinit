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
	"path"
	"testing"

	"github.com/flatcar/coreos-cloudinit/config"

	"github.com/stretchr/testify/require"
)

func TestPrepWorkspaceScriptsDirMode(t *testing.T) {
	workspace := path.Join(t.TempDir(), "workspace")

	require.NoError(t, PrepWorkspace(workspace))

	fi, err := os.Stat(path.Join(workspace, "scripts"))
	require.NoError(t, err)
	require.True(t, fi.IsDir())
	require.Equal(t, "-rwx------", fi.Mode().Perm().String())
}

func TestPrepWorkspaceRestrictsExistingScriptsDir(t *testing.T) {
	workspace := t.TempDir()
	scripts := path.Join(workspace, "scripts")

	// State left behind by a version that created the directory with 0755.
	require.NoError(t, os.Mkdir(scripts, 0755))
	require.NoError(t, os.Chmod(scripts, 0755))

	require.NoError(t, PrepWorkspace(workspace))

	fi, err := os.Stat(scripts)
	require.NoError(t, err)
	require.Equal(t, "-rwx------", fi.Mode().Perm().String())
}

func TestPersistScriptInWorkspaceMode(t *testing.T) {
	workspace := t.TempDir()
	contents := "#!/bin/bash\necho test\n"

	require.NoError(t, PrepWorkspace(workspace))

	scriptPath, err := PersistScriptInWorkspace(config.Script(contents), workspace)
	require.NoError(t, err)
	require.Equal(t, path.Join(workspace, "scripts"), path.Dir(scriptPath))

	fi, err := os.Stat(scriptPath)
	require.NoError(t, err)
	require.Equal(t, "-rwx------", fi.Mode().Perm().String())

	data, err := os.ReadFile(scriptPath)
	require.NoError(t, err)
	require.Equal(t, contents, string(data))
}
