package parser

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/drycc/workflow-cli/internal/commands"
	"github.com/drycc/workflow-cli/pkg/testutil"
	"github.com/stretchr/testify/assert"
)

func TestVolumesAddOssBackendFlagRegistered(t *testing.T) {
	t.Parallel()

	cmd := NewVolumesCommand(&commands.DryccCmd{})
	add, _, err := cmd.Find([]string{"add"})
	if err != nil {
		t.Fatal(err)
	}
	flag := add.Flags().Lookup("oss-backend")
	if flag == nil {
		t.Fatal("expected --oss-backend flag")
	}
	if flag.DefValue != "" {
		t.Errorf("default = %q, want empty（缺省由 driver 决定）", flag.DefValue)
	}
}

// 以下用例串行执行：parser 的 app/limit 是包级共享变量，并行 Execute 会互相覆盖。
func TestVolumesAddOssBackend(t *testing.T) {
	cf, server, err := testutil.NewTestServerAndClient()
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	var requests int
	var body map[string]any
	server.Mux.HandleFunc("/v2/apps/example-go/volumes/", func(w http.ResponseWriter, r *http.Request) {
		requests++
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		testutil.SetHeaders(w)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("{}"))
	})

	baseArgs := []string{"add", "myvolume", "500G", "--app=example-go",
		"--type=oss", "--oss-server=https://play.min.io", "--oss-bucket=builds",
		"--oss-access-key=AK", "--oss-secret-key=SK"}

	execute := func(t *testing.T, extra ...string) error {
		t.Helper()
		var b bytes.Buffer
		cmdr := &commands.DryccCmd{WOut: &b, ConfigFile: cf}
		cmd := NewVolumesCommand(cmdr)
		cmd.SetArgs(append(baseArgs, extra...))
		return cmd.Execute()
	}
	ossParameters := func(t *testing.T) map[string]any {
		t.Helper()
		parameters, ok := body["parameters"].(map[string]any)
		if !ok {
			t.Fatalf("body 缺 parameters: %v", body)
		}
		oss, ok := parameters["oss"].(map[string]any)
		if !ok {
			t.Fatalf("parameters 缺 oss: %v", parameters)
		}
		return oss
	}

	t.Run("explicit geesefs", func(t *testing.T) {
		assert.NoError(t, execute(t, "--oss-backend=geesefs"))
		assert.Equal(t, "geesefs", ossParameters(t)["backend"])
	})

	t.Run("default omits backend", func(t *testing.T) {
		assert.NoError(t, execute(t))
		_, exists := ossParameters(t)["backend"]
		assert.False(t, exists, "缺省不应写 backend 键（由 driver 默认 mountpoint）")
	})

	t.Run("invalid backend rejected", func(t *testing.T) {
		before := requests
		err := execute(t, "--oss-backend=s3fs")
		assert.ErrorContains(t, err, "mountpoint")
		assert.ErrorContains(t, err, "geesefs")
		assert.Equal(t, before, requests, "非法值不应发出 HTTP 请求")
	})

	t.Run("backend requires oss type", func(t *testing.T) {
		before := requests
		var b bytes.Buffer
		cmdr := &commands.DryccCmd{WOut: &b, ConfigFile: cf}
		cmd := NewVolumesCommand(cmdr)
		cmd.SetArgs([]string{"add", "myvolume", "500G", "--app=example-go",
			"--type=csi", "--oss-backend=geesefs"})
		assert.ErrorContains(t, cmd.Execute(), "--type=oss")
		assert.Equal(t, before, requests)
	})
}
