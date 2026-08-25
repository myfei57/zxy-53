package console

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"dcims/internal/ns"
	"dcims/internal/room"
	"dcims/internal/sensor"
)

func (s *Server) handleListRooms(w http.ResponseWriter, _ *http.Request) {
	namespaces := make([]map[string]any, 0, s.namespaces.Count())
	for _, scope := range s.namespaces.List() {
		rackCount := 0
		for _, r := range s.rooms.List() {
			if r.Namespace == scope.Name {
				rackCount += len(s.racks.ByRoom(r.ID))
			}
		}
		namespaces = append(namespaces, map[string]any{
			"name":       scope.Name,
			"region":     scope.Region,
			"owner":      scope.Owner,
			"capacity":   scope.Capacity,
			"room_count": s.nsCatalog.RoomCount(scope.Name),
			"rack_count": rackCount,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"rooms":      s.rooms.List(),
		"namespaces": namespaces,
	})
}

func (s *Server) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID            string  `json:"id"`
		Name          string  `json:"name"`
		Namespace     string  `json:"namespace"`
		Zone          string  `json:"zone"`
		CoolingTarget float64 `json:"cooling_target"`
		InstalledKW   float64 `json:"installed_kw"`
		SensorID      string  `json:"sensor_id"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, ok := s.namespaces.Lookup(input.Namespace); !ok {
		writeError(w, http.StatusBadRequest, "namespace not found")
		return
	}
	if s.nsCatalog.HasRoom(input.Namespace, input.ID) {
		writeError(w, http.StatusBadRequest, "room already registered in namespace")
		return
	}
	created := room.Room{
		ID:            input.ID,
		Name:          input.Name,
		Namespace:     input.Namespace,
		Zone:          input.Zone,
		CoolingTarget: input.CoolingTarget,
		InstalledKW:   input.InstalledKW,
		BaselineKW:    input.InstalledKW,
		SensorID:      input.SensorID,
	}
	if err := s.rooms.Add(created); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.SensorID != "" {
		_ = s.sensors.Add(sensorFor(input.SensorID, input.ID))
		_, _ = s.offsets.Calibrate(input.SensorID, 0)
	}
	_, _ = s.log.Record("room-create", input.ID, input.Namespace)
	writeJSON(w, http.StatusCreated, created)
}

func sensorFor(id, roomID string) sensor.Sensor {
	return sensor.Sensor{ID: id, RoomID: roomID, Kind: "temp-humidity", Unit: "celsius"}
}

func (s *Server) handleDeleteRoom(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.rooms.Remove(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	_, _ = s.log.Record("room-delete", id, "removed")
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

func (s *Server) handleSetTemp(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input struct {
		RawTemp  float64 `json:"raw_temp"`
		Humidity float64 `json:"humidity"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	display, humidity, err := room.DisplayTemp(s.rooms, s.reader, id, input.RawTemp, input.Humidity)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err := s.rooms.SetTemp(id, display, humidity); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	_ = s.st.AppendLine("samples.log", room.SampleLine(id, display, humidity))
	writeJSON(w, http.StatusOK, map[string]float64{"display_temp": display, "humidity": humidity})
}

func (s *Server) handleExpandRoom(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input struct {
		AddKW float64 `json:"add_kw"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := room.Expand(s.rooms, s.quotas, id, input.AddKW)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, _ = s.log.Record("room-expand", id, strconv.FormatFloat(input.AddKW, 'f', 1, 64))
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleListNamespaces(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.namespaces.List())
}

func (s *Server) handleListRacks(w http.ResponseWriter, r *http.Request) {
	if asset := r.URL.Query().Get("asset"); asset != "" {
		rackRecord, ok := s.racks.ResolveAsset(asset)
		if !ok {
			writeError(w, http.StatusNotFound, "asset not found")
			return
		}
		location, _ := s.racks.LatestLocation(rackRecord.ID)
		writeJSON(w, http.StatusOK, map[string]any{
			"rack":            rackRecord,
			"latest_location": location,
			"count":           s.racks.Count(),
		})
		return
	}
	items := make([]map[string]any, 0, s.racks.Count())
	for _, rackRecord := range s.racks.All() {
		location, _ := s.racks.LatestLocation(rackRecord.ID)
		first, _ := s.racks.HistoryAt(rackRecord.ID, 1)
		items = append(items, map[string]any{
			"id":              rackRecord.ID,
			"name":            rackRecord.Name,
			"room_id":         rackRecord.RoomID,
			"asset_id":        rackRecord.AssetID,
			"row":             rackRecord.Row,
			"position":        rackRecord.Position,
			"mapping_rev":     rackRecord.MappingRev,
			"latest_location": location,
			"first_location":  first,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"racks": items,
		"count": s.racks.Count(),
	})
}

func (s *Server) handleCreateNamespace(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Region   string `json:"region"`
		Owner    string `json:"owner"`
		Capacity int    `json:"capacity"`
	}
	if err := readJSONBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ns.ValidateName(input.Name); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.namespaces.Register(ns.Scope{
		Name:     input.Name,
		Region:   input.Region,
		Owner:    input.Owner,
		Capacity: input.Capacity,
	}); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_, _ = s.log.Record("namespace-create", input.Name, input.Region)
	writeJSON(w, http.StatusCreated, map[string]string{"status": "created", "name": input.Name})
}

func (s *Server) handleDeleteNamespace(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if err := s.namespaces.Remove(name); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	_, _ = s.log.Record("namespace-delete", name, "removed")
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "name": name})
}
