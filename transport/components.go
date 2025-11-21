package transport

import "fmt"

type Battery struct {
	Capacity int
	Current  int
}

func NewBattery(capacity int) *Battery {
	return &Battery{
		Capacity: capacity,
		Current:  capacity,
	}
}

func (b *Battery) Consume(amount int) {
	if b.Current-amount < 0 {
		b.Current = 0
	} else {
		b.Current -= amount
	}
}

func (b *Battery) GetLevel() int {
	return b.Current
}

func (b *Battery) IsLow() bool {
	return b.Current < b.Capacity/4
}

type GPS struct {
	CurrentLocation string
	Destination     string
}

func NewGPS() *GPS {
	return &GPS{
		CurrentLocation: "garage",
		Destination:     "",
	}
}

func (g *GPS) SetDestination(location string) {
	g.Destination = location
}

func (g *GPS) MoveTo(location string) {
	g.CurrentLocation = location
	fmt.Printf("moved to: %s\n", location)
}

type MissionData struct {
	CurrentMission string
	MissionQueue   []string
	IsActive       bool
}

func NewMissionData() *MissionData {
	return &MissionData{
		CurrentMission: "",
		MissionQueue:   make([]string, 0),
		IsActive:       false,
	}
}

func (m *MissionData) AssignMission(mission string) {
	if m.CurrentMission == "" {
		m.CurrentMission = mission
		m.IsActive = true
	} else {
		m.MissionQueue = append(m.MissionQueue, mission)
	}
}

func (m *MissionData) CompleteMission() {
	m.CurrentMission = ""
	m.IsActive = false
	if len(m.MissionQueue) > 0 {
		m.CurrentMission = m.MissionQueue[0]
		m.MissionQueue = m.MissionQueue[1:]
		m.IsActive = true
	}
}

func (m *MissionData) HasPendingMissions() bool {
	return len(m.MissionQueue) > 0
}
