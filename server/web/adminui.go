// Copyright 2014 beego Author. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package web

var indexTpl = `
{{define "content"}}
<h1>Beego Admin Dashboard</h1>
<p>
For detail usage please check our document:
</p>
<p>
<a target="_blank" href="http://beego.vip/docs/module/admin.md">Toolbox</a>
</p>
<p>
<a target="_blank" href="http://beego.vip/docs/advantage/monitor.md">Live Monitor</a>
</p>
{{.Content}}
{{end}}`

var profillingTpl = `
{{define "content"}}
<h1>{{.Title}}</h1>
<pre id="content">
<div>{{.Content}}</div>
</pre>
{{end}}`

var defaultScriptsTpl = ``

var gcAjaxTpl = `
{{define "scripts"}}
<script type="text/javascript">
	var app = app || {};
(function() {
	app.$el = $('#content');
	app.getGc = function() {
		var that = this;
		$.ajax("/prof?command=gc%20summary&format=json").done(function(data) {
			that.$el.append($('<p>' + data.Content + '</p>'));
		});
	};
	$(document).ready(function() {
		setInterval(function() {
			app.getGc();
		}, 3000);
	});
})();
</script>
{{end}}
`

var qpsTpl = `{{define "content"}}
<h1>Requests statistics</h1>
<table class="table table-striped table-hover ">
	<thead>
	<tr>
	{{range .Content.Fields}}
		<th>
		{{.}}
		</th>
	{{end}}
	</tr>
	</thead>

	<tbody>
	{{range $i, $elem := .Content.Data}}

	<tr>
	    <td>{{index $elem 0}}</td>
	    <td>{{index $elem 1}}</td>
	    <td>{{index $elem 2}}</td>
	    <td data-order="{{index $elem 3}}">{{index $elem 4}}</td>
	    <td data-order="{{index $elem 5}}">{{index $elem 6}}</td>
	    <td data-order="{{index $elem 7}}">{{index $elem 8}}</td>
	    <td data-order="{{index $elem 9}}">{{index $elem 10}}</td>
	</tr>
	{{end}}
	</tbody>

</table>
{{end}}`

var configTpl = `
{{define "content"}}
<h1>Configurations</h1>
<pre>
{{range $index, $elem := .Content}}
{{$index}}={{$elem}}
{{end}}
</pre>
{{end}}
`

var routerAndFilterTpl = `{{define "content"}}


<h1>{{.Title}}</h1>

{{range .Content.Methods}}

<div class="panel panel-default">
<div class="panel-heading lead success"><strong>{{.}}</strong></div>
<div class="panel-body">
<table class="table table-striped table-hover ">
	<thead>
	<tr>
	{{range $.Content.Fields}}
		<th>
		{{.}}
		</th>
	{{end}}
	</tr>
	</thead>

	<tbody>
	{{$slice := index $.Content.Data .}}
	{{range $i, $elem := $slice}}

	<tr>
		{{range $elem}}
			<td>
			{{.}}
			</td>
		{{end}}
	</tr>

	{{end}}
	</tbody>

</table>
</div>
</div>
{{end}}


{{end}}`

var tasksTpl = `{{define "content"}}

<h1>{{.Title}}</h1>

{{if .Message }}
{{ $messageType := index .Message 0}}
<p class="message
{{if eq "error" $messageType}}
bg-danger
{{else if eq "success" $messageType}}
bg-success
{{else}}
bg-warning
{{end}}
">
{{index .Message 1}}
</p>
{{end}}


<table class="table table-striped table-hover ">
<thead>
<tr>
{{range .Content.Fields}}
<th>
{{.}}
</th>
{{end}}
</tr>
</thead>

<tbody>
{{range $i, $slice := .Content.Data}}
<tr>
	{{range $slice}}
	<td>
	{{.}}
	</td>
	{{end}}
	<td>
	<a class="btn btn-primary btn-sm" href="/task?taskname={{index $slice 0}}">Run</a>
	</td>
</tr>
{{end}}
</tbody>
</table>

{{end}}`

var healthCheckTpl = `
{{define "content"}}

<h1>{{.Title}}</h1>
<table class="table table-striped table-hover ">
<thead>
<tr>
{{range .Content.Fields}}
	<th>
	{{.}}
	</th>
{{end}}
</tr>
</thead>
<tbody>
{{range $i, $slice := .Content.Data}}
	{{ $header := index $slice 0}}
	{{ if eq "success" $header}}
	<tr class="success">
	{{else if eq "error" $header}}
	<tr class="danger">
	{{else}}
	<tr>
	{{end}}
		{{range $j, $elem := $slice}}
		{{if ne $j 0}}
		<td>
		{{$elem}}
		</td>
		{{end}}
		{{end}}
		<td>
		{{$header}}
		</td>
	</tr>
{{end}}

</tbody>
</table>
{{end}}`

