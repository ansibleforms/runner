package ansible

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// injected is what a controller sends for two files, one naming the other, a variable of the
// playbook's environment and an extra var naming a file, deep.
const injected = `{
  "mask": ["s3cret-value"],
  "inject": {
    "vars": {"kube": {"files": [{"$parts": [{"file": "0/conf"}]}], "port": 6443, "tpl": "{{ x }}"}},
    "env": {"KUBE_CONF": {"$parts": ["file:", {"file": "0/conf"}]}, "KUBE_TOKEN": "s3cret-value", "ANSIBLE_SSH_CONTROL_PATH_DIR": "/theirs"},
    "files": [
      {"name": "0/conf", "content": {"$parts": ["ca=", {"file": "0/ca"}, "\n"]}},
      {"name": "0/ca", "content": "CERT {{ stays }}"}
    ]
  }
}`

// readSecrets reads a job's secrets as the job command does.
//
// Args:
//
//	t: the test.
//	raw: their JSON.
//
// Returns:
//
//	The secrets.
func readSecrets(t *testing.T, raw string) Secrets {
	t.Helper()
	var sec Secrets
	if err := json.Unmarshal([]byte(raw), &sec); err != nil {
		t.Fatal(err)
	}
	return sec
}

// TestMakeInjections checks the files: private, in the job's folder, named by the runner, a file
// naming one written after it ; their paths in the extra vars, however deep, and in the environment.
func TestMakeInjections(t *testing.T) {
	jobDir := t.TempDir()
	vars, env, err := makeInjections(readSecrets(t, injected).Inject, jobDir)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(jobDir, "credentials")
	conf, ca := filepath.Join(dir, "file_0"), filepath.Join(dir, "file_1")
	if env["KUBE_CONF"] != "file:"+conf || env["KUBE_TOKEN"] != "s3cret-value" {
		t.Errorf("environment %v", env)
	}
	kube := vars["kube"].(map[string]any)
	if kube["files"].([]any)[0] != conf || kube["port"] != 6443.0 || kube["tpl"] != "{{ x }}" {
		t.Errorf("extra vars %v", vars)
	}
	for file, want := range map[string]string{conf: "ca=" + ca + "\n", ca: "CERT {{ stays }}"} {
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Errorf("%s: %q %v", file, got, err)
		}
		if st, err := os.Stat(file); err != nil || st.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v %v", file, st, err)
		}
	}
	if st, err := os.Stat(dir); err != nil || st.Mode().Perm() != 0o700 {
		t.Errorf("the folder: %v %v", st, err)
	}
	// none, and none with a file: nothing is written
	empty := t.TempDir()
	for _, in := range []*Inject{nil, {Env: map[string]any{"A": "b"}}} {
		if _, _, err := makeInjections(in, empty); err != nil {
			t.Error(err)
		}
	}
	if left, _ := os.ReadDir(empty); len(left) != 0 {
		t.Errorf("written: %v", left)
	}
}

// TestMakeInjectionsFails checks a folder that cannot be made, and a file that cannot be written.
func TestMakeInjectionsFails(t *testing.T) {
	in := &Inject{Files: []InjectFile{{Name: "0/template", Content: "x"}}}
	file := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(file, nil, 0o600)
	if _, _, err := makeInjections(in, file); err == nil {
		t.Error("a folder that cannot be made")
	}
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "credentials", "file_0"), 0o700)
	if _, _, err := makeInjections(in, dir); err == nil {
		t.Error("a file that cannot be written")
	}
}

// TestRunInjections checks a run with them: its playbook gets the environment, never over the run's
// own, and the extra vars, a template in them unsafe ; its secrets are masked and its files gone
// with it, when it is aborted too.
func TestRunInjections(t *testing.T) {
	dir := setup(t, "inject")
	// the runner's own container sets one too: the credential's wins
	t.Setenv("KUBE_TOKEN", "the container's")
	io := &fakeIO{}
	j := job(dir, map[string]any{"__playbook__": "p"})
	Run(j, readSecrets(t, injected), io)
	out := io.text()
	for _, want := range []string{"token: s3cret-value", "conf: ca=", "ca: CERT {{ stays }}", `"port":6443`, `"tpl":{"__ansible_unsafe":"{{ x }}"}`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "cp: /theirs") || io.end.status != "success" {
		t.Errorf("end %+v\n%s", io.end, out)
	}
	if masked := j.Mask.Text("the s3cret-value"); strings.Contains(masked, "s3cret") {
		t.Errorf("not masked: %s", masked)
	}
	dir = setup(t, "wait")
	io = &fakeIO{abortAfterStart: true}
	Run(job(dir, map[string]any{"__playbook__": "p"}), readSecrets(t, injected), io)
	if left, _ := filepath.Glob(filepath.Join(tempDir(), "af_job_42_*")); io.end.status != "aborted" || len(left) != 0 {
		t.Errorf("aborted: %+v, left %v", io.end, left)
	}
}

// TestRunInjectionsFail checks a job whose credential files cannot be written: it ends with the
// reason, its playbook never started.
func TestRunInjectionsFail(t *testing.T) {
	dir := setup(t, "success")
	was := prepareInjections
	prepareInjections = func(*Inject, string) (map[string]any, map[string]string, error) {
		return nil, nil, errors.New("no space left")
	}
	t.Cleanup(func() { prepareInjections = was })
	io := &fakeIO{}
	Run(job(dir, map[string]any{"__playbook__": "p"}), Secrets{}, io)
	if io.end.message != "[ERROR]: Playbook failed: the files of its credentials cannot be written: no space left" || io.end.status != "failed" || io.started != 0 {
		t.Errorf("end %+v", io.end)
	}
}
