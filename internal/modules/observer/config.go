package observer

// Config holds configuration for the observer module.
type Config struct {
	OpenClaw    OpenClawConfig    `yaml:"openclaw" json:"openclaw"`
	Scan        ScanConfig        `yaml:"scan" json:"scan"`
	Pricing     PricingConfig     `yaml:"pricing" json:"pricing"`
	Enhancement EnhancementConfig `yaml:"enhancement" json:"enhancement"`

	// SetServerToken is called when access token changes at runtime.
	// Injected by main.go to update the server-level auth.
	SetServerToken func(token string) `yaml:"-" json:"-"`
}

// EnhancementConfig holds configuration for the enhancement subsystem.
type EnhancementConfig struct {
	ListenPort int `yaml:"listenPort" json:"listenPort"`
}

// OpenClawConfig specifies the OpenClaw runtime state directory.
type OpenClawConfig struct {
	StateDir string        `yaml:"stateDir" json:"stateDir"`
	Gateway  GatewayConfig `yaml:"gateway" json:"gateway"`
}

// GatewayConfig holds connection details for the OpenClaw Gateway WebSocket.
type GatewayConfig struct {
	URL      string `yaml:"url" json:"url"`
	Token    string `yaml:"token" json:"token"`
	Password string `yaml:"password" json:"password"`
}

// ScanConfig controls the periodic file scanning behavior.
type ScanConfig struct {
	IntervalSeconds   int `yaml:"intervalSeconds" json:"intervalSeconds"`
	MaxScanLines      int `yaml:"maxScanLines" json:"maxScanLines"`
	HeadTailThreshold int `yaml:"headTailThreshold" json:"headTailThreshold"`
}

// PricingConfig holds configuration for the pricing subsystem.
type PricingConfig struct {
	ConfigPath string `yaml:"configPath" json:"configPath"`
}
