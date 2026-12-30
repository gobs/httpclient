package httpclient

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// newTestServer returns the X-Who header, for / and for /redirect
func newTestServer(test *testing.T) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		fmt.Fprint(w, r.Header.Get("X-Who"))
	}))
	test.Cleanup(server.Close)
	return server
}

func checkWho(test *testing.T, client *HttpClient, path, want string) {
	test.Helper()

	resp, err := client.SendRequest(GET, Path(path))
	if err != nil {
		test.Error(err)
		return
	}
	if got := string(resp.Content()); got != want {
		test.Errorf("%v: got %q, want %q", path, got, want)
	}
}

func TestCloneRedirect(test *testing.T) {
	client := NewHttpClient(newTestServer(test).URL)
	client.Headers["X-Who"] = "original"

	clone := client.Clone()
	clone.Headers["X-Who"] = "clone"

	checkWho(test, clone, "/redirect", "clone")
	checkWho(test, client, "/redirect", "original")

	clone.FollowRedirects = false
	checkWho(test, client, "/redirect", "original")
}

func TestCloneSettings(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	transport := client.GetTransport()
	timeout := client.GetTimeout()

	clone := client.Clone()
	if clone.GetTransport() != transport {
		test.Error("the clone should share the transport")
	}

	clone.SetTimeout(time.Second)
	clone.AllowInsecure(true)
	clone.StartLogging(false, false, false)

	if client.GetTimeout() != timeout || client.GetTransport() != transport {
		test.Error("the original client has changed")
	}
	if t := transport.(*http.Transport); t.TLSClientConfig != nil && t.TLSClientConfig.InsecureSkipVerify {
		test.Error("the original transport is now insecure")
	}

	// the logging transport is also shared
	logged := clone.Clone()
	logged.StartLogging(true, true, true)
	logged.StopLogging()
	if ltr, ok := clone.GetTransport().(*LoggingTransport); !ok {
		test.Error("logging should still be enabled")
	} else if _, ok := ltr.t.(*http.Transport); !ok {
		test.Errorf("unexpected transport %T", ltr.t)
	}
}

// Run with -race
func TestCloneConcurrent(test *testing.T) {
	client := NewHttpClient(newTestServer(test).URL)
	client.Headers["X-Who"] = "original"

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		clone := client.Clone()

		wg.Add(1)
		go func(who string) {
			defer wg.Done()

			clone.Headers["X-Who"] = who
			clone.SetTimeout(5 * time.Second)
			checkWho(test, clone, "/redirect", who)
		}(fmt.Sprintf("clone%d", i))
	}
	checkWho(test, client, "/redirect", "original")
	wg.Wait()
}

func TestStartLoggingOptions(test *testing.T) {
	client := NewHttpClient(BASE_URL)

	for i := 0; i < 2; i++ { // the second time it updates the existing transport
		client.StartLogging(false, true, false)

		ltr := client.GetTransport().(*LoggingTransport)
		if ltr.requestBody || !ltr.responseBody || ltr.timing {
			test.Errorf("unexpected options: %+v", ltr)
		}
	}
}