// pipelineQueueTpl is the template for the Pipeline Queue Kanban and Alert Strategy page.
var pipelineQueueTpl = `{{define "content"}}
<h1>流水线并发与排队看板</h1>

<style>
/* ── Kanban board ── */
.kanban-board { display:flex; gap:16px; margin-bottom:24px; }
.kanban-col { flex:1; background:#f7f8fa; border-radius:6px; padding:12px; min-width:0; }
.kanban-col-title { font-weight:700; font-size:13px; text-transform:uppercase;
  letter-spacing:.5px; margin-bottom:10px; padding-bottom:6px;
  border-bottom:2px solid; }
.kanban-col-title.running  { border-color:#5cb85c; color:#3d8b3d; }
.kanban-col-title.queued   { border-color:#f0ad4e; color:#c87d0e; }
.kanban-col-title.finished { border-color:#5bc0de; color:#27829a; }
.kanban-card { background:#fff; border-radius:4px; padding:10px 12px;
  margin-bottom:8px; border-left:4px solid; box-shadow:0 1px 3px rgba(0,0,0,.08); }
.kanban-card.running  { border-color:#5cb85c; }
.kanban-card.queued   { border-color:#f0ad4e; }
.kanban-card.finished { border-color:#5bc0de; }
.kanban-card .pipe-name { font-weight:600; font-size:13px; }
.kanban-card .pipe-meta { font-size:11px; color:#888; margin-top:3px; }
.kanban-card .badge-branch { background:#e9ecef; color:#555;
  border-radius:3px; padding:1px 5px; font-size:10px; }
/* ── Stats row ── */
.stat-cards { display:flex; gap:16px; margin-bottom:24px; flex-wrap:wrap; }
.stat-card { flex:1; min-width:140px; background:#fff; border-radius:6px;
  padding:14px 18px; box-shadow:0 1px 3px rgba(0,0,0,.1);
  border-top:3px solid; text-align:center; }
.stat-card .stat-val { font-size:28px; font-weight:700; line-height:1.1; }
.stat-card .stat-lbl { font-size:11px; color:#888; margin-top:4px; }
.stat-card.running  { border-color:#5cb85c; } .stat-card.running  .stat-val { color:#3d8b3d; }
.stat-card.queued   { border-color:#f0ad4e; } .stat-card.queued   .stat-val { color:#c87d0e; }
.stat-card.wait     { border-color:#d9534f; } .stat-card.wait     .stat-val { color:#c9302c; }
.stat-card.slots    { border-color:#5bc0de; } .stat-card.slots    .stat-val { color:#27829a; }
/* ── Alert config panel ── */
.alert-section-title { font-size:16px; font-weight:700; margin:0 0 4px;
  display:flex; align-items:center; gap:8px; }
.alert-section-desc { color:#777; font-size:12px; margin-bottom:16px; }
.alert-table th { background:#f0f0f0; font-size:12px; vertical-align:middle !important; }
.alert-table td { vertical-align:middle !important; font-size:13px; }
.alert-table .alert-name { font-weight:600; }
.alert-table .alert-desc { color:#666; font-size:11px; margin-top:2px; }
.severity-badge { display:inline-block; border-radius:3px; padding:2px 7px;
  font-size:11px; font-weight:600; }
.severity-warn  { background:#fff3cd; color:#856404; border:1px solid #ffc107; }
.severity-crit  { background:#f8d7da; color:#721c24; border:1px solid #f5c6cb; }
.threshold-wrap { display:flex; align-items:center; gap:6px; }
.threshold-wrap input[type=number] { width:70px; }
.threshold-wrap select { width:auto; }
/* toggle switch */
.switch { position:relative; display:inline-block; width:42px; height:22px; }
.switch input { opacity:0; width:0; height:0; }
.slider { position:absolute; cursor:pointer; inset:0; background:#ccc;
  border-radius:22px; transition:.3s; }
.slider:before { position:absolute; content:""; height:16px; width:16px;
  left:3px; bottom:3px; background:#fff; border-radius:50%; transition:.3s; }
input:checked + .slider { background:#5cb85c; }
input:checked + .slider:before { transform:translateX(20px); }
/* channel checkboxes */
.channel-list label { display:inline-flex; align-items:center; gap:4px;
  margin-right:10px; font-size:12px; white-space:nowrap; }
/* notification config */
.notify-config-block { background:#f9f9f9; border:1px solid #e8e8e8;
  border-radius:6px; padding:16px; margin-top:16px; }
.notify-config-block h4 { margin:0 0 12px; font-size:14px; }
.notify-row { display:flex; flex-wrap:wrap; gap:12px; margin-bottom:10px; }
.notify-row .form-group { flex:1; min-width:200px; margin-bottom:0; }
.notify-row .form-group label { font-size:12px; font-weight:600; }
/* progress bar for queue saturation */
.queue-progress { height:8px; border-radius:4px; margin-top:6px; }
</style>

<!-- ── Statistics Row ── -->
<div class="stat-cards">
  <div class="stat-card running">
    <div class="stat-val" id="stat-running">{{.Stats.Running}}</div>
    <div class="stat-lbl">正在运行</div>
  </div>
  <div class="stat-card queued">
    <div class="stat-val" id="stat-queued">{{.Stats.Queued}}</div>
    <div class="stat-lbl">排队等待</div>
  </div>
  <div class="stat-card slots">
    <div class="stat-val" id="stat-slots">{{.Stats.FreeSlots}}/{{.Stats.MaxConcurrency}}</div>
    <div class="stat-lbl">可用并发槽</div>
  </div>
  <div class="stat-card wait">
    <div class="stat-val" id="stat-wait">{{.Stats.MaxWaitMin}}m</div>
    <div class="stat-lbl">最长等待时间</div>
  </div>
</div>

<!-- ── Kanban Board ── -->
<div class="kanban-board">
  <!-- Running -->
  <div class="kanban-col">
    <div class="kanban-col-title running">&#9654; 运行中 ({{len .Running}})</div>
    {{range .Running}}
    <div class="kanban-card running">
      <div class="pipe-name">{{.Name}}</div>
      <div class="pipe-meta">
        <span class="badge-branch">{{.Branch}}</span>
        触发人: {{.Trigger}} &nbsp;|&nbsp; 已运行: {{.Elapsed}}
      </div>
      <div class="progress queue-progress" style="margin-top:6px" title="执行进度">
        <div class="progress-bar progress-bar-success" style="width:{{.Progress}}%"></div>
      </div>
    </div>
    {{else}}
    <div class="pipe-meta" style="padding:8px;color:#aaa">暂无运行中的流水线</div>
    {{end}}
  </div>

  <!-- Queued -->
  <div class="kanban-col">
    <div class="kanban-col-title queued">&#8987; 排队中 ({{len .Queued}})</div>
    {{range .Queued}}
    <div class="kanban-card queued">
      <div class="pipe-name">{{.Name}}</div>
      <div class="pipe-meta">
        <span class="badge-branch">{{.Branch}}</span>
        触发人: {{.Trigger}} &nbsp;|&nbsp; 已等待: {{.Elapsed}}
        &nbsp;|&nbsp; 队列位置: #{{.Position}}
      </div>
    </div>
    {{else}}
    <div class="pipe-meta" style="padding:8px;color:#aaa">队列为空</div>
    {{end}}
  </div>

  <!-- Recently Finished -->
  <div class="kanban-col">
    <div class="kanban-col-title finished">&#10003; 最近完成 ({{len .Finished}})</div>
    {{range .Finished}}
    <div class="kanban-card finished">
      <div class="pipe-name">{{.Name}}
        {{if .Success}}<span class="label label-success" style="font-size:10px">成功</span>
        {{else}}<span class="label label-danger" style="font-size:10px">失败</span>{{end}}
      </div>
      <div class="pipe-meta">
        <span class="badge-branch">{{.Branch}}</span>
        触发人: {{.Trigger}} &nbsp;|&nbsp; 耗时: {{.Duration}}
      </div>
    </div>
    {{else}}
    <div class="pipe-meta" style="padding:8px;color:#aaa">暂无记录</div>
    {{end}}
  </div>
</div>

<!-- ── Alert Strategy Configuration Panel ── -->
<div class="panel panel-default">
  <div class="panel-heading">
    <div class="alert-section-title">
      <span>&#128276;</span> 告警策略配置
    </div>
    <div class="alert-section-desc">
      配置流水线排队与运行中的预警规则，达到阈值时通过指定渠道发送通知。
    </div>
  </div>
  <div class="panel-body">
    <form id="alertConfigForm">
    <table class="table alert-table">
      <thead>
        <tr>
          <th style="width:22%">告警事件</th>
          <th style="width:28%">触发阈值</th>
          <th style="width:10%">严重级别</th>
          <th style="width:24%">通知渠道</th>
          <th style="width:8%">冷却时间</th>
          <th style="width:8%">启用</th>
        </tr>
      </thead>
      <tbody>

        <!-- Rule 1: Queue Backlog -->
        <tr>
          <td>
            <div class="alert-name">&#128308; 队列积压告警</div>
            <div class="alert-desc">排队任务数超过阈值时触发，防止大量任务堆积影响交付效率</div>
          </td>
          <td>
            <div class="threshold-wrap">
              排队任务数 &ge;
              <input type="number" class="form-control input-sm" name="queue_backlog_threshold"
                value="{{.AlertConfig.QueueBacklogThreshold}}" min="1" max="500">
              <span>条</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="queue_backlog_severity">
              <option value="warning" {{if eq .AlertConfig.QueueBacklogSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.QueueBacklogSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="queue_backlog_ch_email"
                {{if .AlertConfig.QueueBacklogChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="queue_backlog_ch_webhook"
                {{if .AlertConfig.QueueBacklogChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="queue_backlog_ch_dingtalk"
                {{if .AlertConfig.QueueBacklogChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="queue_backlog_cooldown"
                value="{{.AlertConfig.QueueBacklogCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="queue_backlog_enabled"
                {{if .AlertConfig.QueueBacklogEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

        <!-- Rule 2: Max Wait Time -->
        <tr>
          <td>
            <div class="alert-name">&#9203; 等待超时预警</div>
            <div class="alert-desc">单个任务在队列中等待超过阈值时间时触发，防止 SLA 违约</div>
          </td>
          <td>
            <div class="threshold-wrap">
              单任务等待时长 &ge;
              <input type="number" class="form-control input-sm" name="wait_timeout_threshold"
                value="{{.AlertConfig.WaitTimeoutThreshold}}" min="1" max="1440">
              <span>分钟</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="wait_timeout_severity">
              <option value="warning" {{if eq .AlertConfig.WaitTimeoutSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.WaitTimeoutSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="wait_timeout_ch_email"
                {{if .AlertConfig.WaitTimeoutChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="wait_timeout_ch_webhook"
                {{if .AlertConfig.WaitTimeoutChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="wait_timeout_ch_dingtalk"
                {{if .AlertConfig.WaitTimeoutChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="wait_timeout_cooldown"
                value="{{.AlertConfig.WaitTimeoutCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="wait_timeout_enabled"
                {{if .AlertConfig.WaitTimeoutEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

        <!-- Rule 3: Concurrent Slot Exhaustion -->
        <tr>
          <td>
            <div class="alert-name">&#128683; 并发资源耗尽预警</div>
            <div class="alert-desc">所有并发槽位已满且持续超过阈值时长，预示后续任务将持续积压</div>
          </td>
          <td>
            <div class="threshold-wrap">
              可用槽位为 0 持续 &ge;
              <input type="number" class="form-control input-sm" name="slot_exhaust_threshold"
                value="{{.AlertConfig.SlotExhaustThreshold}}" min="1" max="120">
              <span>分钟</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="slot_exhaust_severity">
              <option value="warning" {{if eq .AlertConfig.SlotExhaustSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.SlotExhaustSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="slot_exhaust_ch_email"
                {{if .AlertConfig.SlotExhaustChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="slot_exhaust_ch_webhook"
                {{if .AlertConfig.SlotExhaustChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="slot_exhaust_ch_dingtalk"
                {{if .AlertConfig.SlotExhaustChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="slot_exhaust_cooldown"
                value="{{.AlertConfig.SlotExhaustCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="slot_exhaust_enabled"
                {{if .AlertConfig.SlotExhaustEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

        <!-- Rule 4: Execution Timeout -->
        <tr>
          <td>
            <div class="alert-name">&#128336; 执行超时告警</div>
            <div class="alert-desc">流水线实际运行时长超过预期时触发，及时发现卡死或异常长耗时任务</div>
          </td>
          <td>
            <div class="threshold-wrap">
              单次执行时长 &ge;
              <input type="number" class="form-control input-sm" name="exec_timeout_threshold"
                value="{{.AlertConfig.ExecTimeoutThreshold}}" min="1" max="1440">
              <span>分钟</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="exec_timeout_severity">
              <option value="warning" {{if eq .AlertConfig.ExecTimeoutSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.ExecTimeoutSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="exec_timeout_ch_email"
                {{if .AlertConfig.ExecTimeoutChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="exec_timeout_ch_webhook"
                {{if .AlertConfig.ExecTimeoutChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="exec_timeout_ch_dingtalk"
                {{if .AlertConfig.ExecTimeoutChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="exec_timeout_cooldown"
                value="{{.AlertConfig.ExecTimeoutCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="exec_timeout_enabled"
                {{if .AlertConfig.ExecTimeoutEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

        <!-- Rule 5: Failure Rate -->
        <tr>
          <td>
            <div class="alert-name">&#128561; 失败率预警</div>
            <div class="alert-desc">统计窗口内构建失败率超过阈值，尽早发现系统性故障或配置问题</div>
          </td>
          <td>
            <div class="threshold-wrap">
              最近
              <input type="number" class="form-control input-sm" name="failure_rate_window"
                value="{{.AlertConfig.FailureRateWindow}}" min="1" max="200" style="width:55px">
              次中失败率 &ge;
              <input type="number" class="form-control input-sm" name="failure_rate_threshold"
                value="{{.AlertConfig.FailureRateThreshold}}" min="1" max="100" style="width:55px">
              <span>%</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="failure_rate_severity">
              <option value="warning" {{if eq .AlertConfig.FailureRateSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.FailureRateSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="failure_rate_ch_email"
                {{if .AlertConfig.FailureRateChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="failure_rate_ch_webhook"
                {{if .AlertConfig.FailureRateChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="failure_rate_ch_dingtalk"
                {{if .AlertConfig.FailureRateChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="failure_rate_cooldown"
                value="{{.AlertConfig.FailureRateCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="failure_rate_enabled"
                {{if .AlertConfig.FailureRateEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

        <!-- Rule 6: Queue Growth Rate -->
        <tr>
          <td>
            <div class="alert-name">&#128200; 队列增速预警</div>
            <div class="alert-desc">队列增长速率持续大于消化速率，预测性告警防止队列雪崩</div>
          </td>
          <td>
            <div class="threshold-wrap">
              入队速率超出出队速率 &ge;
              <input type="number" class="form-control input-sm" name="queue_growth_threshold"
                value="{{.AlertConfig.QueueGrowthThreshold}}" min="1" max="60">
              <span>分钟</span>
            </div>
          </td>
          <td>
            <select class="form-control input-sm" name="queue_growth_severity">
              <option value="warning" {{if eq .AlertConfig.QueueGrowthSeverity "warning"}}selected{{end}}>
                ⚠ 警告</option>
              <option value="critical" {{if eq .AlertConfig.QueueGrowthSeverity "critical"}}selected{{end}}>
                &#128308; 严重</option>
            </select>
          </td>
          <td>
            <div class="channel-list">
              <label><input type="checkbox" name="queue_growth_ch_email"
                {{if .AlertConfig.QueueGrowthChannels.Email}}checked{{end}}> 邮件</label>
              <label><input type="checkbox" name="queue_growth_ch_webhook"
                {{if .AlertConfig.QueueGrowthChannels.Webhook}}checked{{end}}> Webhook</label>
              <label><input type="checkbox" name="queue_growth_ch_dingtalk"
                {{if .AlertConfig.QueueGrowthChannels.DingTalk}}checked{{end}}> 钉钉</label>
            </div>
          </td>
          <td>
            <div class="threshold-wrap">
              <input type="number" class="form-control input-sm" name="queue_growth_cooldown"
                value="{{.AlertConfig.QueueGrowthCooldown}}" min="1" max="1440">
              <span>分</span>
            </div>
          </td>
          <td>
            <label class="switch">
              <input type="checkbox" name="queue_growth_enabled"
                {{if .AlertConfig.QueueGrowthEnabled}}checked{{end}}>
              <span class="slider"></span>
            </label>
          </td>
        </tr>

      </tbody>
    </table>

    <!-- Notification Channel Configuration -->
    <div class="notify-config-block">
      <h4>&#128231; 通知渠道配置</h4>
      <div class="notify-row">
        <div class="form-group">
          <label>邮件收件人</label>
          <input type="text" class="form-control input-sm" name="notify_email_recipients"
            placeholder="多个地址用英文逗号分隔"
            value="{{.AlertConfig.NotifyEmailRecipients}}">
        </div>
        <div class="form-group">
          <label>SMTP 服务器</label>
          <input type="text" class="form-control input-sm" name="notify_smtp_host"
            placeholder="smtp.example.com:465"
            value="{{.AlertConfig.NotifySmtpHost}}">
        </div>
      </div>
      <div class="notify-row">
        <div class="form-group">
          <label>Webhook URL</label>
          <input type="text" class="form-control input-sm" name="notify_webhook_url"
            placeholder="https://your-webhook-endpoint/..."
            value="{{.AlertConfig.NotifyWebhookURL}}">
        </div>
        <div class="form-group">
          <label>钉钉机器人 Token</label>
          <input type="text" class="form-control input-sm" name="notify_dingtalk_token"
            placeholder="钉钉自定义机器人 access_token"
            value="{{.AlertConfig.NotifyDingTalkToken}}">
        </div>
      </div>
    </div>

    <!-- Save / Reset buttons -->
    <div style="margin-top:16px;display:flex;gap:10px;align-items:center">
      <button type="submit" class="btn btn-primary btn-sm">
        &#128190; 保存告警配置
      </button>
      <button type="reset" class="btn btn-default btn-sm">
        &#8635; 重置
      </button>
      {{if .Message}}
      <span class="label {{if eq (index .Message 0) "success"}}label-success{{else}}label-danger{{end}}"
        style="font-size:13px;padding:5px 10px">
        {{index .Message 1}}
      </span>
      {{end}}
    </div>
    </form>
  </div>
</div>
{{end}}`

