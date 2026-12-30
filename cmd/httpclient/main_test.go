package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The test binary runs the real command if this is set
const runMain = "HTTPCLIENT_TEST_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		os.Args = os.Args[:1]
		main()
		return
	}
	os.Exit(m.Run())
}

// Results and settings of concurrent requests should not overlap
func TestConcurrentRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.URL.Path+r.Header.Get("X-Who"))
	}))
	defer server.Close()

	script := `base ` + server.URL + `
set print 0
header X-Who -main
function fetch {
  header X-Who -$1
  get /$1
  sleep 20ms
  echo CHECK /$1-$1 $body
}
go --start 5
foreach (a b c d e f g h i j) {
  go fetch $item
}
go --wait
get /end
echo CHECK /end-main $body
exit
`
	cmd := exec.Command(os.Args[0])
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), runMain+"=1", "HOME="+cmd.Dir)
	cmd.Stdin = strings.NewReader(script)

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	checked := 0
	for _, line := range strings.Split(string(out), "\n") {
		_, line, ok := strings.Cut(line, "CHECK ")
		if !ok || strings.Contains(line, "$") { // the prompt can echo the script
			continue
		}
		checked++
		if parts := strings.Fields(line); len(parts) != 2 || parts[0] != parts[1] {
			t.Errorf("unexpected result: %q", line)
		}
	}
	if checked != 11 {
		t.Errorf("got %d results, want 11\n%s", checked, out)
	}
}
