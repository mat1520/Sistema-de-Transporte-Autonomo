package transport

type AutonomousVehicle interface {
	Start()
	Stop()
	ReportStatus() string
	AssignMission(mission string)
	ConsumeEnergy(amount int)
}

type Movable interface {
	MoveTo(location string)
}

type Cargo interface {
	Load(amount int)
	Unload()
}