// pipelineQueueScriptsTpl provides JS for the pipeline queue page.
var pipelineQueueScriptsTpl = `{{define "scripts"}}
<script type="text/javascript">
$(document).ready(function() {
  // Submit alert config form via AJAX
  $('#alertConfigForm').on('submit', function(e) {
    e.preventDefault();
    var formData = $(this).serialize();
    $.ajax({
      url: '/pipeline',
      method: 'POST',
      data: formData,
      success: function(res) {
        var $msg = $('<span class="label label-success" style="font-size:13px;padding:5px 10px">&#10003; 配置已保存</span>');
        $('#alertConfigForm button[type=submit]').after($msg);
        setTimeout(function(){ $msg.fadeOut(); }, 3000);
      },
      error: function() {
        var $msg = $('<span class="label label-danger" style="font-size:13px;padding:5px 10px">&#10005; 保存失败，请重试</span>');
        $('#alertConfigForm button[type=submit]').after($msg);
        setTimeout(function(){ $msg.fadeOut(); }, 3000);
      }
    });
  });

  // Auto-refresh kanban stats every 30 seconds
  function refreshStats() {
    $.getJSON('/pipeline?format=json', function(data) {
      if (data && data.stats) {
        $('#stat-running').text(data.stats.running);
        $('#stat-queued').text(data.stats.queued);
        $('#stat-slots').text(data.stats.free_slots + '/' + data.stats.max_concurrency);
        $('#stat-wait').text(data.stats.max_wait_min + 'm');
      }
    });
  }
  setInterval(refreshStats, 30000);
});
</script>
{{end}}`

