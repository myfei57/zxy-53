package console

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"

	"dcims/internal/quota"
	"dcims/internal/rack"
	"dcims/internal/ups"
)

func (s *Server) handlePowerSummary(w http.ResponseWriter, _ *http.Request) {
	upsSummary := make([]map[string]string, 0, len(s.upsUnits))
	for _, unit := range s.upsUnits {
		upsSummary = append(upsSummary, ups.Summary(unit))
	}
	mainsSummary := make([]map[string]string, 0, len(s.mains))
	for id, mains := range s.mains {
		mainsSummary = append(mainsSummary, map[string]string{
			"id":       id,
			"state":    mains.Current(),
			"previous": mains.Last(),
			"captured": mains.CapturedState(),
			"observed": strconv.Itoa(mains.Observed()),
		})
	}
	pduSummary := make([]map[string]any, 0, len(s.pdus))
	for id, pduUnit := range s.pdus {
		pduID, roomID := pduUnit.IDAndRoom()
		branches := make([]map[string]any, 0, len(pduUnit.Branches()))
		for _, branch := range pduUnit.Branches() {
			branches = append(branches, map[string]any{
				"id":     branch.ID,
				"label":  branch.Label,
				"closed": branch.Closed,
			})
		}
		pduSummary = append(pduSummary, map[string]any{
			"id":          id,
			"pdu_id":      pduID,
			"room_id":     roomID,
			"main_closed": pduUnit.MainClosed(),
			"branches":    branches,
			"operations":  pduUnit.Operations(),
		})
	}
	baselineTotal := 0.0
	totalPower := 0.0
	for _, b := range s.quotas.All() {
		baselineTotal += b.BaselineKW
		totalPower += b.InstalledKW
	}
	pue := quota.ComputePUE(totalPower*1.1, baselineTotal)
	writeJSON(w, http.StatusOK, map[string]any{
		"ups":          upsSummary,
		"mains":        mainsSummary,
		"pdus":         pduSummary,
		"switches":     s.sw.AllPaths(),
		"switch_count": s.sw.Count(),
		"pue":          pue,
		"efficiency":   quota.Efficiency(pue),
		"baseline_kw":  baselineTotal,
		"installed_kw": totalPower,
	})
}

func (s *Server) handleUpsTransfer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	unit, ok := s.upsUnits[id]
	if !ok {
		writeError(w, http.StatusNotFound, "ups not found")
		return
	}
	var input struct {
		MainsState string `json:"mains_state"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mains := s.mains[id]
	mains.Set(input.MainsState)
	mains.Capture()
	if err := ups.Transfer(unit, mains, s.sw); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.log.Record("ups-transfer", id, input.MainsState)
	writeJSON(w, http.StatusOK, ups.Summary(unit))
}

func (s *Server) handleUpsConcurrentTransfer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	unit, ok := s.upsUnits[id]
	if !ok {
		writeError(w, http.StatusNotFound, "ups not found")
		return
	}
	var input struct {
		MainsState string `json:"mains_state"`
		Count      int    `json:"count"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Count <= 0 {
		input.Count = 8
	}
	mains := s.mains[id]
	mains.Set(input.MainsState)
	mains.Capture()
	var wg sync.WaitGroup
	for i := 0; i < input.Count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = ups.TransferConcurrent(unit, mains, s.sw)
		}()
	}
	wg.Wait()
	_, _ = s.log.Record("ups-concurrent-transfer", id, strconv.Itoa(input.Count))
	writeJSON(w, http.StatusOK, ups.Summary(unit))
}

func (s *Server) handlePduPowerOff(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pduUnit, ok := s.pdus[id]
	if !ok {
		writeError(w, http.StatusNotFound, "pdu not found")
		return
	}
	var input struct {
		Branches []string `json:"branches"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, roomID := pduUnit.IDAndRoom()
	rackRecord := rack.Rack{}
	racks := s.racks.ByRoom(roomID)
	if len(racks) > 0 {
		rackRecord = racks[0]
	}
	ops, err := rack.PowerOff(pduUnit, rackRecord, input.Branches)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	branchStates := make(map[string]any, len(input.Branches))
	for _, branchID := range input.Branches {
		if branch, ok := pduUnit.BranchState(branchID); ok {
			branchStates[branchID] = branch.Closed
		}
	}
	_, _ = s.log.Record("pdu-poweroff", id, joinOps(ops))
	writeJSON(w, http.StatusOK, map[string]any{
		"operations":   ops,
		"main_closed":  pduUnit.MainClosed(),
		"branch_closed": branchStates,
	})
}

func (s *Server) handlePduRestore(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pduUnit, ok := s.pdus[id]
	if !ok {
		writeError(w, http.StatusNotFound, "pdu not found")
		return
	}
	if err := rack.PowerRestore(pduUnit); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = s.log.Record("pdu-restore", id, "all breakers open")
	writeJSON(w, http.StatusOK, map[string]string{"status": "restored"})
}

func (s *Server) handleSetQuotaCeiling(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room")
	var input struct {
		KW float64 `json:"kw"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.quotas.SetCeiling(roomID, input.KW)
	_, _ = s.log.Record("quota-ceiling", roomID, strconv.FormatFloat(input.KW, 'f', 1, 64))
	writeJSON(w, http.StatusOK, map[string]any{
		"room_id":    roomID,
		"ceiling_kw": input.KW,
	})
}

func joinOps(ops []string) string {
	joined := ""
	for i, op := range ops {
		if i > 0 {
			joined += ","
		}
		joined += op
	}
	return joined
}
