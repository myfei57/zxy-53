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

type Config struct {
	Addr    string
	DataDir string
}

type Server struct {
	st         *store.Store
	namespaces *ns.Registry
	nsCatalog  *ns.Catalog
	rooms      *room.Catalog
	racks      *rack.Mapping
	upsUnits   map[string]*ups.Unit
	pdus       map[string]*pdu.PDU
	mains      map[string]*pdu.Mains
	sw         *pdu.Switch
	acClusters map[string]*ac.Cluster
	cooling    room.CoolingModel
	leakZones  *leak.ZoneMapping
	leakProbes *leak.ProbeRegistry
	leakBoard  *leak.AlarmBoard
	alarmLog   *room.AlarmLog
	sensors    *sensor.Registry
	offsets    *sensor.OffsetTable
	reader     *sensor.Reader
	quotas     *quota.Store
	log        *audit.Log
	mark       *audit.Mark
	interlock  *fire.Interlock
	detector   *fire.Detector
}
