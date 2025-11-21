package transport

import "fmt"

type ControlCenter struct {
	Vehicles      []AutonomousVehicle
	VehicleIDs    map[string]int
	TotalMissions int
}

func NewControlCenter() *ControlCenter {
	return &ControlCenter{
		Vehicles:      make([]AutonomousVehicle, 0),
		VehicleIDs:    make(map[string]int),
		TotalMissions: 0,
	}
}

func (cc *ControlCenter) RegisterVehicle(vehicle AutonomousVehicle, id string) {
	cc.Vehicles = append(cc.Vehicles, vehicle)
	cc.VehicleIDs[id] = len(cc.Vehicles) - 1
	fmt.Printf("vehicle registered: %s\n", id)
}

func (cc *ControlCenter) StartAllVehicles() {
	fmt.Println("starting all vehicles...")
	for _, vehicle := range cc.Vehicles {
		vehicle.Start()
	}
}

func (cc *ControlCenter) StopAllVehicles() {
	fmt.Println("stopping all vehicles...")
	for _, vehicle := range cc.Vehicles {
		vehicle.Stop()
	}
}

func (cc *ControlCenter) AssignMissionToAll(mission string) {
	cc.TotalMissions++
	for _, vehicle := range cc.Vehicles {
		vehicle.AssignMission(fmt.Sprintf("%s #%d", mission, cc.TotalMissions))
	}
}

func (cc *ControlCenter) ExecuteOperation(vehicle AutonomousVehicle, operation string) {
	fmt.Printf("executing operation: %s\n", operation)
	switch operation {
	case "start":
		vehicle.Start()
	case "stop":
		vehicle.Stop()
	case "status":
		fmt.Println(vehicle.ReportStatus())
	}
}

func (cc *ControlCenter) GenerateConsolidatedReport() {
	fmt.Println("\nconsolidated report:")
	for _, vehicle := range cc.Vehicles {
		fmt.Println(vehicle.ReportStatus())
	}
	fmt.Printf("total vehicles: %d\n", len(cc.Vehicles))
	fmt.Printf("total missions assigned: %d\n", cc.TotalMissions)
}

func (cc *ControlCenter) SimulateEnergyConsumption() {
	fmt.Println("\nsimulating energy consumption...")
	for _, vehicle := range cc.Vehicles {
		vehicle.ConsumeEnergy(50)
	}
}

func (cc *ControlCenter) GetVehicleByID(id string) AutonomousVehicle {
	if index, exists := cc.VehicleIDs[id]; exists {
		return cc.Vehicles[index]
	}
	return nil
}
