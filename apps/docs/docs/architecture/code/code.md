```puml

@startuml
title Device Service — диаграмма классов

abstract class BaseDevice {
    -id DeviceID
    -homeID HomeID
    -type DeviceType
    -status Status
    +ID() DeviceID
    +HomeID() HomeID
    +Type() DeviceType
}
class Thermostat {
    +targetTempC float
    +currentTempC float
    +SetTarget(t float) error
}
class Relay {
    +state bool
    +TurnOn() error
    +TurnOff() error
}
class LightSwitch {
    +state bool
    +TurnOn() error
    +TurnOff() error
}
class GateController {
    +position string
    +Open() error
    +Close() error
}
class DeviceRegistry {
    -devices map[DeviceID]BaseDevice
    +Get(id DeviceID) (BaseDevice, error)
    +Register(d BaseDevice) error
    +ListByHome(h HomeID) ([]BaseDevice, error)
}
interface PartnerAdapter {
    +SendCommand(id DeviceID, cmd Command) error
    +Subscribe(onReading func(Reading)) error
}
class MQTTAdapter {
    -broker string
    -client MQTTClient
    +SendCommand(id DeviceID, cmd Command) error
    +Subscribe(onReading func(Reading)) error
}
class ZigbeeAdapter {
    -network ZigbeeNetwork
    +SendCommand(id DeviceID, cmd Command) error
    +Subscribe(onReading func(Reading)) error
}
class TelemetryPublisher {
    -ch chan Reading
    +Publish(r Reading) error
    +Run(ctx Context) error
}
class CommandHandler {
    -registry DeviceRegistry
    -adapter PartnerAdapter
    +Handle(command Command) (Result, error)
}
enum DeviceType {
  THERMOSTAT
  RELAY
  LIGHT
  GATE
}
enum Status {
  ONLINE
  OFFLINE
  UNKNOWN
}
BaseDevice <|-- Thermostat
BaseDevice <|-- Relay
BaseDevice <|-- LightSwitch
BaseDevice <|-- GateController
CommandHandler --> DeviceRegistry : использует
CommandHandler --> PartnerAdapter : использует
DeviceRegistry --> BaseDevice : хранит
PartnerAdapter <|.. MQTTAdapter
PartnerAdapter <|.. ZigbeeAdapter
MQTTAdapter --> TelemetryPublisher : показания
ZigbeeAdapter --> TelemetryPublisher : показания
BaseDevice --> DeviceType : type
BaseDevice --> Status : status
@enduml



```