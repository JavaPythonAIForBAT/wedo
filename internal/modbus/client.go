package modbus

import (
	"time"

	"github.com/goburrow/modbus"
)

type ModbusClient struct {
	handler *modbus.TCPClientHandler
	client  modbus.Client
}

func NewModbusClient(address string) *ModbusClient {
	handler := modbus.NewTCPClientHandler(address)
	handler.Timeout = 10 * time.Second
	handler.SlaveId = 1
	client := modbus.NewClient(handler)

	return &ModbusClient{
		handler: handler,
		client:  client,
	}
}

func (m *ModbusClient) ReadHoldingRegisters(startAddr, quantity uint16) ([]byte, error) {
	m.handler.Connect()
	defer m.handler.Close()

	results, err := m.client.ReadHoldingRegisters(startAddr, quantity)
	if err != nil {
		return nil, err
	}

	return results, nil
}
