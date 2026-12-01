package webui

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/forkbombeu/eudi-conformance-evidence/pkg/credoffer"
	"github.com/forkbombeu/eudi-conformance-evidence/pkg/presentation"
)

func TestRuntimeBrandAssetsMatchCanonicalSources(t *testing.T) {
	tests := []struct{ runtime, source string }{
		{"static/style.css", "../../brand/style.css"},
		{"static/credimi_logo.svg", "../../brand/logos/credimi_logo.svg"},
		{"static/credimi_logo_negative.svg", "../../brand/logos/credimi_logo_negative.svg"},
		{"static/credimi_logo-transp.svg", "../../brand/logos/credimi_logo-transp.svg"},
		{"static/credimi_logo-transp_white.svg", "../../brand/logos/credimi_logo-transp_white.svg"},
		{"static/fonts/InterVariable.ttf", "../../brand/fonts/InterVariable.ttf"},
		{"static/fonts/SourceCodeProVariable.ttf", "../../brand/fonts/SourceCodeProVariable.ttf"},
	}
	for _, test := range tests {
		runtime, err := os.ReadFile(test.runtime)
		if err != nil {
			t.Fatal(err)
		}
		source, err := os.ReadFile(test.source)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(runtime, source) {
			t.Fatalf("%s differs from %s", test.runtime, test.source)
		}
	}
}

