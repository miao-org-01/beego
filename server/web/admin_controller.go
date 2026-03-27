// Copyright 2020
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"text/template"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/beego/beego/v2/core/admin"
)

type adminController struct {
	Controller
	servers []*HttpServer
}

func (a *adminController) registerHttpServer(svr *HttpServer) {
	a.servers = append(a.servers, svr)
}

// ProfIndex is a http.Handler for showing profile command.
// it's in url pattern "/prof" in admin module.
func (a *adminController) ProfIndex() {
	rw, r := a.Ctx.ResponseWriter, a.Ctx.Request
	r.ParseForm()
	command := r.Form.Get("command")
	if command == "" {
		return
	}

	var (
		format = r.Form.Get("format")
		data   = make(map[interface{}]interface{})
		result bytes.Buffer
	)
	admin.ProcessInput(command, &result)
	data["Content"] = template.HTMLEscapeString(result.String())

	if format == "json" && command == "gc summary" {
		dataJSON, err := json.Marshal(data)
		if err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(rw, dataJSON)
		return
	}

	data["Title"] = template.HTMLEscapeString(command)
	defaultTpl := defaultScriptsTpl
	if command == "gc summary" {
		defaultTpl = gcAjaxTpl
	}
	writeTemplate(rw, data, profillingTpl, defaultTpl)
}

func (a *adminController) PrometheusMetrics() {
	promhttp.Handler().ServeHTTP(a.Ctx.ResponseWriter, a.Ctx.Request)
}

// TaskStatus is a http.Handler with running task status (task name, status and the last execution).
// it's in "/task" pattern in admin module.
func (a *adminController) TaskStatus() {
	rw, req := a.Ctx.ResponseWriter, a.Ctx.Request

	data := make(map[interface{}]interface{})

	// Run Task
	req.ParseForm()
	taskname := req.Form.Get("taskname")
	if taskname != "" {
		cmd := admin.GetCommand("task", "run")
		res := cmd.Execute(taskname)
		if res.IsSuccess() {
			data["Message"] = []string{
				"success",
				template.HTMLEscapeString(fmt.Sprintf("%s run success,Now the Status is <br>%s",
					taskname, res.Content.(string))),
			}
		} else {
			data["Message"] = []string{"error", template.HTMLEscapeString(fmt.Sprintf("%s", res.Error))}
		}
	}

	// List Tasks
	content := make(M)
	resultList := admin.GetCommand("task", "list").Execute().Content.([][]string)
	fields := []string{
		"Task Name",
		"Task Spec",
		"Task Status",
		"Last Time",
		"",
	}

	content["Fields"] = fields
	content["Data"] = resultList
	data["Content"] = content
	data["Title"] = "Tasks"
	writeTemplate(rw, data, tasksTpl, defaultScriptsTpl)
}

func (a *adminController) AdminIndex() {
	// AdminIndex is the default http.Handler for admin module.
	// it matches url pattern "/".
	writeTemplate(a.Ctx.ResponseWriter, map[interface{}]interface{}{}, indexTpl, defaultScriptsTpl)
}

// Healthcheck is a http.Handler calling health checking and showing the result.
// it's in "/healthcheck" pattern in admin module.
func (a *adminController) Healthcheck() {
	heathCheck(a.Ctx.ResponseWriter, a.Ctx.Request)
}

func heathCheck(rw http.ResponseWriter, r *http.Request) {
	var (
		result     []string
		data       = make(map[interface{}]interface{})
		resultList = new([][]string)
		content    = M{
			"Fields": []string{"Name", "Message", "Status"},
		}
	)

	for name, h := range admin.AdminCheckList {
		if err := h.Check(); err != nil {
			result = []string{
				"error",
				template.HTMLEscapeString(name),
				template.HTMLEscapeString(err.Error()),
			}
		} else {
			result = []string{
				"success",
				template.HTMLEscapeString(name),
				"OK",
			}
		}
		*resultList = append(*resultList, result)
	}

	queryParams := r.URL.Query()
	jsonFlag := queryParams.Get("json")
	shouldReturnJSON, _ := strconv.ParseBool(jsonFlag)

	if shouldReturnJSON {
		response := buildHealthCheckResponseList(resultList)
		jsonResponse, err := json.Marshal(response)

		if err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
		} else {
			writeJSON(rw, jsonResponse)
		}
		return
	}

	content["Data"] = resultList
	data["Content"] = content
	data["Title"] = "Health Check"

	writeTemplate(rw, data, healthCheckTpl, defaultScriptsTpl)
}

