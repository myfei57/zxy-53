package console

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleAlarms(w http.ResponseWriter, _ *http.Request) {
	files, _ := s.st.List()
	lastAudit, _ := s.log.Last()
	writeJSON(w, http.StatusOK, map[string]any{
		"room_alarms":   s.alarmLog.List(),
		"leak_alarms":   s.leakBoard.List(),
		"confirmed":     s.mark.IDs(),
		"mark_count":    s.mark.Count(),
		"interlock":     s.interlock.Actions(),
		"damper_closed": s.interlock.Damper.Closed,
		"detector":      s.detector.Summary(),
		"detector_smoke": s.detector.Smoke(),
		"audit_recent":  s.log.Recent(20),
		"last_audit":    lastAudit,
		"files":         files,
	})
}

func (s *Server) handleAlarmByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if alarm, ok := s.alarmLog.Get(id); ok {
		writeJSON(w, http.StatusOK, map[string]any{"type": "room", "alarm": alarm})
		return
	}
	if alarm, ok := s.leakBoard.Get(id); ok {
		writeJSON(w, http.StatusOK, map[string]any{"type": "leak", "alarm": alarm})
		return
	}
	writeError(w, http.StatusNotFound, "alarm not found")
}

func (s *Server) handleFireSmoke(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room")
	s.detector.Detect()
	actions := s.interlock.OnSmoke()
	_, _ = s.log.Record("fire-smoke", roomID, joinOps(actions))
	writeJSON(w, http.StatusOK, map[string]any{
		"actions": actions,
		"detector": s.detector.Summary(),
	})
}

func (s *Server) handleFireReset(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room")
	s.detector.Reset()
	actions := s.interlock.Reset()
	_, _ = s.log.Record("fire-reset", roomID, joinOps(actions))
	writeJSON(w, http.StatusOK, map[string]any{
		"actions": actions,
		"detector": s.detector.Summary(),
	})
}

func (s *Server) handleRackMove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input struct {
		Row      string `json:"row"`
		Position int    `json:"position"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.racks.Move(id, input.Row, input.Position)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, _ = s.log.Record("rack-move", id, input.Row+":"+strconv.Itoa(input.Position))
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	samples, _ := s.st.ReadLines("samples.log")
	if action := r.URL.Query().Get("action"); action != "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"action":  action,
			"entries": s.log.ByAction(action),
			"count":   len(s.log.ByAction(action)),
			"dir":     s.st.Dir(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":   s.log.Recent(100),
		"count":     s.log.Count(),
		"samples":   samples,
		"dir":       s.st.Dir(),
	})
}