func TestIndexAndStaticAssets(t *testing.T) {
	handler := NewHandler(http.DefaultClient)

	index := httptest.NewRecorder()
	handler.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "/", nil))
	if index.Code != http.StatusOK {
		t.Fatalf("index status = %d", index.Code)
	}
	if !strings.Contains(index.Body.String(), "EUDI issuer/verifier metadata extractor") {
		t.Fatal("index did not contain extractor launcher")
	}
	if strings.Contains(index.Body.String(), `class="card`) ||
		strings.Count(index.Body.String(), `class="extractor-form"`) != 2 {
		t.Fatal("index did not contain two uncarded extractor forms")
	}
	if !strings.Contains(index.Body.String(), `role="tablist" aria-label="Extractor type"`) ||
		!strings.Contains(index.Body.String(), `id="issuer-tab"`) ||
		!strings.Contains(index.Body.String(), `id="verifier-tab"`) ||
		!strings.Contains(index.Body.String(), `id="issuer-panel" role="tabpanel"`) ||
		!strings.Contains(index.Body.String(), `id="verifier-panel" role="tabpanel"`) {
		t.Fatal("index did not contain accessible issuer and verifier tabs")
	}
	if strings.Contains(index.Body.String(), `class="badge`) {
		t.Fatal("index contained extractor tags")
	}
	if strings.Contains(index.Body.String(), "Issuer and authorization metadata") ||
		strings.Contains(index.Body.String(), "Presentation request metadata") ||
		strings.Contains(index.Body.String(), `class="form-row"`) {
		t.Fatal("index did not contain title-free vertical extractor forms")
	}
	if !strings.Contains(index.Body.String(), `href="/static/credimi_logo.svg"`) {
		t.Fatal("index did not contain the Credimi favicon")
	}
	if !strings.Contains(index.Body.String(), `<a class="topbar-brand" href="/"><img class="topbar-logo" src="/static/credimi_logo.svg" alt="Credimi" width="32" height="32"><span class="topbar-project-title">EUDI Conformance Evidence</span></a>`) {
		t.Fatal("index topbar did not link the Credimi mark and product name to the homepage")
	}
	if !strings.Contains(index.Body.String(), `href="https://github.com/ForkbombEu/eudi-conformance-evidence"`) ||
		!strings.Contains(index.Body.String(), `target="_blank"`) ||
		!strings.Contains(index.Body.String(), `rel="noopener noreferrer"`) {
		t.Fatal("index did not contain the GitHub README help link")
	}
	if strings.Count(index.Body.String(), "This app is part of <strong>Credimi Extras</strong>. Automate all your EUDI testing with") != 2 ||
		!strings.Contains(index.Body.String(), `<a href="https://credimi.io" target="_blank" rel="noopener">Credimi</a>`) ||
		!strings.Contains(index.Body.String(), `src="/static/credimi_logo-transp_white.svg" alt="Credimi"`) {
		t.Fatal("index did not contain both Credimi Extras banner strips")
	}
	if !strings.Contains(index.Body.String(), `<div class="footer-sub-bar">Proudly developed by <a href="https://forkbomb.solutions/" target="_blank" rel="noopener">ForkBomb BV</a></div>`) {
		t.Fatal("index footer did not contain the linked ForkBomb sub-bar")
	}
	if !strings.Contains(index.Body.String(), `href="/docs"`) {
		t.Fatal("index did not contain the API documentation link")
	}
	if !strings.Contains(index.Body.String(), `href="/openapi.yaml"`) {
		t.Fatal("index did not contain the OpenAPI link")
	}

	docs := httptest.NewRecorder()
	handler.ServeHTTP(docs, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if docs.Code != http.StatusOK || !strings.Contains(docs.Body.String(), "<elements-api") || !strings.Contains(docs.Body.String(), `apiDescriptionUrl="/openapi.yaml"`) {
		t.Fatalf("docs = %d %q", docs.Code, docs.Body.String())
	}
	if !strings.Contains(docs.Body.String(), `href="/static/credimi_logo.svg"`) {
		t.Fatal("docs did not contain the same-origin favicon")
	}
	if !strings.Contains(docs.Body.String(), `href="/static/style.css"`) {
		t.Fatal("docs did not load the Credimi brand stylesheet")
	}
	if strings.Count(docs.Body.String(), "This app is part of <strong>Credimi Extras</strong>. Automate all your EUDI testing with") != 2 ||
		!strings.Contains(docs.Body.String(), `class="topbar"`) ||
		!strings.Contains(docs.Body.String(), `class="hero-band"`) ||
		!strings.Contains(docs.Body.String(), `class="footer-sub-bar"`) {
		t.Fatal("docs did not carry the Credimi Extras page chrome")
	}
	docsCSP := docs.Header().Get("Content-Security-Policy")
	if !strings.Contains(docsCSP, "https://unpkg.com") || !strings.Contains(docsCSP, "'unsafe-inline'") {
		t.Fatal("docs CSP did not allow the Stoplight assets and component styles")
	}

	indexCSP := index.Header().Get("Content-Security-Policy")
	if strings.Contains(indexCSP, "'unsafe-inline'") {
		t.Fatal("index CSP unexpectedly allowed inline styles")
	}

	openAPI := httptest.NewRecorder()
	handler.ServeHTTP(openAPI, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
	if openAPI.Code != http.StatusOK || !strings.Contains(openAPI.Header().Get("Content-Type"), "application/yaml") || !strings.Contains(openAPI.Body.String(), "openapi: 3.1.0") || !strings.Contains(openAPI.Body.String(), "  /extract:") {
		t.Fatalf("OpenAPI = %d %q %q", openAPI.Code, openAPI.Header().Get("Content-Type"), openAPI.Body.String())
	}

	favicon := httptest.NewRecorder()
	handler.ServeHTTP(favicon, httptest.NewRequest(http.MethodGet, "/static/credimi_logo.svg", nil))
	if favicon.Code != http.StatusOK || !strings.Contains(favicon.Body.String(), "<svg") {
		t.Fatalf("favicon = %d %q", favicon.Code, favicon.Body.String())
	}

	stylesheet := httptest.NewRecorder()
	handler.ServeHTTP(stylesheet, httptest.NewRequest(http.MethodGet, "/static/app.css", nil))
	if stylesheet.Code != http.StatusOK {
		t.Fatalf("stylesheet status = %d", stylesheet.Code)
	}
	if !strings.Contains(stylesheet.Body.String(), "--brand-primary") {
		t.Fatal("stylesheet did not contain design tokens")
	}

	sharedStylesheet := httptest.NewRecorder()
	handler.ServeHTTP(sharedStylesheet, httptest.NewRequest(http.MethodGet, "/static/style.css", nil))
	if sharedStylesheet.Code != http.StatusOK || !strings.Contains(sharedStylesheet.Body.String(), ".topbar") {
		t.Fatal("shared stylesheet was not served")
	}

	negativeLogo := httptest.NewRecorder()
	handler.ServeHTTP(negativeLogo, httptest.NewRequest(http.MethodGet, "/static/credimi_logo_negative.svg", nil))
	if negativeLogo.Code != http.StatusOK || !strings.Contains(negativeLogo.Body.String(), "<svg") {
		t.Fatal("negative Credimi logo was not served")
	}

	for _, wordmark := range []string{"/static/credimi_logo-transp.svg", "/static/credimi_logo-transp_white.svg"} {
		served := httptest.NewRecorder()
		handler.ServeHTTP(served, httptest.NewRequest(http.MethodGet, wordmark, nil))
		if served.Code != http.StatusOK || !strings.Contains(served.Body.String(), "<svg") {
			t.Fatalf("%s = %d", wordmark, served.Code)
		}
	}

	script := httptest.NewRecorder()
	handler.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
	if script.Code != http.StatusOK {
		t.Fatalf("script status = %d", script.Code)
	}
	if !strings.Contains(script.Body.String(), "EUDI Evidence") {
		t.Fatal("script did not contain console signature")
	}

	healthz := httptest.NewRecorder()
	handler.ServeHTTP(healthz, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthz.Code != http.StatusOK || healthz.Body.String() != "ok\n" {
		t.Fatalf("healthz = %d %q", healthz.Code, healthz.Body.String())
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing route status = %d", missing.Code)
	}
}

func TestExtractCredentialOffer(t *testing.T) {
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-credential-issuer":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"credential_issuer":%q,"credential_endpoint":%q}`, serverURL(r), serverURL(r)+"/credential")
		case "/.well-known/oauth-authorization-server":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":%q}`, serverURL(r), serverURL(r)+"/authorize")
		default:
			http.NotFound(w, r)
		}
	}))
	defer issuer.Close()

	offer := fmt.Sprintf(`{"credential_issuer":%q}`, issuer.URL)
	input := "openid-credential-offer://?credential_offer=" + url.QueryEscape(offer)
	response := postExtraction(t, issuer.Client(), "issuer-metadata", input)
	assertResultContains(t, response, "credential_endpoint")
	assertResultContains(t, response, `class="result-output-section"`)
	body := response.Body.String()
	if strings.Count(body, `class="result-output-section"`) != 3 {
		t.Fatalf("expected three open result output sections: %s", body)
	}
	issuerIndex := strings.Index(body, "Credential issuer metadata")
	authorizationIndex := strings.Index(body, "Authorization server metadata")
	detailsIndex := strings.Index(body, "Resolution details")
	if issuerIndex < 0 || authorizationIndex < 0 || detailsIndex < 0 || issuerIndex > authorizationIndex || authorizationIndex > detailsIndex {
		t.Fatalf("metadata result order was not issuer, authorization server, resolution details: %s", body)
	}
	if strings.Count(body, `aria-label="Copy to clipboard"`) != 3 ||
		!strings.Contains(body, `id="issuer-metadata-output" tabindex="0"`) ||
		!strings.Contains(body, `id="authorization-server-output" tabindex="0"`) ||
		!strings.Contains(body, `id="issuer-resolution-details-output" tabindex="0"`) ||
		strings.Count(body, `<pre class="shiki catppuccin-frappe p-4 w-full min-h-0 grow h-full overflow-auto code-display-scroller scrollbar-on-dark text-sm transition-all max-h-[350px]"`) != 3 {
		t.Fatal("issuer extraction did not contain icon-only copy controls and Credimi code output")
	}
	assertResultContains(t, response, "authorization_endpoint")
}