// QpsIndex is the http.Handler for writing qps statistics map result info in http.ResponseWriter.
// it's registered with url pattern "/qps" in admin module.
func (a *adminController) QpsIndex() {
	data := make(map[interface{}]interface{})
	data["Content"] = StatisticsMap.GetMap()

	// do html escape before display path, avoid xss
	if content, ok := (data["Content"]).(M); ok {
		if resultLists, ok := (content["Data"]).([][]string); ok {
			for i := range resultLists {
				if len(resultLists[i]) > 0 {
					resultLists[i][0] = template.HTMLEscapeString(resultLists[i][0])
				}
			}
		}
	}
	writeTemplate(a.Ctx.ResponseWriter, data, qpsTpl, defaultScriptsTpl)
}

// ListConf is the http.Handler of displaying all beego configuration values as key/value pair.
// it's registered with url pattern "/listconf" in admin module.
func (a *adminController) ListConf() {
	rw := a.Ctx.ResponseWriter
	r := a.Ctx.Request
	r.ParseForm()
	command := r.Form.Get("command")
	if command == "" {
		rw.Write([]byte("command not support"))
		return
	}

	data := make(map[interface{}]interface{})
	switch command {
	case "conf":
		m := make(M)
		list("BConfig", BConfig, m)
		m["appConfigPath"] = template.HTMLEscapeString(appConfigPath)
		m["appConfigProvider"] = template.HTMLEscapeString(appConfigProvider)
		tmpl := template.Must(template.New("dashboard").Parse(dashboardTpl))
		tmpl = template.Must(tmpl.Parse(configTpl))
		tmpl = template.Must(tmpl.Parse(defaultScriptsTpl))

		data["Content"] = m

		tmpl.Execute(rw, data)

	case "router":
		content := BeeApp.PrintTree()
		content["Fields"] = []string{
			"Router Pattern",
			"Methods",
			"Controller",
		}
		data["Content"] = content
		data["Title"] = "Routers"
		writeTemplate(rw, data, routerAndFilterTpl, defaultScriptsTpl)
	case "filter":
		content := M{
			"Fields": []string{
				"Router Pattern",
				"Filter Function",
			},
		}

		filterTypeData := BeeApp.reportFilter()

		filterTypes := make([]string, 0, len(filterTypeData))
		for k := range filterTypeData {
			filterTypes = append(filterTypes, k)
		}

		content["Data"] = filterTypeData
		content["Methods"] = filterTypes

		data["Content"] = content
		data["Title"] = "Filters"
		writeTemplate(rw, data, routerAndFilterTpl, defaultScriptsTpl)
	default:
		rw.Write([]byte("command not support"))
	}
}

// ── Pipeline Queue & Alert Strategy ─────────────────────────────────────────

// PipelineItem represents a single pipeline entry on the kanban board.
type PipelineItem struct {
	Name     string
	Branch   string
	Trigger  string
	Elapsed  string
	Duration string
	Progress int
	Position int
	Success  bool
}

// PipelineStats holds summary counters for the kanban header row.
type PipelineStats struct {
	Running        int
	Queued         int
	MaxConcurrency int
	FreeSlots      int
	MaxWaitMin     int
}

// NotifyChannels holds per-channel enable flags for one alert rule.
type NotifyChannels struct {
	Email    bool
	Webhook  bool
	DingTalk bool
}

