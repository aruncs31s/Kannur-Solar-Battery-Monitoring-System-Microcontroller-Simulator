package model

type BatteryVoltage struct {
	BatteryVoltage float64 `json:"battery_voltage"`
	LedRelayState  bool    `json:"led_relayState"`
}

func (BatteryVoltage) TableName() string {
	return "battery_voltage"
}
