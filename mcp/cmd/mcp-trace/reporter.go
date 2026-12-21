package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// reporter asks one reporter-trace over its rest api.
//
//	It keeps nothing between two calls, as reporter-trace keeps nothing: the
//	organization is the one value it adds to every request, because it comes
//	from the server's config and not from the agent.
type reporter struct {
	base         string
	organization string
	client       *http.Client
}

func newReporter(base, organization string) *reporter {
	return &reporter{
		base:         strings.TrimRight(base, "/") + "/api/v1",
		organization: organization,
		client:       &http.Client{Timeout: 30 * time.Second},
	}
}

// reporterError is an answer of the reporter that is not a 200.
//
//	It is handed on with its status and text, never as an empty answer - an
//	unreachable reporter or a refused request is something the user has to
//	be told (UN_PSF_04, UN_OPS_06).
type reporterError struct {
	route  string
	status int
	text   string
}

func (e *reporterError) Error() string {
	return fmt.Sprintf("reporter-trace answered %d on %s: %s", e.status, e.route, e.text)
}

// get asks a GET route with the organization and json added to the query.
//
// @implements SR_6@1.3.1
func (r *reporter) get(ctx context.Context, route string, query url.Values, into any) error {

	query.Set("format", "json")
	query.Set("organization", r.organization)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.base+route+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	return r.do(req, route, into)
}

// configuration asks PUT /configuration for the scope the reporter resolves.
//
//	A value left open is sent as "*" for the release and as "" for the
//	lproject, which is how viewer-trace asks before anything is chosen: the
//	reporter answers the newest release of the rproject, the newest library
//	that release delivered and the first lproject. Never "*" for the
//	lproject, which the reporter refuses since 2026-11-13.
//
// @implements SR_6@1.3.1, SR_7@1.3.1
func (r *reporter) configuration(ctx context.Context, s scope) (configuration, error) {

	body := map[string]string{
		"organization": r.organization,
		"rproject":     s.RProject,
		"release":      orAll(s.Release),
		"lproject":     s.LProject,
		"library":      s.Library,
		"process":      s.Process,
	}
	data, err := json.Marshal(body)
	if err != nil {
		return configuration{}, err
	}

	route := "/configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, r.base+route+"?format=json", bytes.NewReader(data))
	if err != nil {
		return configuration{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	var c configuration
	return c, r.do(req, route, &c)
}

// version asks GET /version: the revision the reporter was built from, when,
// and which data it answers from.
//
// @implements SR_17@1.1.1
func (r *reporter) version(ctx context.Context) (map[string]any, error) {

	route := "/version"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.base+route, nil)
	if err != nil {
		return nil, err
	}
	var v map[string]any
	return v, r.do(req, route, &v)
}

// @implements SR_13@1.3.1
func (r *reporter) do(req *http.Request, route string, into any) error {

	res, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("reporter-trace at %s cannot be reached: %w", r.base, err)
	}
	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return &reporterError{route: route, status: res.StatusCode, text: strings.TrimSpace(string(data))}
	}
	return json.Unmarshal(data, into)
}

func orAll(value string) string {
	if value == "" {
		return "*"
	}
	return value
}

// configuration is the part of the answer of PUT /configuration this server
// reads: the scope the reporter resolved and the lists beside it.
type configuration struct {
	Organization string     `json:"organization"`
	RProject     string     `json:"rproject"`
	RProjects    []string   `json:"rprojects"`
	Release      string     `json:"release"`
	Releases     []string   `json:"releases"`
	LProject     string     `json:"lproject"`
	LProjects    []string   `json:"lprojects"`
	Library      string     `json:"library"`
	Libraries    []string   `json:"libraries"`
	Process      string     `json:"process"`
	Columns      []column   `json:"headerColumns"`
	Platforms    []platform `json:"platforms"`
	Streams      []string   `json:"streams"`
}

// column is one column of the project's head: the name the user says and
// the key every route takes.
//
//	Prefix is the prefixes of the keys that stand in the column, comma
//	separated in the order of the head, "ARC,ARCR,ARCD"; empty where the head
//	names none.
type column struct {
	Name     string `json:"name"`
	Key      string `json:"key"`
	Prefix   string `json:"prefix"`
	Kind     string `json:"kind"`
	Verifies string `json:"verifies"`
}

// platform is a platform with the launches that belong to it.
type platform struct {
	Platform string   `json:"platform"`
	Launches []string `json:"launches"`
}