// PipelineAlertConfig holds the full alert strategy configuration.
type PipelineAlertConfig struct {
	// Rule 1 – Queue Backlog
	QueueBacklogEnabled   bool
	QueueBacklogThreshold int
	QueueBacklogSeverity  string
	QueueBacklogChannels  NotifyChannels
	QueueBacklogCooldown  int

	// Rule 2 – Wait Timeout
	WaitTimeoutEnabled   bool
	WaitTimeoutThreshold int
	WaitTimeoutSeverity  string
	WaitTimeoutChannels  NotifyChannels
	WaitTimeoutCooldown  int

	// Rule 3 – Concurrent Slot Exhaustion
	SlotExhaustEnabled   bool
	SlotExhaustThreshold int
	SlotExhaustSeverity  string
	SlotExhaustChannels  NotifyChannels
	SlotExhaustCooldown  int

	// Rule 4 – Execution Timeout
	ExecTimeoutEnabled   bool
	ExecTimeoutThreshold int
	ExecTimeoutSeverity  string
	ExecTimeoutChannels  NotifyChannels
	ExecTimeoutCooldown  int

	// Rule 5 – Failure Rate
	FailureRateEnabled   bool
	FailureRateWindow    int
	FailureRateThreshold int
	FailureRateSeverity  string
	FailureRateChannels  NotifyChannels
	FailureRateCooldown  int

	// Rule 6 – Queue Growth Rate
	QueueGrowthEnabled   bool
	QueueGrowthThreshold int
	QueueGrowthSeverity  string
	QueueGrowthChannels  NotifyChannels
	QueueGrowthCooldown  int

	// Notification channel endpoints
	NotifyEmailRecipients string
	NotifySmtpHost        string
	NotifyWebhookURL      string
	NotifyDingTalkToken   string
}

// defaultPipelineAlertConfig returns the built-in recommended defaults.
func defaultPipelineAlertConfig() PipelineAlertConfig {
	return PipelineAlertConfig{
		QueueBacklogEnabled:   true,
		QueueBacklogThreshold: 10,
		QueueBacklogSeverity:  "warning",
		QueueBacklogChannels:  NotifyChannels{Email: true},
		QueueBacklogCooldown:  30,

		WaitTimeoutEnabled:   true,
		WaitTimeoutThreshold: 30,
		WaitTimeoutSeverity:  "critical",
		WaitTimeoutChannels:  NotifyChannels{Email: true, DingTalk: true},
		WaitTimeoutCooldown:  15,

		SlotExhaustEnabled:   true,
		SlotExhaustThreshold: 10,
		SlotExhaustSeverity:  "warning",
		SlotExhaustChannels:  NotifyChannels{Webhook: true},
		SlotExhaustCooldown:  20,

		ExecTimeoutEnabled:   true,
		ExecTimeoutThreshold: 60,
		ExecTimeoutSeverity:  "critical",
		ExecTimeoutChannels:  NotifyChannels{Email: true, DingTalk: true},
		ExecTimeoutCooldown:  10,

		FailureRateEnabled:   true,
		FailureRateWindow:    20,
		FailureRateThreshold: 30,
		FailureRateSeverity:  "warning",
		FailureRateChannels:  NotifyChannels{Email: true},
		FailureRateCooldown:  60,

		QueueGrowthEnabled:   false,
		QueueGrowthThreshold: 15,
		QueueGrowthSeverity:  "warning",
		QueueGrowthChannels:  NotifyChannels{Webhook: true},
		QueueGrowthCooldown:  30,
	}
}

// globalPipelineAlertConfig is the in-memory store for the current config.
// In production this would be backed by persistent storage.
var globalPipelineAlertConfig = defaultPipelineAlertConfig()

