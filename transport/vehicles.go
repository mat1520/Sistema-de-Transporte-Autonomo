package transport

import "fmt"

type AutonomousBus struct {
	ID           string
	IsRunning    bool
	Battery      *Battery
	GPS          *GPS
	MissionData  *MissionData
	PassengerCap int
	CurrentLoad  int
	Route        string
}

func NewAutonomousBus(id string) *AutonomousBus {
	return &AutonomousBus{
		ID:           id,
		IsRunning:    false,
		Battery:      NewBattery(1000),
		GPS:          NewGPS(),
		MissionData:  NewMissionData(),
		PassengerCap: 50,
		CurrentLoad:  0,
		Route:        "",
	}
}

func (b *AutonomousBus) Start() {
	b.IsRunning = true
	fmt.Printf("[bus %s] starting engine\n", b.ID)
}

func (b *AutonomousBus) Stop() {
	b.IsRunning = false
	fmt.Printf("[bus %s] stopping engine\n", b.ID)
}

func (b *AutonomousBus) ReportStatus() string {
	status := "Idle"
	if b.IsRunning && b.MissionData.IsActive {
		status = "On Route"
	} else if b.IsRunning {
		status = "Ready"
	}

	mission := "Standby"
	if b.MissionData.CurrentMission != "" {
		mission = b.MissionData.CurrentMission
	}

	return fmt.Sprintf("[Bus] Status: %s - %s", status, mission)
}

func (b *AutonomousBus) AssignMission(mission string) {
	b.MissionData.AssignMission(mission)
}

func (b *AutonomousBus) ConsumeEnergy(amount int) {
	consumption := amount + (b.CurrentLoad * 2)
	b.Battery.Consume(consumption)
}

func (b *AutonomousBus) MoveTo(location string) {
	b.ConsumeEnergy(15)
	b.GPS.MoveTo(location)
}

func (b *AutonomousBus) Load(amount int) {
	if b.CurrentLoad+amount <= b.PassengerCap {
		b.CurrentLoad += amount
		fmt.Printf("[bus %s] loaded %d passengers\n", b.ID, amount)
	}
}

func (b *AutonomousBus) Unload() {
	fmt.Printf("[bus %s] unloaded %d passengers\n", b.ID, b.CurrentLoad)
	b.CurrentLoad = 0
}

type DeliveryDrone struct {
	ID          string
	IsRunning   bool
	Battery     *Battery
	GPS         *GPS
	MissionData *MissionData
	CargoCap    int
	CurrentLoad int
	Altitude    int
}

func NewDeliveryDrone(id string) *DeliveryDrone {
	return &DeliveryDrone{
		ID:          id,
		IsRunning:   false,
		Battery:     NewBattery(500),
		GPS:         NewGPS(),
		MissionData: NewMissionData(),
		CargoCap:    20,
		CurrentLoad: 0,
		Altitude:    0,
	}
}

func (d *DeliveryDrone) Start() {
	d.IsRunning = true
	d.Altitude = 100
	fmt.Printf("[drone %s] taking off\n", d.ID)
}

func (d *DeliveryDrone) Stop() {
	d.IsRunning = false
	d.Altitude = 0
	fmt.Printf("[drone %s] landing\n", d.ID)
}

func (d *DeliveryDrone) ReportStatus() string {
	status := "Grounded"
	if d.IsRunning && d.MissionData.IsActive {
		status = "Mission Active"
	} else if d.IsRunning {
		status = "Hovering"
	}

	mission := "Standby"
	if d.MissionData.CurrentMission != "" {
		mission = d.MissionData.CurrentMission
	}

	return fmt.Sprintf("[Drone] Status: %s - %s", status, mission)
}

func (d *DeliveryDrone) AssignMission(mission string) {
	d.MissionData.AssignMission(mission)
}

func (d *DeliveryDrone) ConsumeEnergy(amount int) {
	consumption := amount + (d.Altitude / 10) + (d.CurrentLoad * 3)
	d.Battery.Consume(consumption)
}

func (d *DeliveryDrone) MoveTo(location string) {
	d.ConsumeEnergy(25)
	d.GPS.MoveTo(location)
}

func (d *DeliveryDrone) Load(amount int) {
	if d.CurrentLoad+amount <= d.CargoCap {
		d.CurrentLoad += amount
		fmt.Printf("[drone %s] loaded %dkg cargo\n", d.ID, amount)
	}
}

func (d *DeliveryDrone) Unload() {
	fmt.Printf("[drone %s] unloaded %dkg cargo\n", d.ID, d.CurrentLoad)
	d.CurrentLoad = 0
}

type PatrolCar struct {
	ID          string
	IsRunning   bool
	Battery     *Battery
	GPS         *GPS
	MissionData *MissionData
	PatrolZone  string
	AlertLevel  int
}

func NewPatrolCar(id string) *PatrolCar {
	return &PatrolCar{
		ID:          id,
		IsRunning:   false,
		Battery:     NewBattery(800),
		GPS:         NewGPS(),
		MissionData: NewMissionData(),
		PatrolZone:  "",
		AlertLevel:  1,
	}
}

func (p *PatrolCar) Start() {
	p.IsRunning = true
	fmt.Printf("[patrol %s] starting patrol\n", p.ID)
}

func (p *PatrolCar) Stop() {
	p.IsRunning = false
	fmt.Printf("[patrol %s] ending patrol\n", p.ID)
}

func (p *PatrolCar) ReportStatus() string {
	status := "Parked"
	if p.IsRunning && p.MissionData.IsActive {
		status = "On Patrol"
	} else if p.IsRunning {
		status = "Standby"
	}

	mission := "Awaiting Orders"
	if p.MissionData.CurrentMission != "" {
		mission = p.MissionData.CurrentMission
	}

	return fmt.Sprintf("[Patrol] Status: %s - %s", status, mission)
}

func (p *PatrolCar) AssignMission(mission string) {
	p.MissionData.AssignMission(mission)
}

func (p *PatrolCar) ConsumeEnergy(amount int) {
	consumption := amount + (p.AlertLevel * 5)
	p.Battery.Consume(consumption)
}

func (p *PatrolCar) MoveTo(location string) {
	p.ConsumeEnergy(20)
	p.GPS.MoveTo(location)
}

func (p *PatrolCar) SetAlertLevel(level int) {
	p.AlertLevel = level
}
