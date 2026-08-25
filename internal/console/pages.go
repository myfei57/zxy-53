package console

import "net/http"

var roomsBody = `
<h2>机房与命名空间</h2>
<p>机房、机柜与资产映射在此维护，机柜搬位后映射刷新会同步到告警定位。</p>
<pre id="out">loading</pre>
` + pageScript("/api/rooms")

var powerBody = `
<h2>供电链路</h2>
<p>市电状态、UPS 输出路径、PDU 支路与总闸下电顺序、机柜用电基线与 PUE。</p>
<pre id="out">loading</pre>
` + pageScript("/api/power")

var envBody = `
<h2>机房环境</h2>
<p>温湿度读数、传感器校准偏移、精密空调主备状态、漏水区段映射与告警。</p>
<pre id="out">loading</pre>
` + pageScript("/api/env")

var alarmsBody = `
<h2>告警与审计</h2>
<p>动环告警、漏水告警、确认标记、消防联动动作与审计流水。</p>
<pre id="out">loading</pre>
` + pageScript("/api/alarms")

func (s *Server) handleRoomsPage(w http.ResponseWriter, _ *http.Request) {
	renderPage(w, "机房", roomsBody)
}

func (s *Server) handlePowerPage(w http.ResponseWriter, _ *http.Request) {
	renderPage(w, "供电", powerBody)
}

func (s *Server) handleEnvPage(w http.ResponseWriter, _ *http.Request) {
	renderPage(w, "环境", envBody)
}

func (s *Server) handleAlarmsPage(w http.ResponseWriter, _ *http.Request) {
	renderPage(w, "告警", alarmsBody)
}