// mockPipelineData returns representative kanban data for demonstration.
func mockPipelineData() ([]PipelineItem, []PipelineItem, []PipelineItem, PipelineStats) {
	running := []PipelineItem{
		{Name: "backend-ci", Branch: "main", Trigger: "alice", Elapsed: "4m32s", Progress: 72},
		{Name: "frontend-build", Branch: "feature/login", Trigger: "bob", Elapsed: "1m18s", Progress: 20},
		{Name: "e2e-tests", Branch: "release/2.4", Trigger: "ci-bot", Elapsed: "9m05s", Progress: 90},
	}
	queued := []PipelineItem{
		{Name: "backend-ci", Branch: "feature/auth", Trigger: "carol", Elapsed: "12m", Position: 1},
		{Name: "deploy-staging", Branch: "main", Trigger: "dave", Elapsed: "5m", Position: 2},
		{Name: "security-scan", Branch: "main", Trigger: "ci-bot", Elapsed: "2m", Position: 3},
	}
	finished := []PipelineItem{
		{Name: "lint-check", Branch: "main", Trigger: "alice", Duration: "52s", Success: true},
		{Name: "unit-tests", Branch: "feature/auth", Trigger: "carol", Duration: "3m12s", Success: true},
		{Name: "backend-ci", Branch: "hotfix/db", Trigger: "dave", Duration: "6m44s", Success: false},
	}
	stats := PipelineStats{
		Running:        len(running),
		Queued:         len(queued),
		MaxConcurrency: 5,
		FreeSlots:      2,
		MaxWaitMin:     12,
	}
	return running, queued, finished, stats
}

// parseBool returns true if a form field equals "on" or "true".
func parseBoolField(val string) bool {
	return val == "on" || val == "true" || val == "1"
}

// parseIntField parses a form integer with a fallback default.
func parseIntField(val string, def int) int {
	n, err := strconv.Atoi(val)
	if err != nil || n < 0 {
		return def
	}
	return n
}

