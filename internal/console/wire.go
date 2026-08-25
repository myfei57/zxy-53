package console

import (
	"dcims/internal/ac"
	"dcims/internal/audit"
	"dcims/internal/fire"
	"dcims/internal/leak"
	"dcims/internal/ns"
	"dcims/internal/pdu"
	"dcims/internal/quota"
	"dcims/internal/rack"
	"dcims/internal/room"
	"dcims/internal/sensor"
	"dcims/internal/store"
	"dcims/internal/ups"
)

func BuildServer(cfg Config) (*Server, error) {
	st, err := store.New(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	namespaces := ns.NewRegistry()
	nsCatalog := ns.NewCatalog()
	rooms, err := room.NewCatalog(st, nsCatalog)
	if err != nil {
		return nil, err
	}
	racks, err := rack.NewMapping(st)
	if err != nil {
		return nil, err
	}
	leakZones, err := leak.NewZoneMapping(st)
	if err != nil {
		return nil, err
	}
	leakProbes, err := leak.NewProbeRegistry(st)
	if err != nil {
		return nil, err
	}
	leakBoard, err := leak.NewAlarmBoard(st)
	if err != nil {
		return nil, err
	}
	alarmLog, err := room.NewAlarmLog(st)
	if err != nil {
		return nil, err
	}
	sensors, err := sensor.NewRegistry(st)
	if err != nil {
		return nil, err
	}
	offsets, err := sensor.NewOffsetTable(st)
	if err != nil {
		return nil, err
	}
	quotas, err := quota.NewStore(st)
	if err != nil {
		return nil, err
	}
	log, err := audit.NewLog(st)
	if err != nil {
		return nil, err
	}
	mark, err := audit.NewMark(st)
	if err != nil {
		return nil, err
	}
	server := &Server{
		st:         st,
		namespaces: namespaces,
		nsCatalog:  nsCatalog,
		rooms:      rooms,
		racks:      racks,
		upsUnits:   make(map[string]*ups.Unit),
		pdus:       make(map[string]*pdu.PDU),
		mains:      make(map[string]*pdu.Mains),
		sw:         pdu.NewSwitch(),
		acClusters: make(map[string]*ac.Cluster),
		cooling:    room.NewCoolingModel(30),
		leakZones:  leakZones,
		leakProbes: leakProbes,
		leakBoard:  leakBoard,
		alarmLog:   alarmLog,
		sensors:    sensors,
		offsets:    offsets,
		reader:     sensor.NewReader(offsets, 64),
		quotas:     quotas,
		log:        log,
		mark:       mark,
	}
	if err := server.seed(); err != nil {
		return nil, err
	}
	return server, nil
}

func (s *Server) seed() error {
	if err := s.namespaces.Register(ns.Scope{Name: "dc-a", Region: "east", Owner: "ops-a", Capacity: 40}); err != nil {
		return err
	}
	if err := s.namespaces.Register(ns.Scope{Name: "dc-b", Region: "west", Owner: "ops-b", Capacity: 24}); err != nil {
		return err
	}
	rooms := []room.Room{
		{ID: "R1", Name: "机房一号", Namespace: "dc-a", Zone: "A", CoolingTarget: 26, InstalledKW: 100, BaselineKW: 100, SensorID: "S1"},
		{ID: "R2", Name: "机房二号", Namespace: "dc-b", Zone: "B", CoolingTarget: 26, InstalledKW: 200, BaselineKW: 200, SensorID: "S2"},
	}
	for _, r := range rooms {
		if err := s.rooms.Add(r); err != nil {
			return err
		}
	}
	rackList := []rack.Rack{
		{ID: "RK1", Name: "A-01", RoomID: "R1", AssetID: "AST-001", Row: "A", Position: 1},
		{ID: "RK2", Name: "A-02", RoomID: "R1", AssetID: "AST-002", Row: "A", Position: 2},
		{ID: "RK3", Name: "B-01", RoomID: "R2", AssetID: "AST-003", Row: "B", Position: 1},
	}
	for _, r := range rackList {
		if err := s.racks.Register(r); err != nil {
			return err
		}
	}
	s.upsUnits["U1"] = ups.NewUnit("U1", "UPS-1")
	s.upsUnits["U2"] = ups.NewUnit("U2", "UPS-2")
	s.mains["U1"] = pdu.NewMains("normal")
	s.mains["U2"] = pdu.NewMains("normal")
	s.pdus["P1"] = pdu.NewPDU("P1", "R1", "PDU-A", []string{"B1", "B2", "B3"})
	s.pdus["P2"] = pdu.NewPDU("P2", "R2", "PDU-B", []string{"B4", "B5"})
	cluster1, err := ac.NewCluster(
		&ac.CRAC{ID: "AC1", RoomID: "R1", Role: "primary"},
		&ac.CRAC{ID: "AC2", RoomID: "R1", Role: "standby"},
	)
	if err != nil {
		return err
	}
	cluster2, err := ac.NewCluster(
		&ac.CRAC{ID: "AC3", RoomID: "R2", Role: "primary"},
		&ac.CRAC{ID: "AC4", RoomID: "R2", Role: "standby"},
	)
	if err != nil {
		return err
	}
	s.acClusters["R1"] = cluster1
	s.acClusters["R2"] = cluster2
	probes := []leak.Probe{
		{ID: "LP1", Name: "东区探头", Zone: "east"},
		{ID: "LP2", Name: "西区探头", Zone: "west"},
	}
	for _, probe := range probes {
		if err := s.leakProbes.Register(probe); err != nil {
			return err
		}
		if err := s.leakZones.Set(probe.ID, probe.Zone); err != nil {
			return err
		}
	}
	sensors := []sensor.Sensor{
		{ID: "S1", RoomID: "R1", Kind: "temp-humidity", Unit: "celsius"},
		{ID: "S2", RoomID: "R2", Kind: "temp-humidity", Unit: "celsius"},
	}
	for _, sensorItem := range sensors {
		if err := s.sensors.Add(sensorItem); err != nil {
			return err
		}
	}
	if _, err := s.offsets.Calibrate("S1", -4); err != nil {
		return err
	}
	if _, err := s.offsets.Calibrate("S2", 0); err != nil {
		return err
	}
	baselines := []quota.Baseline{
		{RoomID: "R1", InstalledKW: 100, BaselineKW: 100},
		{RoomID: "R2", InstalledKW: 200, BaselineKW: 200},
	}
	for _, b := range baselines {
		if err := s.quotas.Set(b); err != nil {
			return err
		}
	}
	interlock, err := fire.NewInterlock(&fire.Damper{ID: "D1", RoomID: "R1"}, cluster1, s.st)
	if err != nil {
		return err
	}
	s.interlock = interlock
	s.detector = &fire.Detector{}
	_, err = s.log.Record("server-start", "dcims", "control plane online")
	return err
}