// The base dashboardTpl
var dashboardTpl = `
<!DOCTYPE html>
<html lang="en">
<head>
<!-- Meta, title, CSS, favicons, etc. -->
<meta charset="utf-8">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<meta name="viewport" content="width=device-width, initial-scale=1">

<title>

Welcome to Beego Admin Dashboard

</title>

<link href="//maxcdn.bootstrapcdn.com/bootstrap/3.2.0/css/bootstrap.min.css" rel="stylesheet">
<link href="//cdn.datatables.net/plug-ins/725b2a2115b/integration/bootstrap/3/dataTables.bootstrap.css" rel="stylesheet">

<style type="text/css">
ul.nav li.dropdown:hover > ul.dropdown-menu {
	display: block;    
}
#logo {
	width: 102px;
	height: 32px;
	margin-top: 5px;
}
.message {
	padding: 15px;
}
</style>

</head>
<body>

<header class="navbar navbar-default navbar-static-top bs-docs-nav" id="top" role="banner">
<div class="container">
<div class="navbar-header">
<button class="navbar-toggle" type="button" data-toggle="collapse" data-target=".bs-navbar-collapse">
<span class="sr-only">Toggle navigation</span>
<span class="icon-bar"></span>
<span class="icon-bar"></span>
<span class="icon-bar"></span>
</button>

<a href="/">
<img id="logo" src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAPYAAABNCAYAAACVH5l+AAAABHNCSVQICAgIfAhkiAAAAAlwSFlzAAAV/QAAFf0BzXBRYQAAABZ0RVh0Q3JlYXRpb24gVGltZQAxMi8xMy8xM+ovEHIAAAAcdEVYdFNvZnR3YXJlAEFkb2JlIEZpcmV3b3JrcyBDUzbovLKMAAAQAklEQVR4nO2de7RcVXnAfzM3MckmhLdKtZYqoimtERVtXSjFNvYE6rsnFMFKy2MJC4tGdNECalFsKxRQ5GGDClUjzS6lltcuUmiryxRqFaEaCkgVqAkSakKSneTm3rn949uHOTNzzp1zZs5j7mT/1pqVmzMze39z73xnf/vb36OBx+OZFRuEvwusBp4fu7wROE0ZfUs9UiUzMzMDQLNmOTyeucB1dCo17v/XVS5JRrxiezz9OSDn9drxiu3xjCFesT2eMcQrtsczhnjF9njGEK/YHs8Y4hXb4xlDvGJ7PGOIV2yPZwzxiu3x9OfpnNdrxyu2x9Ofk5HY8Dgb3fWRpFG3AB6Ppzh8EojHM8Z4xfZ4xhCv2B7PGOIV2+MZQ+bVLYDHUzU2CE8AXg+8GHguMAW0gOmEn6PH7q6fdwOTsceurp+fca+1wJPAz4GfKaM3V/EZvVfcs0dhg/AC4D3AgcAixGrNqgczOZ9ruOuTiGLfBVygjH4is8A5ibziXrE9eww2CI8C1gL7INZq9P2PFLBIorGjcacRBf82sFIZvbXg+WQyp9jzbBBuRj7osDwFPALcA9wC3K2MbhUw7rMUKGsWHgMuUUZfMcib55Ksg2CDcCnwR8CbgJcCe2d5G3AzcJYyelOJ4vVOHISLgEuB/YAJqlvUonkmgAXAa4HfR4ojDo0NwiXAIcAPldFT0fUinWcHAb8BfAC4E3jQBuHxBY5fNS8CPmuD8Ji6BclAZbLaIFxgg/AzwH8B5wCvIptSAyjgeOCvShIvkW1vflcDkfXltL/zMxU/QJR8EXCWDcIDh/lMNgjn2SD8MLAB+D6w3gbhC6Lny/SKvxS4wQbhGhuEqsR5yua36xYgB6XK6v6OtwN/zHDfnaOLkSgbzWbz5cDpwHySla5VwCNpzDTlPgSxdgbCBuGrgXuBTyM3S4BDgS/tWLGyAdV4xU8AltggfJsyerqC+YrG1i1ADkqT1QbhBLI/LcIq2FnAGJlwJviFwL7uUlzJQH5n6921pntM9Pk3crg1ux646w3apvd8es3++cApNgi/pox+PMdnUcAngLPd+N0sB04FVld13HUc8FHgYxXNVxSTwI11C5GRsmW9APk7FsHagsbJwnGIhRApQuQom0FuMOcpo68pY2IbhPsD/wwcRvtmECn5wcCHEesny1i/A1yDrPazcfGOFSu/1khx8rSABzJJL+znBJ0/y2t2A0uV0T/KMW4HBcmahUngIeAKZfQ9gwwwl2Tthw3Co5GjmjTz+xngx/T3LD8J/CNwTRXWm9vH3gr8Cr2KPQ3co4wue/tyKvAXtE3m+I1lM3CsMvr7s7z/AOBy4KQc0y5LW7G3KqNfmWOgyExYDnwcSHrvfMSBcUaecTOQW9YamUuyAs8qxxrSlXo14uWerE6qzKyivVpGRHvfzYhJWzZrgROB19DpuANYDPypDcL3KqN7tic2COcDdwO/lmO+B4D1hTnPlNFWGf115AOkmVrvtkG4oKg5PeWydfk7G8D1wC+kvOTfgDNGUaltEL4GCUSZR69DaxdwgzL6B2XLoYx+BnFybaftaIP2nv4NwG+lvH0p+ZR6DXDMotvX7i7cK+5MrFPoTUwHWAIcVfScnnKYmJhYBRyb8vTTwAmj6BC1QbgYcZhFx3BxpZ4GfgJcVqFIdyJe7Gl6veQK+IA7j+7mUcSy6MdPgBXK6BMX3b72aSjpuEsZvY30hmWvL2NOT7HYIDwS+PNZXnKyMvqnVcmTk5XAEXRGlEXKZBF/RGWyK6N3A+cjvojuVbuBrMpvSXjfNuCDswzdQm5QhyujTfyJMs+x70i5fniJc3oKwAbhPsANpDtDLx+19rERLkjjTGAhvWGdU8B/Al+tWi5l9P3A3zsZIpkiL/lC4P1Jq7Yy+jrgtoQh7wNep4xepYze3v1kmYqdtn/5pRLn9BTD55HMpyS+B5xboSx5ORuJxGvSuVq3ELN2VY0+gUuRLWp38EoDCTA5JeV9pyHh2iAWx7nAkcro76RNVJpiK6N/hhxxdXNQWXN6hscG4WlI2GcS24HjldG7KhQpMzYIXwmEtCPMoK08u4AvKKMfqkk8lNGPIdbCLto3G2g70k63Qdiz8Lltw1JgGXCwMvov43HhSZRdaCEpEsrngI8oNggPBT4zy0vOUEY/XJU8ebBBuBA5L47HrUf72WngYQpKvBiSaxFnV7cjrYGkkp7lovw6UEZPKaPvd172vtRRQeU5Nczp6YNLlPhrJEkhia8oo79coUh5eTfwCnq/05HD7GpnRdaKk+FqJLAortQgQTTvQFbnoShNsW0QNklOW6wsTtiTnWazeRLpceCPUHxgUWHYIDwYOIvORSPax04B6xDH1aiwBniQ3r02yJHwh1xwysCUuWKneb+fKnFOzwC41fqClKcnkX31tgpFysu5SEhzPFwzOrP+OXCRMnpHfeJ14nwUH0csiUi5ob3XPgZJhx2YMhU7LWHgkZTrnppoNptvQNJsk/gzZfR3q5QnDy7C7DjEjI0UJFKW3cAXZ4vFrgtl9L8C36RdYy1elGQRcN4w45ei2DYI9yU9a+XeMub0DEWQcv1x4JIqBcmDDcJ5wEVIzHX8zDoywR8ErqpHukx8EthCr0neBF5tgzDt79KXwhXbBTesRUyjJG4tek7P0CxLuX79KMaBxzgZ2fLFTfBo9dsGXFpWbbEiUEavR8qITdF7/DUBfMLlk+emMMW2QXiYDcKzkeyS5Skvu0sZ7U3x0eOQlOv/VKUQebBB+DzEKoyKEsbDR6eRNNNv1CNdLi5D4u67U16byOL4vkEGTTtT3sflE2dlr1nGivMnOcbMShZZp5B84S8ro2c7py2bUZV1r5TrP6xo/kE4Ddif5Hjwp4BPj2ogTRxl9BM2CK9DYsKjwJroM80D3mOD8AZl9IY8486mjEVX2LxIGV3W/jqLrAcg+5bNyujrS5IjC6Moa1Ixwkll9P9VMPegHE1bAeLKPQWsbrVaAxf0qIGrkGi/F9Kbs30gUl7s0jwDVhWgsobRKYv0jroFyEFVsibVzxqZ46EUor1nd8HA7a1W68rFd9zYr5rLyOCO4i6kvdeOWyAN4DfzjlmVYttWq1VojXHPHk8UudXNvGaz+dqqhSmAbyA30+7Chw3St0qpVKXYpzabzTL214NwU90C5GAuyVo162gfE8X/XQCc547C5hLLkfTNpPLIuX0Fs334LTnG2Zv+N4kLbRDeWlKwQD9Z4w6pOvfXMLdk7YsNwrcAHwFeRvY8gC3K6GHTd/8GeBtSVrg773op8FZGK4w0FZeHfS6iQy16Pfyp6ZlppCn2FmX0vinPpQl3CFKw/iMkRzFNAJ+iuBK2EbllrZG5JGtfbBC+CvgH6kkmegT4OlK9M4o6ixR8AZICeWfWbKiaORN4Acke/i0MUBiiyGKGP1ZGXwv8KtKfKYkVNgh/sag5PbVzLDX1WHe11r6InAEnpUC+GHhXHbLlweVfn0D75hTfWuxGbpy5Yz/KKGY4iTQdS+pw0KD4Fduzh9JqtR4F/o7OPTbu5wXAScP2yKqA85GMLuhcracRHbpskIKRZRUztEhCeRKvK2NOTy3cRmfyQqW4I60vAP9Lsof8RUhFlZHEtfU9is72QHGH2SeV0XkCxZ6lTDPq9pTrh5Y4p6dCXNbX24FvIdFeWxIeZcvwJLIHjRcuiJR8HnD8KK7arsHGxxBPeES8RPK/K6MHDokt80jgwZTrI/dL9gyOMvpm0n0qVfUJ10gwz6H0Nsd7IfCHwMUly5AZV4Tk/UiMfpLDbCuzl37uS5nFDLcixe+6GShbxeNJQxm9CVm1d9J7BtxEVu1Rqo77y8DvkZxDPgXcpIxOWxgzUbZHM6mSom/x4ymDmxDvcdyBBrIi7guckVQksGpc4MwHkUaW3VFmLeCnwGeHnadsxV6YcG3kM248cw93Xr0aWbW7yw01gDcDL6lHug7e6B5xEzzKIZ8Eriwi+abMYoYHkbw6D+Tl83gyYJAm9klFAhcjgSC1YYNwb2S1jm9H42fX31NGF9I7vMwV+00p1x8tcU7PYFRtRZWSeeV6ZH0KSaboPtduAEfbIDysjLkzciLi4Euq+LIFKZVUCKUotmu/mtZM7D/KmNMzFElOziU2CIuoAZ9URre0YzB3BPct0jtbripr7tlwIdd/QHrRxduU0YUVtihcsbcuf2djYmLiYtIDUUaymdseTtKeroEUMxgYG4TLEGXq5slhxs3A5ciRUbQaxpX7FTYIjyh5/g5cjfDIYQadN5xppJ/XlUXOWWTNs4U2CIOJiYm7gA+lvOxeZfQDRc3pKYy0aiNXOOXMjQ3Cw5EMrCTuG2TMrLj+XN+k1+RvIOGbv17m/Am8keQIMxCH2bUu0KYw0gJU9rZBmOeXvxjpotkv4KWMKip5Zc3CJPAQ0kf5ngLHHVVZ70B6SnfzMuA+G4QbgKztcZpIEFJalVqYJaClQK5CCu93x01MIJ+rElzV3vfRtlzi3voW0lPsxqLnTVPEJuklaQfl+u7m3AVRhqwARwKhDcJlwwYLxBhVWf8WcTo9N+X5g5ldUfPwMMn9novmUeAJekOYZyjus2Th7Ugac7w+W7Q92IbUAizceVlVyt3d1HzUMCDPYQ6k/jkGltW176ni7zMDnKmMLj1xxGVEbSL56CspvqJwXE+x99LZ1jceYWbK6rJSRfmYrwCnj1LvpJwkOX9GlYFlVUbfaIPwTMrrnNFClPrOksZPIjr26o7w6vneu7iLw5Fwz+cjyr8L6a+13Y21M/bvM4iDbguy8u6I96x2EWbnIFZQd+XRGUpwmMUpU7HvB853SQJzmSq/iMMylKzK6KttED6OpEKmmeWD8CPk5n5XgWNmIR47HhHV6wbABuEBiH/hWOB5iEJHCSTx9yTRMa4NwvhcDcSK6h5nBvGLfFUZvTHn58lMkYq9EcnoWgfcrIxeV+DYdfAYcIky+u66BclAYbIqo2+xQfgSxIRcARyBKHme78pOYAPwbaSlk46vZhUSrdjdit10ZvJKZA+8P+JU617ZI9KuZ6F77hYS0164wyzOMAJ7PCONDcKPIllUcV/SDHLjsUhySJNOPYgfRQ1L92rdcvOeX9aWZGZGRJ9rJVo9njx0r9iRib0QyWOIVzft7tZZBN2r9W7gX6rwM3jF9owzu+hVLkhW3CRPfZqC57V0W4hS/w9QST82r9ieccaSrIRpjrG4uRx15ZhAzPXoEa360f+hM6Ksm0kko3E98Lm8zfUGxSu2Z5x5Glkp59OrdElm8n8jOd3fUUYnJcYk4o62FrrHXu6hEP2yyNHYJhcvUAlesT3jzEbkDHoJnUdYcZN8J3IcN3BIrvP4b3OPTcMIXBResT3jzONIqaGFtE3qiB3AD5AAqnUul3ts8IrtGWc2IDHw5yAtdOYjoZzfRRoN3FdGnPYo4M+xPWONK2C4H+1FbArYXFPATOlE59j/D6WId7YitGZUAAAAAElFTkSuQmCC"/>
</a>

</div>
<nav class="collapse navbar-collapse bs-navbar-collapse" role="navigation">
<ul class="nav navbar-nav">
<li>
<a href="/qps">
Requests statistics
</a>
</li>
<li>

<li class="dropdown">
<a href="#" class="dropdown-toggle disabled" data-toggle="dropdown">Performance profiling<span class="caret"></span></a>
<ul class="dropdown-menu" role="menu">

<li><a href="/prof?command=lookup goroutine">lookup goroutine</a></li>
<li><a href="/prof?command=lookup heap">lookup heap</a></li>
<li><a href="/prof?command=lookup threadcreate">lookup threadcreate</a></li>
<li><a href="/prof?command=lookup block">lookup block</a></li>
<li><a href="/prof?command=get cpuprof">get cpuprof</a></li>
<li><a href="/prof?command=get memprof">get memprof</a></li>
<li><a href="/prof?command=gc summary">gc summary</a></li>

</ul>
</li>

<li>
<a href="/healthcheck">
Healthcheck
</a>
</li>

<li>
<a href="/task" class="dropdown-toggle disabled" data-toggle="dropdown">Tasks</a>
</li>

<li>
<a href="/pipeline">Pipeline Queue</a>
</li>

<li class="dropdown">
<a href="#" class="dropdown-toggle disabled" data-toggle="dropdown">Config Status<span class="caret"></span></a>
<ul class="dropdown-menu" role="menu">
<li><a href="/listconf?command=conf">Configs</a></li>
<li><a href="/listconf?command=router">Routers</a></li>
<li><a href="/listconf?command=filter">Filters</a></li>
</ul>
</li>
</ul>
</nav>
</div>
</header>

<div class="container">
{{template "content" .}}
</div>

<script src="//code.jquery.com/jquery-1.11.1.min.js"></script>
<script src="//maxcdn.bootstrapcdn.com/bootstrap/3.2.0/js/bootstrap.min.js"></script>
<script src="//cdn.datatables.net/1.10.2/js/jquery.dataTables.min.js"></script>
<script src="//cdn.datatables.net/plug-ins/725b2a2115b/integration/bootstrap/3/dataTables.bootstrap.js
"></script>

<script type="text/javascript">
$(document).ready(function() {
    $('.table').dataTable();
});
</script>
{{template "scripts" .}}
</body>
</html>
`