// PipelineQueue renders the pipeline queue kanban and handles alert config saves.
func (a *adminController) PipelineQueue() {
	rw, req := a.Ctx.ResponseWriter, a.Ctx.Request

	// Handle POST: save alert configuration
	if req.Method == http.MethodPost {
		if err := req.ParseForm(); err == nil {
			f := req.Form
			cfg := PipelineAlertConfig{
				QueueBacklogEnabled:   parseBoolField(f.Get("queue_backlog_enabled")),
				QueueBacklogThreshold: parseIntField(f.Get("queue_backlog_threshold"), 10),
				QueueBacklogSeverity:  f.Get("queue_backlog_severity"),
				QueueBacklogChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("queue_backlog_ch_email")),
					Webhook:  parseBoolField(f.Get("queue_backlog_ch_webhook")),
					DingTalk: parseBoolField(f.Get("queue_backlog_ch_dingtalk")),
				},
				QueueBacklogCooldown: parseIntField(f.Get("queue_backlog_cooldown"), 30),

				WaitTimeoutEnabled:   parseBoolField(f.Get("wait_timeout_enabled")),
				WaitTimeoutThreshold: parseIntField(f.Get("wait_timeout_threshold"), 30),
				WaitTimeoutSeverity:  f.Get("wait_timeout_severity"),
				WaitTimeoutChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("wait_timeout_ch_email")),
					Webhook:  parseBoolField(f.Get("wait_timeout_ch_webhook")),
					DingTalk: parseBoolField(f.Get("wait_timeout_ch_dingtalk")),
				},
				WaitTimeoutCooldown: parseIntField(f.Get("wait_timeout_cooldown"), 15),

				SlotExhaustEnabled:   parseBoolField(f.Get("slot_exhaust_enabled")),
				SlotExhaustThreshold: parseIntField(f.Get("slot_exhaust_threshold"), 10),
				SlotExhaustSeverity:  f.Get("slot_exhaust_severity"),
				SlotExhaustChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("slot_exhaust_ch_email")),
					Webhook:  parseBoolField(f.Get("slot_exhaust_ch_webhook")),
					DingTalk: parseBoolField(f.Get("slot_exhaust_ch_dingtalk")),
				},
				SlotExhaustCooldown: parseIntField(f.Get("slot_exhaust_cooldown"), 20),

				ExecTimeoutEnabled:   parseBoolField(f.Get("exec_timeout_enabled")),
				ExecTimeoutThreshold: parseIntField(f.Get("exec_timeout_threshold"), 60),
				ExecTimeoutSeverity:  f.Get("exec_timeout_severity"),
				ExecTimeoutChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("exec_timeout_ch_email")),
					Webhook:  parseBoolField(f.Get("exec_timeout_ch_webhook")),
					DingTalk: parseBoolField(f.Get("exec_timeout_ch_dingtalk")),
				},
				ExecTimeoutCooldown: parseIntField(f.Get("exec_timeout_cooldown"), 10),

				FailureRateEnabled:   parseBoolField(f.Get("failure_rate_enabled")),
				FailureRateWindow:    parseIntField(f.Get("failure_rate_window"), 20),
				FailureRateThreshold: parseIntField(f.Get("failure_rate_threshold"), 30),
				FailureRateSeverity:  f.Get("failure_rate_severity"),
				FailureRateChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("failure_rate_ch_email")),
					Webhook:  parseBoolField(f.Get("failure_rate_ch_webhook")),
					DingTalk: parseBoolField(f.Get("failure_rate_ch_dingtalk")),
				},
				FailureRateCooldown: parseIntField(f.Get("failure_rate_cooldown"), 60),

				QueueGrowthEnabled:   parseBoolField(f.Get("queue_growth_enabled")),
				QueueGrowthThreshold: parseIntField(f.Get("queue_growth_threshold"), 15),
				QueueGrowthSeverity:  f.Get("queue_growth_severity"),
				QueueGrowthChannels: NotifyChannels{
					Email:    parseBoolField(f.Get("queue_growth_ch_email")),
					Webhook:  parseBoolField(f.Get("queue_growth_ch_webhook")),
					DingTalk: parseBoolField(f.Get("queue_growth_ch_dingtalk")),
				},
				QueueGrowthCooldown: parseIntField(f.Get("queue_growth_cooldown"), 30),

				NotifyEmailRecipients: template.HTMLEscapeString(f.Get("notify_email_recipients")),
				NotifySmtpHost:        template.HTMLEscapeString(f.Get("notify_smtp_host")),
				NotifyWebhookURL:      template.HTMLEscapeString(f.Get("notify_webhook_url")),
				NotifyDingTalkToken:   template.HTMLEscapeString(f.Get("notify_dingtalk_token")),
			}
			globalPipelineAlertConfig = cfg
		}
		// Return JSON for AJAX callers
		if req.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
			req.URL.Query().Get("format") == "json" {
			rw.Header().Set("Content-Type", "application/json")
			rw.Write([]byte(`{"ok":true}`))
			return
		}
	}

	// Handle JSON stats request (for auto-refresh)
	if req.URL.Query().Get("format") == "json" {
		_, _, _, stats := mockPipelineData()
		rw.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(rw, `{"stats":{"running":%d,"queued":%d,"free_slots":%d,"max_concurrency":%d,"max_wait_min":%d}}`,
			stats.Running, stats.Queued, stats.FreeSlots, stats.MaxConcurrency, stats.MaxWaitMin)
		return
	}

	running, queued, finished, stats := mockPipelineData()
	data := map[interface{}]interface{}{
		"Running":     running,
		"Queued":      queued,
		"Finished":    finished,
		"Stats":       stats,
		"AlertConfig": globalPipelineAlertConfig,
	}
	writeTemplate(rw, data, pipelineQueueTpl, pipelineQueueScriptsTpl)
}

// ── end Pipeline Queue & Alert Strategy ─────────────────────────────────────

func writeTemplate(rw http.ResponseWriter, data map[interface{}]interface{}, tpls ...string) {
	tmpl := template.Must(template.New("dashboard").Parse(dashboardTpl))
	for _, tpl := range tpls {
		tmpl = template.Must(tmpl.Parse(tpl))
	}
	tmpl.Execute(rw, data)
}

func buildHealthCheckResponseList(healthCheckResults *[][]string) []map[string]interface{} {
	response := make([]map[string]interface{}, len(*healthCheckResults))

	for i, healthCheckResult := range *healthCheckResults {
		currentResultMap := make(map[string]interface{})

		currentResultMap["name"] = healthCheckResult[0]
		currentResultMap["message"] = healthCheckResult[1]
		currentResultMap["status"] = healthCheckResult[2]

		response[i] = currentResultMap
	}

	return response
}

// PrintTree print all routers
// Deprecated using BeeApp directly
func PrintTree() M {
	return BeeApp.PrintTree()
}
