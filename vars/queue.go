package vars

import "time"

var (
	MQSpaceName                     = "Default"
	OperationTimeout  time.Duration = 30 * time.Second
	ConnectionTimeout time.Duration = 30 * time.Second
)
