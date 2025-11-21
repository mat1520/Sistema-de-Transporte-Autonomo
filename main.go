package main

import (
	"fmt"
	"transport_system/transport"
)

func main() {
	fmt.Println("sistema de transporte autonomo - neoquito")

	controlCenter := transport.NewControlCenter()

	autobus := transport.NewAutonomousBus("autobus-01")
	dron := transport.NewDeliveryDrone("dron-01")
	patrulla := transport.NewPatrolCar("patrulla-01")

	controlCenter.RegisterVehicle(autobus, "autobus-01")
	controlCenter.RegisterVehicle(dron, "dron-01")
	controlCenter.RegisterVehicle(patrulla, "patrulla-01")

	fmt.Println("\nestado inicial de vehiculos:")
	controlCenter.GenerateConsolidatedReport()

	fmt.Println("\nencendiendo todos los vehiculos...")
	controlCenter.StartAllVehicles()

	fmt.Println("\nasignando misiones:")
	autobus.AssignMission("ruta centro-norte")
	autobus.AssignMission("ruta norte-sur")

	dron.AssignMission("entregar paquete zona a")
	dron.AssignMission("entregar paquete zona b")

	patrulla.AssignMission("patrullar sector 1")
	patrulla.AssignMission("investigar incidente")

	fmt.Println("\ndemostracion de polimorfismo:")
	vehiculos := []transport.AutonomousVehicle{autobus, dron, patrulla}
	for _, vehiculo := range vehiculos {
		operacionPolimorfismo(vehiculo)
	}

	fmt.Println("\nmoviendo vehiculos a ubicaciones:")
	vehiculosMoviles := []transport.Movable{autobus, dron, patrulla}
	ubicaciones := []string{"terminal central", "zona comercial", "sector residencial"}
	for i, vehiculo := range vehiculosMoviles {
		vehiculo.MoveTo(ubicaciones[i])
	}

	fmt.Println("\ncargando vehiculos:")
	autobus.Load(30)
	dron.Load(12)

	fmt.Println("\nestado despues de asignar misiones:")
	controlCenter.GenerateConsolidatedReport()

	fmt.Println("\nsimulando consumo de energia...")
	controlCenter.SimulateEnergyConsumption()
	controlCenter.GenerateConsolidatedReport()

	fmt.Println("\ncompletando primera mision de cada vehiculo:")
	autobus.MissionData.CompleteMission()
	dron.MissionData.CompleteMission()
	patrulla.MissionData.CompleteMission()

	fmt.Println("\nestado despues de completar misiones:")
	controlCenter.GenerateConsolidatedReport()

	fmt.Println("\ndescargando vehiculos:")
	autobus.Unload()
	dron.Unload()

	fmt.Println("\napagando todos los vehiculos...")
	controlCenter.StopAllVehicles()

	fmt.Println("\nreporte final del sistema:")
	controlCenter.GenerateConsolidatedReport()

}

func operacionPolimorfismo(vehiculo transport.AutonomousVehicle) {
	fmt.Printf("operacion polimorfismo: %s\n", vehiculo.ReportStatus())
	vehiculo.ConsumeEnergy(5)
}
