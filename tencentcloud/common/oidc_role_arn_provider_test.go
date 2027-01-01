package common

import (
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDefaultTkeOIDCRoleArnProviderUsesCurrentRegion(t *testing.T) {
	tokenFile, err := ioutil.TempFile("", "oidc-token")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tokenFile.Name())
	if _, err := tokenFile.WriteString("test-token"); err != nil {
		t.Fatal(err)
	}
	if err := tokenFile.Close(); err != nil {
		t.Fatal(err)
	}

	tccliSetEnv(t, "TKE_REGION", "ap-seoul")
	tccliSetEnv(t, "TKE_PROVIDER_ID", "provider")
	tccliSetEnv(t, "TKE_WEB_IDENTITY_TOKEN_FILE", tokenFile.Name())
	tccliSetEnv(t, "TKE_ROLE_ARN", "role")

	oldClient := DefaultHttpClient
	defer func() { DefaultHttpClient = oldClient }()
	var gotRegions []string
	DefaultHttpClient = &http.Client{Transport: roleArnRoundTripper(func(request *http.Request) (*http.Response, error) {
		gotRegions = append(gotRegions, request.Header.Get("X-TC-Region"))
		body := `{"Response":{"Credentials":{"Token":"token","TmpSecretId":"id","TmpSecretKey":"key"},"ExpiredTime":` +
			strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10) + `,"RequestId":"request"}}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Status:     "200 OK",
			Header:     make(http.Header),
			Body:       ioutil.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})}

	provider, err := DefaultTkeOIDCRoleArnProvider()
	if err != nil {
		t.Fatal(err)
	}
	provider.Endpoint = "sts.test"
	if _, err := provider.GetCredential(); err != nil {
		t.Fatal(err)
	}
	if len(gotRegions) != 1 || gotRegions[0] != "ap-seoul" {
		t.Fatalf("initial outbound regions = %v, want [ap-seoul]", gotRegions)
	}

	tccliSetEnv(t, "TKE_REGION", "ap-tokyo")
	if _, err := provider.GetCredential(); err != nil {
		t.Fatal(err)
	}
	if len(gotRegions) != 2 || gotRegions[1] != "ap-tokyo" {
		t.Fatalf("outbound regions after refresh = %v, want [ap-seoul ap-tokyo]", gotRegions)
	}
}