func TestExtractCredimiCredential(t *testing.T) {
	var mock *httptest.Server
	mock = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/credential/deeplink":
			if r.URL.Query().Get("id") != "/org/integration/credential" {
				t.Errorf("credential id = %q", r.URL.Query().Get("id"))
			}
			offer := fmt.Sprintf(`{"credential_issuer":%q}`, mock.URL)
			_, _ = fmt.Fprint(w, "openid-credential-offer://?credential_offer="+url.QueryEscape(offer))
		case "/.well-known/openid-credential-issuer":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"credential_issuer":%q,"credential_endpoint":%q}`, mock.URL, mock.URL+"/credential")
		case "/.well-known/oauth-authorization-server":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"issuer":%q,"token_endpoint":%q}`, mock.URL, mock.URL+"/token")
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()

	input := mock.URL + "/hub/credentials/org/integration/credential"
	response := postExtraction(t, mock.Client(), "issuer-metadata", input)
	assertResultContains(t, response, "credential_endpoint")
	assertResultContains(t, response, "token_endpoint")
}

func TestExtractPresentationRequest(t *testing.T) {
	input := `{"client_id":"verifier","dcql_query":{"credentials":[{"id":"pid"}]}}`
	response := postExtraction(t, http.DefaultClient, "presentation-metadata", input)
	assertResultContains(t, response, "pid")
	assertResultContains(t, response, `data-copy-target="presentation-output"`)
	assertResultContains(t, response, `class="result-output-section"`)
	assertResultContains(t, response, `data-copy-target="presentation-resolution-details-output"`)
	body := response.Body.String()
	if !strings.Contains(body, `id="issuer-panel" role="tabpanel" aria-labelledby="issuer-tab" hidden`) ||
		strings.Contains(body, `id="verifier-panel" role="tabpanel" aria-labelledby="verifier-tab" hidden`) {
		t.Fatal("presentation extraction did not preserve the verifier tab as active")
	}
}

