package httpclient

import (
	"bytes"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

const (
	BASE_URL     = "http://httpbin.org/"
	GET_URL      = BASE_URL + "get"
	POST_URL     = BASE_URL + "post"
	REDIRECT_URL = BASE_URL + "redirect-to?url=http://example.com"
)

var (
	params = map[string]interface{}{
		"string": "one",
		"int":    2,
		"number": 3.14,
		"bool":   true,
		"list":   []string{"one", "two", "three"},
		"empty":  []int{},
	}
)

func TestURLWithParams(test *testing.T) {
	test.Log(URLWithParams(GET_URL, params))
}

func TestURLWithPathParams(test *testing.T) {
	test.Log(URLWithPathParams(GET_URL, "another", nil))
	test.Log(URLWithPathParams(GET_URL+"/", "another", nil))
}

func TestGet(test *testing.T) {
	resp, err := Get(GET_URL, nil)
	if err != nil {
		test.Error(err)
	} else {
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		test.Log(string(body))
	}
}

func TestGetWithParams(test *testing.T) {
	resp, err := Get(GET_URL, params)
	if err != nil {
		test.Error(err)
	} else {
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		test.Log(string(body))
	}
}

func TestPostWithParams(test *testing.T) {

	resp, err := Post(POST_URL, params)
	if err != nil {
		test.Error(err)
	} else {
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		test.Log(string(body))
	}
}

func TestGetJSON(test *testing.T) {
	resp, err := Get(GET_URL, params)
	if err != nil {
		test.Error(err)
	} else {
		test.Log(resp.Json().Map())
	}
}

func TestClient(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	req := client.Request("GET", "get", nil, nil)
	resp, err := client.Do(req)
	test.Log(err, string(resp.Content()))

	req = client.Request("POST", "post", bytes.NewBuffer([]byte("the body")), nil)
	resp, err = client.Do(req)
	test.Log(err, string(resp.Content()))
}

func TestClientGet(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.Get("get", nil, nil)
	test.Log(err, string(resp.Content()))
}

func TestClientPost(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	data := bytes.NewBuffer([]byte("the body"))

	resp, err := client.Post("post", data, map[string]string{"Content-Type": "text/plain", "Content-Disposition": "attachment;filename=test.txt", "Content-Length": strconv.Itoa(data.Len())})
	test.Log(err, string(resp.Content()))
}

func TestClientUpload(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	data := []byte("the quick brown fox")

	resp, err := client.UploadFile("POST", "post", "file", "testfile.txt", data, map[string]string{
		"description": "testing file upload",
	}, nil)
	test.Log(err, string(resp.Content()))
}

func TestClientGetRedirect(test *testing.T) {
	client := NewHttpClient(REDIRECT_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.Get("", nil, nil)
	test.Log(err, string(resp.Content()))
}

func TestClientHeadRedirect(test *testing.T) {
	client := NewHttpClient(REDIRECT_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.Head("", nil, nil)
	location := "<no-location>"
	if resp != nil {
		location = resp.Header.Get("Location")
	}
	test.Log(err, location)
}

func TestRetryAfter(test *testing.T) {
	response := HttpResponse{http.Response{
		Status:        "503 Try Again",
		StatusCode:    503,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        http.Header{},
		ContentLength: 0,
	}}

	response.Header.Set("Retry-After", "42")
	response.Header.Set("X-Extended-Error", "Retry")

	err := response.ResponseError()
	test.Logf("%v\n", err)

	herr, ok := err.(HttpError)
	if !ok {
		test.Fail()
	}

	if herr.Code != 503 {
		test.Fail()
	}

	if herr.RetryAfter == 0 {
		test.Fail()
	}

	test.Log(herr.Header)
}

func TestContentDisposition(test *testing.T) {
	response := HttpResponse{http.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header: http.Header{
			"Content-Type":        []string{"text/plain"},
			"Content-Disposition": []string{`form-data; name="field2"; filename="example.txt`},
		},
		ContentLength: 100,
	}}

	ctype, name, filename := response.ContentDisposition()
	test.Log("ctype", ctype, "name", name, "filename", filename)
}

func TestSendRequestGet(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.SendRequest(GET, client.Path("get"))
	test.Log(err, string(resp.Content()))
}

func TestSendRequestGetParams(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.SendRequest(GET, client.Path("get"), Params(params))
	test.Log(err, string(resp.Content()))
}

func TestSendRequestPost(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	data := bytes.NewBuffer([]byte("the body"))

	resp, err := client.SendRequest(POST, client.Path("post"), Body(data),
		Header(map[string]string{
			"Content-Type":        "text/plain",
			"Content-Disposition": "attachment;filename=test.txt",
		}))
	test.Log(err, string(resp.Content()))
}

func TestSendRequestJson(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.SendRequest(POST, client.Path("post"), JsonBody(params),
		Header(map[string]string{
			"Content-Type":        "text/plain",
			"Content-Disposition": "attachment;filename=test.txt",
		}))
	test.Log(err, string(resp.Content()))
}

func TestSendRequestNoBase(test *testing.T) {
	client := NewHttpClient("")
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := client.SendRequest(GET, URLString(BASE_URL), client.Path("get"))
	test.Log(err, string(resp.Content()))
}

func TestCheckStatus(test *testing.T) {
	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"
	client.Verbose = true

	resp, err := CheckStatus(client.SendRequest(GET, client.Path("status/555")))
	test.Log(err, string(resp.Content()))
}

func TestLogging(test *testing.T) {
	StartLogging(true, true, true)

	client := NewHttpClient(BASE_URL)
	client.UserAgent = "TestClient 0.1"

	data := bytes.NewBuffer([]byte("the body"))

	resp, err := client.Post("post", data, map[string]string{
		"Content-Type":        "text/plain",
		"Content-Disposition": "attachment;filename=test.txt",
		"Content-Length":      strconv.Itoa(data.Len())})
	test.Log(err, string(resp.Content()))

	StopLogging()
}

func TestHostHeader(t *testing.T) {
	var gotHost string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewHttpClient(srv.URL)
	req := client.Request("GET", "/", nil, map[string]string{"Host": "example.test"})
	if req.Host != "example.test" {
		t.Fatalf("request Host = %q, want %q", req.Host, "example.test")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotHost != "example.test" {
		t.Fatalf("server received Host = %q, want %q", gotHost, "example.test")
	}

	client.Headers["Host"] = "default.test"
	req = client.Request("GET", "/", nil, nil)
	if req.Host != "default.test" {
		t.Fatalf("request Host = %q, want %q", req.Host, "default.test")
	}
	req = client.Request("GET", "/", nil, map[string]string{"host": "override.test"})
	if req.Host != "override.test" {
		t.Fatalf("request Host = %q, want %q", req.Host, "override.test")
	}

	resp, err = client.SendRequest(Header(map[string]string{"Host": "option.test"}))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotHost != "option.test" {
		t.Fatalf("server received Host = %q, want %q", gotHost, "option.test")
	}
}
