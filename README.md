#  Sistema de Transporte Autónomo - NeoQuito

## 📋 Descripción del Proyecto

Sistema de gestión de vehículos autónomos para la ciudad futurista de NeoQuito. Este proyecto implementa un módulo central que permite registrar vehículos, controlar sus funciones principales y simular misiones de transporte utilizando Go con principios de programación orientada a objetos, interfaces y polimorfismo.

**Grupo de 3 integrantes - Versión Extendida**

## Arquitectura del Sistema

### Interfaces Implementadas

#### Interfaz Principal
```go
type AutonomousVehicle interface {
    Start()
    Stop()
    ReportStatus() string
    AssignMission(mission string)
    ConsumeEnergy(amount int)
}
```

#### Subinterfaces Especializadas
```go
type Movable interface {
    MoveTo(location string)
}

type Cargo interface {
    Load(amount int)
    Unload()
}
```

### Tipos de Vehículos Implementados

1. **AutonomousBus** 
   - Capacidad: 50 pasajeros
   - Batería: 1000 unidades
   - Consumo energético variable según carga
   - Implementa: `AutonomousVehicle`, `Movable`, `Cargo`

2. **DeliveryDrone** 
   - Capacidad de carga: 20kg
   - Batería: 500 unidades
   - Altitud de vuelo: 100m
   - Consumo energético basado en altitud y carga
   - Implementa: `AutonomousVehicle`, `Movable`, `Cargo`

3. **PatrolCar** 
   - Batería: 800 unidades
   - Sistema de alertas con niveles
   - Consumo energético variable según nivel de alerta
   - Implementa: `AutonomousVehicle`, `Movable`

##  Componentes del Sistema

### Composición de Objetos

#### Battery (Sistema de Energía)
- Gestión de capacidad y consumo energético
- Detección de batería baja
- Consumo diferenciado por tipo de vehículo

#### GPS
- Gestión de ubicación actual y destino
- Funcionalidad de movimiento entre ubicaciones

#### MissionData (Cola de Misiones)
- Gestión de misión actual
- Cola de misiones pendientes
- Sistema de completado de misiones secuencial

### Control Center
- Registro y gestión de vehículos
- Operaciones masivas (start/stop todos los vehículos)
- Reportes consolidados del estado del sistema
- Simulación de consumo energético

## 📁 Estructura del Proyecto

```
TALLER_GO/
├── go.mod
├── main.go
├── README.md
└── transport/
    ├── interfaces.go      # Definición de interfaces
    ├── components.go      # Componentes compartidos (Battery, GPS, MissionData)
    ├── vehicles.go        # Implementación de vehículos
    └── control_center.go  # Centro de control
```

## 🚀 Ejecución del Sistema

### Prerequisitos
- Go 1.25.4 o superior

### Comandos de Ejecución

```bash
# Navegar al directorio del proyecto
cd /ruta/a/TALLER_GO

# Ejecutar la simulación
go run main.go
```

### Flujo de Simulación

1. **Inicialización**: Creación del control center y registro de vehículos
2. **Activación**: Encendido de todos los vehículos
3. **Asignación de Misiones**: Múltiples misiones por vehículo (cola)
4. **Demostración de Polimorfismo**: Operaciones genéricas sobre diferentes tipos
5. **Movimiento**: Traslado a diferentes ubicaciones
6. **Carga/Descarga**: Gestión de pasajeros y carga
7. **Consumo de Energía**: Simulación del gasto energético
8. **Finalización**: Completado de misiones y apagado del sistema

## ✨ Características Avanzadas (Grupo de 3)

### Sistema de Energía
- Cada vehículo tiene consumo energético diferenciado:
  - **Autobús**: Base + (pasajeros × 2)
  - **Dron**: Base + (altitud ÷ 10) + (carga × 3)
  - **Patrulla**: Base + (nivel_alerta × 5)

### Cola de Misiones
- Gestión automática de misiones pendientes
- Ejecución secuencial al completar misión actual
- Reporte de estado que incluye misiones en cola

### Estado Avanzado
Los reportes incluyen:
- Estado operacional del vehículo
- Misión actual en ejecución
- Nivel de energía restante
- Capacidad disponible (para vehículos con carga)

## 🎯 Principios Aplicados

- **Programación contra interfaces**: Uso extensivo de interfaces para polimorfismo
- **Composición sobre herencia**: Reutilización de componentes (Battery, GPS, MissionData)
- **Diseño modular**: Separación clara de responsabilidades
- **Extensibilidad**: Fácil adición de nuevos tipos de vehículos

## 📊 Ejemplo de Salida

```
sistema de transporte autonomo - neoquito

vehicle registered: autobus-01
vehicle registered: dron-01
vehicle registered: patrulla-01

estado inicial de vehiculos:

consolidated report:
[Bus] Status: Idle - Standby
[Drone] Status: Grounded - Standby
[Patrol] Status: Parked - Awaiting Orders
total vehicles: 3
total missions assigned: 0

encendiendo todos los vehiculos...
starting all vehicles...
[bus autobus-01] starting engine
[drone dron-01] taking off
[patrol patrulla-01] starting patrol
```

## 🔧 Extensibilidad

El sistema está diseñado para permitir la fácil adición de nuevos tipos de vehículos. Para agregar un nuevo vehículo:

1. Implementar la interfaz `AutonomousVehicle`
2. Implementar subinterfaces según capacidades (`Movable`, `Cargo`)
3. Usar composición con componentes existentes (Battery, GPS, MissionData)
4. Registrar en el Control Center

---

**Desarrollado como parte del Taller de Programación en Go - Versión Extendida para 3 integrantes**