func TestExtractPresentationRequestURI(t *testing.T) {
	requestObject := compactJWT(t, `{"alg":"none"}`, `{"dcql_query":{"credentials":[{"id":"pid-from-uri"}]}}`)
	requestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, requestObject)
	}))
	defer requestServer.Close()

	input := "openid4vp://authorize?request_uri=" + url.QueryEscape(requestServer.URL)
	response := postExtraction(t, requestServer.Client(), "presentation-metadata", input)
	assertResultContains(t, response, "pid-from-uri")
}

func TestExtractCredimiVerification(t *testing.T) {
	requestObject := compactJWT(t, `{"alg":"none"}`, `{"client_id":"verifier","dcql_query":{"credentials":[{"id":"pid"}]}}`)
	var mock *httptest.Server
	mock = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/verification/deeplink":
			if r.URL.Query().Get("id") != "/org/integration/use-case" {
				t.Errorf("use case id = %q", r.URL.Query().Get("id"))
			}
			_, _ = fmt.Fprint(w, "openid4vp://authorize?request_uri="+url.QueryEscape(mock.URL+"/request.jwt"))
		case "/request.jwt":
			_, _ = fmt.Fprint(w, requestObject)
		default:
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()

	input := mock.URL + "/hub/use_cases_verifications/org/integration/use-case"
	response := postExtraction(t, mock.Client(), "presentation-metadata", input)
	assertResultContains(t, response, "credentials")
	assertResultContains(t, response, "pid")
}

func TestExtractRejectsMissingDCQL(t *testing.T) {
	response := postExtraction(t, http.DefaultClient, "presentation-metadata", `{"client_id":"verifier"}`)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	if !strings.Contains(response.Body.String(), `class="alert alert-destructive alert-floating" role="alert"`) ||
		!strings.Contains(response.Body.String(), "no dcql_query") {
		t.Fatalf("error result did not explain the missing DCQL query in a floating alert: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), `id="presentation-output"`) {
		t.Fatal("failed extraction rendered an empty result output")
	}
}

func TestExtractRejectsInvalidFormInput(t *testing.T) {
	handler := NewHandler(http.DefaultClient)

	invalidForm := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/extract", strings.NewReader("%"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(invalidForm, request)
	if invalidForm.Code != http.StatusBadRequest {
		t.Fatalf("invalid form status = %d", invalidForm.Code)
	}

	missingInput := postExtraction(t, http.DefaultClient, "issuer-metadata", "")
	if missingInput.Code != http.StatusBadRequest {
		t.Fatalf("missing input status = %d", missingInput.Code)
	}

	unknownKind := postExtraction(t, http.DefaultClient, "other", "{}")
	if unknownKind.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown kind status = %d", unknownKind.Code)
	}
	// An unknown kind matches neither tab, so the failure must still surface page-wide.
	if !strings.Contains(unknownKind.Body.String(), `class="alert alert-destructive alert-floating"`) ||
		!strings.Contains(unknownKind.Body.String(), `unknown extraction type`) {
		t.Fatalf("unknown kind error was not shown: %s", unknownKind.Body.String())
	}
}

