package console

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"dcims/internal/ac"
	"dcims/internal/leak"
	"dcims/internal/room"
)

func (s *Server) handleEnvSummary(w http.ResponseWriter, _ *http.Request) {
	acSummary := make(map[string]map[string]string, len(s.acClusters))
	acUnits := make(map[string][]ac.CRAC, len(s.acClusters))
	cooling := make(map[string]map[string]any, len(s.acClusters))
	for roomID, cluster := range s.acClusters {
		acSummary[roomID] = ac.Summary(cluster)
		acUnits[roomID] = cluster.Units()
		running := cluster.Running()
		temp, alarm := s.cooling.Evaluate(running)
		cooling[roomID] = map[string]any{
			"running": running,
			"temp":    temp,
			"alarm":   alarm,
		}
	}
	leakSummary := map[string]any{
		"zones":          s.leakZones.All(),
		"zone_version":   s.leakZones.Version(),
		"probes":         s.leakProbes.List(),
		"unconfirmed":    len(s.leakBoard.Unconfirmed()),
		"cached_rooms":   s.rooms.CachedZones(),
		"offset_revision": s.offsets.Revision(),
	}
	samples, _ := s.st.ReadLines("samples.log")
	if len(samples) > 10 {
		samples = samples[len(samples)-10:]
	}
	lastReading, _ := s.reader.Last()
	writeJSON(w, http.StatusOK, map[string]any{
		"sensors":  s.sensors.Sensors(),
		"offsets":  s.offsets.All(),
		"readings": s.reader.Recent(5),
		"last_reading": lastReading,
		"ac":       acSummary,
		"ac_units": acUnits,
		"cooling":  cooling,
		"leak":     leakSummary,
		"samples":  samples,
	})
}

func (s *Server) handleCalibrateSensor(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input struct {
		Offset float64 `json:"offset"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	offset, err := s.offsets.Calibrate(id, input.Offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.log.Record("sensor-calibrate", id, strconv.FormatFloat(input.Offset, 'f', 1, 64))
	writeJSON(w, http.StatusOK, offset)
}

func (s *Server) handleAcFailover(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room")
	cluster, ok := s.acClusters[roomID]
	if !ok {
		writeError(w, http.StatusNotFound, "crac cluster not found")
		return
	}
	actions, err := ac.Failover(cluster, s.cooling)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	_, _ = s.log.Record("ac-failover", roomID, joinOps(actions))
	writeJSON(w, http.StatusOK, map[string]any{
		"actions": actions,
		"summary": ac.Summary(cluster),
	})
}

func (s *Server) handleLeakAlarm(w http.ResponseWriter, r *http.Request) {
	probeID := chi.URLParam(r, "probe")
	if _, ok := s.leakProbes.Get(probeID); !ok {
		writeError(w, http.StatusNotFound, "leak probe not found")
		return
	}
	zone, rev, err := room.RouteLeak(s.rooms, s.leakZones, probeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	alarm, err := s.leakBoard.Raise(probeID, zone)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.log.Record("leak-alarm", probeID, zone+" rev="+strconv.Itoa(rev))
	writeJSON(w, http.StatusCreated, alarm)
}

func (s *Server) handleLeakConfirm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	results := leak.ConfirmMany(s.leakBoard, s.mark, []string{id})
	alarm, ok := s.leakBoard.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "alarm not found")
		return
	}
	_, _ = s.log.Record("leak-confirm", id, alarm.Zone)
	writeJSON(w, http.StatusOK, map[string]any{
		"alarm":          alarm,
		"confirmed":      results[id],
		"mark_confirmed": s.mark.IsConfirmed(id),
	})
}
