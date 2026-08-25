package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Get("/", s.handleRoomsPage)
	r.Get("/healthz", s.handleHealth)
	r.Get("/rooms", s.handleRoomsPage)
	r.Get("/power", s.handlePowerPage)
	r.Get("/env", s.handleEnvPage)
	r.Get("/alarms", s.handleAlarmsPage)
	r.Get("/api/rooms", s.handleListRooms)
	r.Post("/api/rooms", s.handleCreateRoom)
	r.Delete("/api/rooms/{id}", s.handleDeleteRoom)
	r.Post("/api/rooms/{id}/temp", s.handleSetTemp)
	r.Post("/api/rooms/{id}/expand", s.handleExpandRoom)
	r.Get("/api/racks", s.handleListRacks)
	r.Post("/api/racks/{id}/move", s.handleRackMove)
	r.Get("/api/namespaces", s.handleListNamespaces)
	r.Post("/api/namespaces", s.handleCreateNamespace)
	r.Delete("/api/namespaces/{name}", s.handleDeleteNamespace)
	r.Get("/api/power", s.handlePowerSummary)
	r.Post("/api/ups/{id}/transfer", s.handleUpsTransfer)
	r.Post("/api/ups/{id}/concurrent-transfer", s.handleUpsConcurrentTransfer)
	r.Post("/api/pdu/{id}/poweroff", s.handlePduPowerOff)
	r.Post("/api/pdu/{id}/restore", s.handlePduRestore)
	r.Post("/api/quota/{room}/ceiling", s.handleSetQuotaCeiling)
	r.Get("/api/env", s.handleEnvSummary)
	r.Post("/api/sensor/{id}/calibrate", s.handleCalibrateSensor)
	r.Post("/api/ac/{room}/failover", s.handleAcFailover)
	r.Post("/api/leak/{probe}/alarm", s.handleLeakAlarm)
	r.Post("/api/leak/alarms/{id}/confirm", s.handleLeakConfirm)
	r.Get("/api/alarms", s.handleAlarms)
	r.Get("/api/alarms/{id}", s.handleAlarmByID)
	r.Post("/api/fire/{room}/smoke", s.handleFireSmoke)
	r.Post("/api/fire/{room}/reset", s.handleFireReset)
	r.Get("/api/audit", s.handleAudit)
	return r
}