func TestResolveCredentialOfferNestedURI(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/first":
			next := "openid-credential-offer://?credential_offer_uri=" + url.QueryEscape(server.URL+"/second")
			_, _ = fmt.Fprint(w, next)
		case "/second":
			_, _ = fmt.Fprint(w, `{"credential_issuer":"https://issuer.example"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	input := "openid-credential-offer://?credential_offer_uri=" + url.QueryEscape(server.URL+"/first")
	offer, chain, err := resolveCredentialOffer(server.Client(), input, 0)
	if err != nil {
		t.Fatal(err)
	}
	if string(offer) != `{"credential_issuer":"https://issuer.example"}` {
		t.Fatalf("offer = %s", offer)
	}
	if len(chain) != 2 {
		t.Fatalf("chain length = %d", len(chain))
	}
}

func TestResolveCredentialOfferRejectsMalformedInputs(t *testing.T) {
	cases := []string{
		"not a uri",
		"openid-credential-offer://?credential_offer=%7B",
		"openid-credential-offer://?issuer=missing-offer",
	}
	for _, input := range cases {
		if _, _, err := resolveCredentialOffer(http.DefaultClient, input, 0); err == nil {
			t.Fatalf("resolveCredentialOffer(%q) succeeded", input)
		}
	}
	if _, _, err := resolveCredentialOffer(http.DefaultClient, "openid-credential-offer://?credential_offer_uri=https://example.test", 6); err == nil {
		t.Fatal("resolveCredentialOffer over max depth succeeded")
	}
}

func TestResolvePresentationRequestVariants(t *testing.T) {
	requestJWT := compactJWT(t, `{"alg":"none"}`, `{"dcql_query":{"credentials":[{"id":"nested"}]}}`)
	direct := "openid4vp://authorize?request=" + url.QueryEscape(requestJWT)
	payload, details, err := resolvePresentationRequest(http.DefaultClient, direct)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), "nested") {
		t.Fatalf("payload = %s", payload)
	}
	if details == nil {
		t.Fatal("expected decoded JWT details")
	}

	if _, _, err := resolvePresentationRequest(http.DefaultClient, "openid4vp://authorize"); err == nil {
		t.Fatal("presentation request without request parameters succeeded")
	}
}

func TestFetchPresentationObjectPOSTRetries(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s", r.Method)
		}
		if attempts < 3 {
			http.Error(w, "try again", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/jwt")
		_, _ = fmt.Fprint(w, "header.payload.signature")
	}))
	defer server.Close()

	body, status, contentType, err := fetchPresentationObject(server.Client(), http.MethodPost, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 3 || status != http.StatusOK || contentType != "application/jwt" || string(body) != "header.payload.signature" {
		t.Fatalf("attempts=%d status=%d contentType=%q body=%q", attempts, status, contentType, body)
	}
}

func TestFetchLimitedErrors(t *testing.T) {
	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "failed", http.StatusTeapot)
	}))
	defer errorServer.Close()
	if _, status, _, err := fetchLimited(errorServer.Client(), http.MethodGet, errorServer.URL, nil); err == nil || status != http.StatusTeapot {
		t.Fatalf("HTTP error status=%d err=%v", status, err)
	}

	largeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, maxResponseBytes+1))
	}))
	defer largeServer.Close()
	if _, _, _, err := fetchLimited(largeServer.Client(), http.MethodGet, largeServer.URL, nil); err == nil {
		t.Fatal("large response succeeded")
	}

	if _, _, _, err := fetchLimited(http.DefaultClient, http.MethodGet, "://bad-url", nil); err == nil {
		t.Fatal("bad URL succeeded")
	}
}

func TestParseCredimiHubURL(t *testing.T) {
	base, id, err := parseCredimiHubURL("https://credimi.io/hub/credentials/org/integration/credential", "credentials")
	if err != nil {
		t.Fatal(err)
	}
	if base != "https://credimi.io" || id != "/org/integration/credential" {
		t.Fatalf("base = %q, id = %q", base, id)
	}

	for _, input := range []string{
		"not-url",
		"https://credimi.io/hub/use_cases_verifications/org/integration/use-case",
		"https://credimi.io/hub/credentials/%zz",
		"https://credimi.io/hub/credentials/",
	} {
		if _, _, err := parseCredimiHubURL(input, "credentials"); err == nil {
			t.Fatalf("parseCredimiHubURL(%q) succeeded", input)
		}
	}
}

func TestIsCredimiHubURL(t *testing.T) {
	if !isCredimiHubURL("https://credimi.io/hub/credentials/org/integration/credential", "credentials") {
		t.Fatal("credential URL was not recognized")
	}
	if isCredimiHubURL("https://credimi.io/hub/use_cases_verifications/org/integration/use-case", "credentials") {
		t.Fatal("verification URL was recognized as a credential URL")
	}
}

func TestIsPublicIP(t *testing.T) {
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "::1"} {
		if isPublicIP(net.ParseIP(raw)) {
			t.Errorf("%s unexpectedly considered public", raw)
		}
	}
	if !isPublicIP(net.ParseIP("8.8.8.8")) {
		t.Fatal("public address unexpectedly rejected")
	}
}

func TestJSONHelpers(t *testing.T) {
	dcql, err := findDCQL(json.RawMessage(`{"outer":[{"dcql-query":{"credentials":[{"id":"pid"}]}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(dcql)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), "pid") {
		t.Fatalf("dcql = %s", encoded)
	}

	if value := rawJSONValue(json.RawMessage(`not-json`)); value != "not-json" {
		t.Fatalf("rawJSONValue = %#v", value)
	}

	rendered, err := prettyJSON(map[string]string{"html": "<tag>"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered, "<tag>") {
		t.Fatalf("prettyJSON escaped HTML: %s", rendered)
	}
}

func TestExtractionErrorHelpers(t *testing.T) {
	if err := extractionError(nil); err == nil || err.Error() != "credential extraction failed" {
		t.Fatalf("nil extraction error = %v", err)
	}
	credErr := extractionError(credofferError("credential failed"))
	if credErr == nil || credErr.Error() != "credential failed" {
		t.Fatalf("credential extraction error = %v", credErr)
	}

	if err := presentationError(nil); err == nil || err.Error() != "presentation extraction failed" {
		t.Fatalf("nil presentation error = %v", err)
	}
	presErr := presentationError(presentationExtractionError("presentation failed"))
	if presErr == nil || presErr.Error() != "presentation failed" {
		t.Fatalf("presentation extraction error = %v", presErr)
	}
}

func TestSafeHTTPClientValidation(t *testing.T) {
	client := newSafeHTTPClient(time.Second)
	redirect, err := http.NewRequest(http.MethodGet, "ftp://example.com/file", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(redirect, nil); err == nil {
		t.Fatal("unsupported redirect scheme succeeded")
	}

	if err := validateRemoteURL(&url.URL{Scheme: "https"}); err == nil {
		t.Fatal("remote URL without host succeeded")
	}
	if _, err := safeDialContext(t.Context(), "tcp", "missing-port"); err == nil {
		t.Fatal("safeDialContext without port succeeded")
	}
	if _, err := safeDialContext(t.Context(), "tcp4", "localhost:1"); err == nil {
		t.Fatal("safeDialContext accepted localhost")
	}
}

func TestRunRejectsInvalidFlag(t *testing.T) {
	if err := Run([]string{"-bad"}); err == nil {
		t.Fatal("Run accepted an invalid flag")
	}
}

func postExtraction(t *testing.T, client *http.Client, kind, input string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{"kind": {kind}, "input": {input}}
	request := httptest.NewRequest(http.MethodPost, "/extract", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewHandler(client).ServeHTTP(response, request)
	return response
}

func assertResultContains(t *testing.T, response *httptest.ResponseRecorder, expected string) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), expected) {
		t.Fatalf("result does not contain %q: %s", expected, response.Body.String())
	}
}

func compactJWT(t *testing.T, header, payload string) string {
	t.Helper()
	return base64.RawURLEncoding.EncodeToString([]byte(header)) + "." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + "."
}

func serverURL(r *http.Request) string {
	return "http://" + r.Host
}

func credofferError(message string) *credoffer.ExtractionError {
	err := &credoffer.ExtractionError{}
	err.Error.Message = message
	return err
}

func presentationExtractionError(message string) *presentation.ExtractionError {
	err := &presentation.ExtractionError{}
	err.Error.Message = message
	return err
}
