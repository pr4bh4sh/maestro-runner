package device

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The tests that change a device touch none unless MAESTRO_TEST_DEVICE names
// one, and then only that one. They run in a second test process, with an adb
// on PATH that lists two attached devices and records how it is called.
func TestDeviceTestsUseOnlyTheNamedDevice(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the fake adb is a shell script")
	}
	run := func(t *testing.T, serial, which string) []string {
		t.Helper()
		dir := t.TempDir()
		calls := filepath.Join(dir, "calls")
		script := "#!/bin/sh\necho \"$*\" >> '" + calls + "'\n" +
			"case \"$*\" in\n" +
			"devices) printf 'List of devices attached\\nPHONE\\tdevice\\nNAMED\\tdevice\\n';;\n" +
			"*get-state) echo device;;\n" +
			"*) echo hello;;\nesac\n"
		if err := os.WriteFile(filepath.Join(dir, "adb"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], which)
		cmd.Env = append(os.Environ(), "PATH="+dir+":/usr/bin:/bin", testDeviceEnv+"="+serial)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		data, err := os.ReadFile(calls)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' })
	}

	t.Run("none named", func(t *testing.T) {
		// The whole package, so that a new device test is covered too. Left
		// out are this test and the one that asks for a serial no device has.
		for _, c := range run(t, "", "-test.skip=^(TestDeviceTestsUseOnlyTheNamedDevice|TestAndroidDevice_New_InvalidSerial)$") {
			t.Errorf("adb %s", c)
		}
	})

	t.Run("one named", func(t *testing.T) {
		calls := run(t, "NAMED", "-test.run=^(TestFirstAvailable_Real|TestListDevices_Real|TestAndroidDevice_(New|Shell|Forward|RemoveAllForwards))$")
		if len(calls) < 5 {
			t.Fatalf("adb was called only for %q: did the tests run?", calls)
		}
		for _, c := range calls {
			if c != "devices" && !strings.HasPrefix(c, "-s NAMED ") {
				t.Errorf("adb %s", c)
			}
		}
	})
}
